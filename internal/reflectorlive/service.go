//go:build linux && (amd64 || arm64)

package reflectorlive

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"ameriboard/internal/controllers"
	"ameriboard/internal/nxdnlive/decoder"
)

type Service struct {
	configPath       string
	ysf              bool
	pysf             bool
	pysfService      string
	mu               sync.Mutex
	current          *stream
	unsupportedUntil time.Time
	closed           bool
}

type stream struct {
	conn   *net.UDPConn
	poll   []byte
	unlink []byte
	codec  *mbelib.Decoder
	subs   map[chan []byte]struct{}
	cancel context.CancelFunc
	ctx    context.Context
	done   chan struct{}
}

func New(configPath string) *Service { return &Service{configPath: configPath} }

func NewYSF(configPath string) *Service { return &Service{configPath: configPath, ysf: true} }

func NewPYSF(configPath, serviceName string) *Service {
	return &Service{configPath: configPath, ysf: true, pysf: true, pysfService: serviceName}
}

func (s *Service) label() string {
	if s.pysf {
		return "pYSF"
	}
	if s.ysf {
		return "YSF"
	}
	return "NXDN"
}

func (s *Service) Active() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current != nil
}

func (s *Service) UnsupportedMode() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.current != nil && time.Now().Before(s.unsupportedUntil)
}

func (s *Service) Subscribe(ctx context.Context) (<-chan []byte, func(), error) {
	for {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			return nil, nil, fmt.Errorf("servicio %s cerrado", s.label())
		}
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
			current, err := s.start(ctx)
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
						_ = current.conn.SetReadDeadline(time.Now())
					}
				}
				s.mu.Unlock()
			})
		}, nil
	}
}

func (s *Service) Close() {
	s.mu.Lock()
	s.closed = true
	current := s.current
	if current != nil {
		current.cancel()
		_ = current.conn.SetReadDeadline(time.Now())
	}
	s.mu.Unlock()
	if current != nil {
		<-current.done
	}
}

func (s *Service) start(ctx context.Context) (_ *stream, err error) {
	var tgText, portText string
	if s.pysf {
		portText, err = controllers.ReadPYSFPort(s.configPath, s.pysfService)
	} else if s.ysf {
		portText, err = controllers.ReadYSFPort(s.configPath)
	} else {
		tgText, portText, err = controllers.ReadNXDNConfig(s.configPath)
	}
	if err != nil {
		return nil, err
	}
	tg, tgErr := strconv.Atoi(tgText)
	port, portErr := strconv.Atoi(portText)
	if portErr != nil || port < 1 || port > 65535 || !s.ysf && (tgErr != nil || tg < 1 || tg > 65535) {
		return nil, fmt.Errorf("configuración de puerto o TG %s inválida", s.label())
	}
	var id [3]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, fmt.Errorf("generar identificador %s: %w", s.label(), err)
	}
	name := "AMBN" + strings.ToUpper(hex.EncodeToString(id[:]))
	var poll, unlink []byte
	if s.ysf {
		name = "AMBY" + strings.ToUpper(hex.EncodeToString(id[:]))
		poll = []byte("YSFP" + name)
		unlink = []byte("YSFU" + name)
	} else {
		poll = make([]byte, 17)
		copy(poll, "NXDNP"+name)
		binary.BigEndian.PutUint16(poll[15:], uint16(tg))
		unlink = append([]byte(nil), poll...)
		copy(unlink, "NXDNU")
	}
	conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
	if err != nil {
		return nil, fmt.Errorf("conectar al reflector %s: %w", s.label(), err)
	}
	success := false
	defer func() {
		if !success {
			if _, unlinkErr := conn.Write(unlink); unlinkErr != nil {
				log.Printf("Listen Live %s: no se pudo desconectar: %v", s.label(), unlinkErr)
			}
			conn.Close()
		}
	}()
	if _, err := conn.Write(poll); err != nil {
		return nil, fmt.Errorf("enviar conexión %s: %w", s.label(), err)
	}
	deadline := time.Now().Add(3 * time.Second)
	if limit, ok := ctx.Deadline(); ok && limit.Before(deadline) {
		deadline = limit
	}
	if err := conn.SetReadDeadline(deadline); err != nil {
		return nil, err
	}
	stopCancel := context.AfterFunc(ctx, func() {
		_ = conn.SetReadDeadline(time.Now())
	})
	defer stopCancel()
	var buf [2048]byte
	for {
		n, readErr := conn.Read(buf[:])
		if readErr != nil {
			return nil, fmt.Errorf("el reflector %s no respondió: %w", s.label(), readErr)
		}
		if s.isAck(buf[:n], poll) {
			break
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	codec, err := mbelib.New()
	if err != nil {
		return nil, err
	}
	streamCtx, cancel := context.WithCancel(context.Background())
	success = true
	s.unsupportedUntil = time.Time{}
	log.Printf("Listen Live %s: conexión temporal %s al puerto %d", s.label(), name, port)
	return &stream{conn: conn, poll: poll, unlink: unlink, codec: codec,
		ctx: streamCtx, cancel: cancel, done: make(chan struct{}), subs: make(map[chan []byte]struct{})}, nil
}

func (s *Service) isAck(packet, poll []byte) bool {
	if s.ysf {
		return bytes.Equal(packet, []byte("YSFPREFLECTOR "))
	}
	return bytes.Equal(packet, poll)
}

func (s *Service) run(current *stream) {
	defer func() {
		if _, err := current.conn.Write(current.unlink); err != nil {
			log.Printf("Listen Live %s: no se pudo desconectar: %v", s.label(), err)
		}
		if err := current.conn.Close(); err != nil {
			log.Printf("Listen Live %s: error al cerrar conexión: %v", s.label(), err)
		}
		current.codec.Close()
		current.cancel()
		s.mu.Lock()
		for ch := range current.subs {
			close(ch)
			delete(current.subs, ch)
		}
		if s.current == current {
			s.current = nil
		}
		close(current.done)
		s.mu.Unlock()
	}()
	nextPoll := time.Now().Add(4 * time.Second)
	lastAck := time.Now()
	var buf [2048]byte
	for current.ctx.Err() == nil {
		if err := current.conn.SetReadDeadline(nextPoll); err != nil {
			log.Printf("Listen Live %s: %v", s.label(), err)
			return
		}
		n, err := current.conn.Read(buf[:])
		if err != nil {
			if current.ctx.Err() != nil {
				return
			}
			if e, ok := err.(net.Error); !ok || !e.Timeout() {
				log.Printf("Listen Live %s: error de recepción: %v", s.label(), err)
				return
			}
		}
		if !time.Now().Before(nextPoll) {
			if time.Since(lastAck) > 15*time.Second {
				log.Printf("Listen Live %s: el reflector dejó de responder", s.label())
				return
			}
			if _, err := current.conn.Write(current.poll); err != nil {
				log.Printf("Listen Live %s: error de mantenimiento: %v", s.label(), err)
				return
			}
			nextPoll = time.Now().Add(4 * time.Second)
		}
		if s.isAck(buf[:n], current.poll) {
			lastAck = time.Now()
			continue
		}
		var pcm []byte
		if s.ysf {
			header, valid := decodeYSFHeader(buf[:n])
			if !valid {
				continue
			}
			if header.frameType != 1 {
				if header.frameType == 0 || header.frameType == 2 {
					current.codec.Reset()
				}
				continue
			}
			if header.dataType != 2 {
				if header.dataType != 1 {
					s.mu.Lock()
					if time.Now().After(s.unsupportedUntil) {
						log.Printf("Listen Live %s: modo de voz no compatible (%d); solo DN/VD2", s.label(), header.dataType)
					}
					s.unsupportedUntil = time.Now().Add(10 * time.Second)
					s.mu.Unlock()
				}
				continue
			}
			s.mu.Lock()
			s.unsupportedUntil = time.Time{}
			s.mu.Unlock()
			frames := ysfVoiceFrames(buf[:n])
			pcm = make([]byte, 0, len(frames)*320)
			for _, frame := range frames {
				samples := current.codec.Decode(frame)
				pcm = append(pcm, samples[:]...)
			}
		} else {
			if n != 43 || !bytes.Equal(buf[:5], []byte("NXDND")) || buf[9]&2 != 0 {
				continue
			}
			if buf[9]&12 != 0 {
				current.codec.Reset()
				continue
			}
			frames := voiceFrames(buf[:n])
			if len(frames) == 0 {
				continue
			}
			pcm = make([]byte, 0, len(frames)*320)
			for _, frame := range frames {
				if frame.voice {
					samples := current.codec.Decode(frame.bits)
					pcm = append(pcm, samples[:]...)
				} else {
					pcm = append(pcm, make([]byte, 320)...)
				}
			}
		}
		s.mu.Lock()
		for ch := range current.subs {
			select {
			case ch <- pcm:
			default:
			}
		}
		s.mu.Unlock()
	}
}

type voiceFrame struct {
	bits  [49]byte
	voice bool
}

func voiceFrames(packet []byte) []voiceFrame {
	if len(packet) != 43 || !bytes.Equal(packet[:5], []byte("NXDND")) ||
		packet[9]&14 != 0 || packet[10]&0x30 != 0x20 || packet[10]&0x0c == 0 {
		return nil
	}
	frames := make([]voiceFrame, 4)
	for block := 0; block < 2; block++ {
		if block == 0 && packet[10]&0x08 == 0 || block == 1 && packet[10]&0x04 == 0 {
			continue
		}
		for frame := 0; frame < 2; frame++ {
			target := &frames[block*2+frame]
			target.voice = true
			for i := range target.bits {
				bit := frame*49 + i
				target.bits[i] = (packet[15+block*14+bit/8] >> (7 - uint(bit%8))) & 1
			}
		}
	}
	return frames
}
