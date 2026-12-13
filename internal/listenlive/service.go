package listenlive

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Service shares one local receive-only RTP connection among browser listeners.
type Service struct {
	port    int
	command []string
	mu      sync.Mutex
	current *stream
}

type stream struct {
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
	subs   map[chan []byte]struct{}
	audio  net.PacketConn
	rtcp   net.PacketConn
	ffmpeg *exec.Cmd
	input  io.WriteCloser
	output io.ReadCloser
	name   string
	rule   []string
}

func New(port int, command string) (*Service, error) {
	parts := strings.Fields(command)
	if port < 1024 || port > 65534 || port%2 != 0 || len(parts) == 0 {
		return nil, errors.New("configuración de Listen Live inválida")
	}
	for _, name := range []string{parts[0], "ffmpeg", "iptables"} {
		if _, err := exec.LookPath(name); err != nil {
			return nil, fmt.Errorf("falta %s: %w", name, err)
		}
	}
	return &Service{port: port, command: parts}, nil
}

func (s *Service) Close() {
	s.mu.Lock()
	current := s.current
	if current != nil {
		current.cancel()
	}
	s.mu.Unlock()
	if current != nil {
		<-current.done
	}
}

func (s *Service) Station() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current == nil {
		return ""
	}
	return s.current.name
}

func (s *Service) Subscribe(ctx context.Context) (<-chan []byte, func(), error) {
	for {
		s.mu.Lock()
		if s.current != nil && len(s.current.subs) == 0 {
			done := s.current.done
			s.mu.Unlock()
			select {
			case <-done:
				continue
			case <-ctx.Done():
				return nil, nil, ctx.Err()
			}
		}
		if s.current == nil {
			current, err := s.start()
			if err != nil {
				s.mu.Unlock()
				return nil, nil, err
			}
			s.current = current
			go s.run(current)
		}
		current := s.current
		ch := make(chan []byte, 16)
		current.subs[ch] = struct{}{}
		s.mu.Unlock()
		var once sync.Once
		return ch, func() {
			once.Do(func() {
				s.mu.Lock()
				if _, ok := current.subs[ch]; ok {
					delete(current.subs, ch)
					close(ch)
					if len(current.subs) == 0 {
						current.cancel()
					}
				}
				s.mu.Unlock()
			})
		}, nil
	}
}

func (s *Service) start() (*stream, error) {
	// Reserve the ports exclusively before asking TheLinkBox to bind them.
	for _, port := range []int{s.port, s.port + 1} {
		conn, err := net.ListenPacket("udp4", "0.0.0.0:"+strconv.Itoa(port))
		if err != nil {
			return nil, fmt.Errorf("puerto RTP %d no disponible: %w", port, err)
		}
		conn.Close()
	}
	ctx, cancel := context.WithCancel(context.Background())
	current := &stream{ctx: ctx, cancel: cancel, done: make(chan struct{}), subs: make(map[chan []byte]struct{})}
	current.rule = []string{"PREROUTING", "!", "-i", "lo", "-p", "udp", "--dport", fmt.Sprintf("%d:%d", s.port, s.port+1), "-m", "comment", "--comment", "ameriboard-listen-live", "-j", "DROP"}
	var cleanupRule bool
	var connectAttempted bool
	ok := false
	defer func() {
		if !ok {
			cancel()
			if connectAttempted {
				s.disconnect(current)
			}
			if current.audio != nil {
				current.audio.Close()
			}
			if current.rtcp != nil {
				current.rtcp.Close()
			}
			if current.ffmpeg != nil && current.ffmpeg.Process != nil {
				current.ffmpeg.Wait()
			}
			if cleanupRule && (s.portsReleased() || (connectAttempted && s.retryDisconnect(current))) {
				s.removeRule(current.rule)
			} else if cleanupRule {
				log.Printf("Listen Live: los puertos RTP siguen abiertos; se mantiene la regla de protección")
			}
		}
	}()
	check := exec.Command("iptables", append([]string{"-w", "-t", "raw", "-C"}, current.rule...)...)
	if err := check.Run(); err == nil {
		return nil, errors.New("ya existe una regla de Listen Live; compruebe si hay otra instancia activa")
	} else if exit := new(exec.ExitError); !errors.As(err, &exit) || exit.ExitCode() != 1 {
		return nil, fmt.Errorf("no se pudo comprobar el cortafuegos: %w", err)
	}
	if err := command(ctx, "iptables", append([]string{"-w", "-t", "raw", "-I"}, current.rule...)...); err != nil {
		return nil, fmt.Errorf("no se pudo proteger RTP: %w", err)
	}
	cleanupRule = true
	var err error
	current.audio, err = listenLoopback(ctx, s.port)
	if err != nil {
		return nil, fmt.Errorf("abrir RTP: %w", err)
	}
	current.rtcp, err = listenLoopback(ctx, s.port+1)
	if err != nil {
		return nil, fmt.Errorf("abrir RTCP: %w", err)
	}
	var id [4]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, err
	}
	current.name = "AMBL" + strings.ToUpper(hex.EncodeToString(id[:]))
	log.Printf("Listen Live: conexión temporal %s en puertos RTP %d-%d", current.name, s.port, s.port+1)
	current.ffmpeg = exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error", "-f", "gsm", "-i", "pipe:0", "-f", "s16le", "-ac", "1", "-ar", "8000", "pipe:1")
	current.ffmpeg.Stderr = os.Stderr
	current.input, err = current.ffmpeg.StdinPipe()
	if err != nil {
		return nil, err
	}
	current.output, err = current.ffmpeg.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = current.ffmpeg.Start(); err != nil {
		return nil, fmt.Errorf("iniciar decodificador GSM: %w", err)
	}
	args := append(append([]string{}, s.command[1:]...), fmt.Sprintf("connect -r -p %d 127.0.0.2 %s", s.port, current.name))
	connectCtx, stop := context.WithTimeout(ctx, 5*time.Second)
	connectAttempted = true
	out, err := exec.CommandContext(connectCtx, s.command[0], args...).CombinedOutput()
	stop()
	if err != nil || !strings.Contains(string(out), `Connecting to "`+current.name+`"`) {
		return nil, fmt.Errorf("no se pudo conectar RTP a TLB: %s (%v)", strings.TrimSpace(string(out)), err)
	}
	if err := current.rtcp.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return nil, err
	}
	var response [2048]byte
	_, peer, err := current.rtcp.ReadFrom(response[:])
	if err != nil {
		return nil, fmt.Errorf("TLB no respondió por RTCP: %w", err)
	}
	remote, valid := peer.(*net.UDPAddr)
	if !valid || !remote.IP.Equal(net.IPv4(127, 0, 0, 1)) || remote.Port != s.port+1 {
		return nil, errors.New("respuesta RTCP de origen inesperado")
	}
	if err := current.rtcp.SetReadDeadline(time.Time{}); err != nil {
		return nil, err
	}
	ok = true
	return current, nil
}

func command(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func listenLoopback(ctx context.Context, port int) (net.PacketConn, error) {
	listen := net.ListenConfig{Control: func(_, _ string, raw syscall.RawConn) error {
		var socketErr error
		err := raw.Control(func(fd uintptr) {
			socketErr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
		})
		if err != nil {
			return err
		}
		return socketErr
	}}
	return listen.ListenPacket(ctx, "udp4", fmt.Sprintf("127.0.0.2:%d", port))
}

func (s *Service) run(current *stream) {
	rtcpDone := make(chan struct{})
	defer func() {
		current.cancel()
		<-rtcpDone
		current.audio.Close()
		s.disconnect(current)
		current.rtcp.Close()
		current.input.Close()
		if err := current.ffmpeg.Wait(); err != nil && current.ctx.Err() == nil {
			log.Printf("Listen Live: error del decodificador: %v", err)
		}
		if s.portsReleased() || s.retryDisconnect(current) {
			s.removeRule(current.rule)
			log.Printf("Listen Live: conexión temporal %s finalizada; puertos RTP liberados", current.name)
		} else {
			log.Printf("Listen Live: no se pudo confirmar la desconexión de %s; los puertos RTP siguen abiertos y se mantiene la regla de protección", current.name)
		}
		s.mu.Lock()
		for ch := range current.subs {
			delete(current.subs, ch)
			close(ch)
		}
		s.current = nil
		close(current.done)
		s.mu.Unlock()
	}()
	go func() {
		defer close(rtcpDone)
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		target := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: s.port + 1}
		for {
			if _, err := current.rtcp.WriteTo(rtcpSDES(), target); err != nil {
				log.Printf("Listen Live: error RTCP: %v", err)
				current.cancel()
				return
			}
			select {
			case <-ticker.C:
			case <-current.ctx.Done():
				return
			}
		}
	}()
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				checkCtx, cancel := context.WithTimeout(current.ctx, 3*time.Second)
				err := command(checkCtx, "iptables", append([]string{"-w", "-t", "raw", "-C"}, current.rule...)...)
				cancel()
				if err != nil {
					if current.ctx.Err() == nil {
						log.Printf("Listen Live: se perdió la protección del cortafuegos: %v", err)
						current.cancel()
					}
					return
				}
			case <-current.ctx.Done():
				return
			}
		}
	}()
	go func() {
		buf := make([]byte, 4096)
		for {
			n, addr, err := current.audio.ReadFrom(buf)
			if err != nil {
				return
			}
			peer, ok := addr.(*net.UDPAddr)
			if !ok || !peer.IP.Equal(net.IPv4(127, 0, 0, 1)) || peer.Port != s.port {
				continue
			}
			payload, err := gsmPayload(buf[:n])
			if err != nil {
				log.Printf("Listen Live: %v", err)
				continue
			}
			if _, err = current.input.Write(payload); err != nil {
				log.Printf("Listen Live: error al decodificar GSM: %v", err)
				current.cancel()
				return
			}
		}
	}()
	go func() {
		<-current.ctx.Done()
		current.output.Close()
	}()
	buf := make([]byte, 3200)
	for {
		n, err := current.output.Read(buf)
		if n > 0 {
			data := append([]byte(nil), buf[:n]...)
			s.mu.Lock()
			for ch := range current.subs {
				select {
				case ch <- data:
				default:
					delete(current.subs, ch)
					close(ch)
				}
			}
			if len(current.subs) == 0 {
				current.cancel()
			}
			s.mu.Unlock()
		}
		if err != nil {
			if !errors.Is(err, io.EOF) && current.ctx.Err() == nil {
				log.Printf("Listen Live: error leyendo audio: %v", err)
			}
			return
		}
	}
}

func (s *Service) disconnect(current *stream) {
	if current.rtcp != nil {
		if _, err := current.rtcp.WriteTo(rtcpBye, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: s.port + 1}); err != nil {
			log.Printf("Listen Live: no se pudo enviar RTCP BYE: %v", err)
		}
	}
}

func (s *Service) retryDisconnect(current *stream) bool {
	if current.name != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		args := append(append([]string{}, s.command[1:]...), "disconnect "+current.name)
		out, err := exec.CommandContext(ctx, s.command[0], args...).CombinedOutput()
		cancel()
		if err != nil {
			log.Printf("Listen Live: no se pudo confirmar la desconexión: %v: %s", err, strings.TrimSpace(string(out)))
		}
	}
	conn, err := listenLoopback(context.Background(), s.port+1)
	if err != nil {
		log.Printf("Listen Live: no se pudo reenviar RTCP BYE: %v", err)
		return false
	}
	_, err = conn.WriteTo(rtcpBye, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: s.port + 1})
	if err != nil {
		log.Printf("Listen Live: no se pudo reenviar RTCP BYE: %v", err)
	}
	conn.Close()
	return s.portsReleased()
}

func (s *Service) portsReleased() bool {
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		a, err := net.ListenPacket("udp4", fmt.Sprintf("0.0.0.0:%d", s.port))
		if err != nil {
			continue
		}
		b, err := net.ListenPacket("udp4", fmt.Sprintf("0.0.0.0:%d", s.port+1))
		a.Close()
		if err != nil {
			continue
		}
		b.Close()
		return true
	}
	return false
}

func (s *Service) removeRule(rule []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := command(ctx, "iptables", append([]string{"-w", "-t", "raw", "-D"}, rule...)...); err != nil {
		log.Printf("Listen Live: no se pudo retirar la regla temporal: %v", err)
	}
}
