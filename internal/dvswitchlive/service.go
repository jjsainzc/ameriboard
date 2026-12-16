//go:build linux && (amd64 || arm64)

package dvswitchlive

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/sys/unix"
)

type Service struct {
	config string
	mu     sync.Mutex
	active *stream
	closed bool
}

type stream struct {
	fd       int
	port     uint16
	done     chan struct{}
	stop     chan struct{}
	stopOnce sync.Once
	subs     map[chan []byte]struct{}
}

func New(config string) *Service { return &Service{config: config} }

func (s *Service) Active() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active != nil
}

func (s *Service) Subscribe(ctx context.Context) (<-chan []byte, func(), error) {
	for {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			return nil, nil, errors.New("servicio DVSwitch cerrado")
		}
		if s.active != nil && len(s.active.subs) == 0 {
			done := s.active.done
			s.mu.Unlock()
			select {
			case <-done:
				continue
			case <-ctx.Done():
				return nil, nil, ctx.Err()
			}
		}
		if s.active == nil {
			port, err := readPCMPort(s.config)
			if err != nil {
				s.mu.Unlock()
				return nil, nil, err
			}
			fd, err := openCapture(port)
			if err != nil {
				s.mu.Unlock()
				return nil, nil, err
			}
			s.active = &stream{fd: fd, port: port, done: make(chan struct{}), stop: make(chan struct{}), subs: make(map[chan []byte]struct{})}
			go s.run(s.active)
		}
		current := s.active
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
						current.stopOnce.Do(func() { close(current.stop) })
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
	current := s.active
	if current != nil {
		current.stopOnce.Do(func() { close(current.stop) })
	}
	s.mu.Unlock()
	if current != nil {
		<-current.done
	}
}

func readPCMPort(path string) (uint16, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("abrir configuración Analog_Bridge: %w", err)
	}
	defer file.Close()
	section := ""
	port := ""
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(strings.SplitN(strings.SplitN(scanner.Text(), ";", 2)[0], "#", 2)[0])
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if ok && section == "general" && strings.EqualFold(strings.TrimSpace(key), "pcmPort") {
			port = strings.TrimSpace(value)
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("leer configuración Analog_Bridge: %w", err)
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return 0, errors.New("pcmPort de Analog_Bridge ausente o inválido")
	}
	return uint16(n), nil
}

func openCapture(port uint16) (int, error) {
	iface, err := net.InterfaceByName("lo")
	if err != nil {
		return -1, fmt.Errorf("interfaz loopback: %w", err)
	}
	protocol := uint16(unix.ETH_P_IP)
	protocol = protocol<<8 | protocol>>8
	fd, err := unix.Socket(unix.AF_PACKET, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC|unix.SOCK_NONBLOCK, 0)
	if err != nil {
		return -1, fmt.Errorf("escucha pasiva DVSwitch requiere CAP_NET_RAW: %w", err)
	}
	ok := false
	defer func() {
		if !ok {
			unix.Close(fd)
		}
	}()
	filter := []unix.SockFilter{
		{Code: unix.BPF_LD | unix.BPF_B | unix.BPF_ABS, K: 9},
		{Code: unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K, Jf: 10, K: unix.IPPROTO_UDP},
		{Code: unix.BPF_LD | unix.BPF_W | unix.BPF_ABS, K: 12},
		{Code: unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K, Jf: 8, K: 0x7f000001},
		{Code: unix.BPF_LD | unix.BPF_W | unix.BPF_ABS, K: 16},
		{Code: unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K, Jf: 6, K: 0x7f000001},
		{Code: unix.BPF_LD | unix.BPF_H | unix.BPF_ABS, K: 6},
		{Code: unix.BPF_JMP | unix.BPF_JSET | unix.BPF_K, Jt: 4, K: 0x3fff},
		{Code: unix.BPF_LDX | unix.BPF_B | unix.BPF_MSH, K: 0},
		{Code: unix.BPF_LD | unix.BPF_H | unix.BPF_IND, K: 2},
		{Code: unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K, Jf: 1, K: uint32(port)},
		{Code: unix.BPF_RET | unix.BPF_K, K: 65535},
		{Code: unix.BPF_RET | unix.BPF_K, K: 0},
	}
	if err := unix.SetsockoptSockFprog(fd, unix.SOL_SOCKET, unix.SO_ATTACH_FILTER, &unix.SockFprog{Len: uint16(len(filter)), Filter: &filter[0]}); err != nil {
		return -1, fmt.Errorf("filtrar escucha DVSwitch: %w", err)
	}
	if err := unix.Bind(fd, &unix.SockaddrLinklayer{Protocol: protocol, Ifindex: iface.Index}); err != nil {
		return -1, fmt.Errorf("enlazar escucha DVSwitch: %w", err)
	}
	ok = true
	return fd, nil
}

func pcmPayload(packet []byte, port uint16) []byte {
	if len(packet) < 28 || packet[0]>>4 != 4 || packet[9] != unix.IPPROTO_UDP ||
		binary.BigEndian.Uint32(packet[12:16]) != 0x7f000001 ||
		binary.BigEndian.Uint32(packet[16:20]) != 0x7f000001 ||
		binary.BigEndian.Uint16(packet[6:8])&0x3fff != 0 {
		return nil
	}
	header := int(packet[0]&15) * 4
	if header < 20 || len(packet) < header+8 || binary.BigEndian.Uint16(packet[header+2:header+4]) != port {
		return nil
	}
	length := int(binary.BigEndian.Uint16(packet[header+4 : header+6]))
	if length <= 8 || length > len(packet)-header || (length-8)%2 != 0 {
		return nil
	}
	return packet[header+8 : header+length]
}

func (s *Service) run(current *stream) {
	defer func() {
		if err := unix.Close(current.fd); err != nil {
			log.Printf("Listen Live DVSwitch: cerrar captura: %v", err)
		}
		s.mu.Lock()
		for ch := range current.subs {
			close(ch)
			delete(current.subs, ch)
		}
		if s.active == current {
			s.active = nil
		}
		close(current.done)
		s.mu.Unlock()
	}()
	var packet [65536]byte
	for {
		select {
		case <-current.stop:
			return
		default:
		}
		fds := []unix.PollFd{{Fd: int32(current.fd), Events: unix.POLLIN}}
		_, err := unix.Poll(fds, 250)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			log.Printf("Listen Live DVSwitch: error de captura: %v", err)
			return
		}
		if fds[0].Revents&(unix.POLLERR|unix.POLLHUP|unix.POLLNVAL) != 0 {
			log.Printf("Listen Live DVSwitch: captura cerrada inesperadamente")
			return
		}
		if fds[0].Revents&unix.POLLIN == 0 {
			continue
		}
		n, _, err := unix.Recvfrom(current.fd, packet[:], 0)
		if errors.Is(err, unix.EAGAIN) || errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			log.Printf("Listen Live DVSwitch: error de recepción: %v", err)
			return
		}
		pcm := pcmPayload(packet[:n], current.port)
		if len(pcm) == 0 {
			continue
		}
		audio := append([]byte(nil), pcm...)
		s.mu.Lock()
		for ch := range current.subs {
			select {
			case ch <- audio:
			default:
			}
		}
		s.mu.Unlock()
	}
}
