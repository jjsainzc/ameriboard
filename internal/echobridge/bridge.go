// Package echobridge une la conferencia EchoLink con un reflector YSF propio
// mediante una pareja dedicada de Analog_Bridge y MMDVM_Bridge:
//
//	TLB ⇄ PCM (Listen Live) ⇄ USRP ⇄ Analog_Bridge ⇄ MMDVM_Bridge ⇄ reflector
package echobridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	// Gateway es el nombre con el que el puente aparece en el reflector.
	Gateway    = "ECHOLINK"
	configFile = "echolink-bridge.json"
	retryDelay = 5 * time.Second

	maxRetryDelay = 5 * time.Minute
)

// Source es la conferencia EchoLink: PCM de 16 bits a 8 kHz en ambos sentidos.
type Source interface {
	Subscribe(context.Context) (<-chan []byte, func(), error)
	// Send recibe bloques de listenlive.SendBytes; from es la suscripción propia,
	// que no debe recibirlos de vuelta.
	Send(from <-chan []byte, pcm []byte) error
}

// Paths son las instalaciones de DVSwitch de las que se toman binarios e identidad.
type Paths struct {
	AnalogBridge, AnalogBridgeINI, MMDVMBridge, DMRIds, Subscribers string
}

func DefaultPaths() Paths {
	return Paths{
		AnalogBridge:    "/opt/Analog_Bridge/Analog_Bridge",
		AnalogBridgeINI: "/opt/Analog_Bridge/Analog_Bridge.ini",
		MMDVMBridge:     "/opt/MMDVM_Bridge/MMDVM_Bridge",
		DMRIds:          "/var/lib/mmdvm/DMRIds.dat",
		Subscribers:     "/var/lib/dvswitch/subscriber_ids.csv",
	}
}

type Status struct {
	ReflectorID string `json:"reflectorId"`
	Available   bool   `json:"available"`
	Running     bool   `json:"running"`
	Error       string `json:"error,omitempty"`
}

type settings struct {
	ReflectorID string `json:"reflectorId"`
}

// Bridge admite un solo destino porque solo hay una conferencia EchoLink.
type Bridge struct {
	dir    string
	paths  Paths
	source Source
	// port devuelve el puerto UDP del reflector si está en ejecución.
	port func(id string) (int, bool)

	control sync.Mutex // serializa arranques y paradas
	mu      sync.Mutex // protege el estado consultable
	status  Status
	cancel  context.CancelFunc
	done    chan struct{}
}

// New no arranca nada; source nil indica que Listen Live no está disponible.
func New(stateDir string, paths Paths, source Source, port func(string) (int, bool)) *Bridge {
	b := &Bridge{dir: stateDir, paths: paths, source: source, port: port}
	var saved settings
	if data, err := os.ReadFile(filepath.Join(stateDir, configFile)); err == nil {
		if err := json.Unmarshal(data, &saved); err != nil {
			log.Printf("Puente EchoLink: configuración descartada: %v", err)
		}
	}
	b.status.ReflectorID = saved.ReflectorID
	return b
}

// Start reanuda el puente guardado.
func (b *Bridge) Start() {
	b.control.Lock()
	defer b.control.Unlock()
	if id := b.Status().ReflectorID; id != "" {
		b.run(id)
	}
}

// Set cambia el reflector de destino; una cadena vacía desactiva el puente.
func (b *Bridge) Set(id string) error {
	b.control.Lock()
	defer b.control.Unlock()
	if id != "" {
		if err := b.check(); err != nil {
			return err
		}
	}
	data, err := json.Marshal(settings{ReflectorID: id})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(b.dir, configFile), data, 0o600); err != nil {
		return err
	}
	b.halt()
	b.mu.Lock()
	b.status = Status{ReflectorID: id}
	b.mu.Unlock()
	if id != "" {
		b.run(id)
	}
	return nil
}

func (b *Bridge) Status() Status {
	err := b.check()
	b.mu.Lock()
	status := b.status
	b.mu.Unlock()
	status.Available = err == nil
	if err != nil {
		status.Error = err.Error()
	} else if status.ReflectorID != "" {
		if _, ok := b.port(status.ReflectorID); !ok {
			status.Error = "El reflector de destino no está en ejecución"
		}
	}
	return status
}

// Close detiene los procesos sin olvidar la configuración.
func (b *Bridge) Close() {
	b.control.Lock()
	defer b.control.Unlock()
	b.halt()
}

func (b *Bridge) check() error {
	if b.source == nil {
		return errors.New("Listen Live de EchoLink no está disponible")
	}
	for _, path := range []string{b.paths.AnalogBridge, b.paths.AnalogBridgeINI, b.paths.MMDVMBridge} {
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("falta DVSwitch: %s", path)
		}
	}
	return nil
}

func (b *Bridge) run(id string) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	b.cancel, b.done = cancel, done
	go func() {
		defer close(done)
		delay, previous := retryDelay, ""
		for {
			started := time.Now()
			err := b.session(ctx, id)
			if ctx.Err() != nil {
				return
			}
			if time.Since(started) > maxRetryDelay {
				delay = retryDelay
			}
			// Sin TLB o DVSwitch se reintenta cada vez menos y sin llenar el registro.
			if message := err.Error(); message != previous {
				log.Printf("Puente EchoLink: %s; se reintentará", message)
				previous = message
			}
			b.report(false, err.Error())
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}
			delay = min(2*delay, maxRetryDelay)
		}
	}()
}

func (b *Bridge) halt() {
	if b.cancel == nil {
		return
	}
	b.cancel()
	<-b.done
	b.cancel = nil
}

func (b *Bridge) report(running bool, message string) {
	b.mu.Lock()
	b.status.Running, b.status.Error = running, message
	b.mu.Unlock()
}

// session mantiene el puente hasta que se cancela o falla una de sus partes.
func (b *Bridge) session(parent context.Context, id string) error {
	if err := b.check(); err != nil {
		return err
	}
	// Primero EchoLink: si TLB no responde no se llega a arrancar DVSwitch.
	audio, stop, err := b.source.Subscribe(parent)
	if err != nil {
		return fmt.Errorf("escuchar EchoLink: %w", err)
	}
	defer stop()
	ctx, cancel := context.WithCancelCause(parent)
	var wg sync.WaitGroup
	defer func() {
		cancel(nil)
		wg.Wait()
	}()

	loopback := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}
	usrp, err := net.ListenUDP("udp4", loopback)
	if err != nil {
		return err
	}
	wg.Go(func() {
		<-ctx.Done()
		usrp.Close()
	})
	gateway, err := net.ListenUDP("udp4", loopback)
	if err != nil {
		return err
	}
	wg.Go(func() {
		<-ctx.Done()
		gateway.Close()
	})

	ports, err := freePorts(4)
	if err != nil {
		return err
	}
	cfg := config{
		dir: filepath.Join(b.dir, "echolink-bridge"), paths: b.paths,
		usrpIn: ports[0], usrpOut: usrp.LocalAddr().(*net.UDPAddr).Port,
		ambeFromAB: ports[1], ambeToAB: ports[2],
		mmdvmLocal: ports[3], gateway: gateway.LocalAddr().(*net.UDPAddr).Port,
	}
	if err := cfg.write(); err != nil {
		return fmt.Errorf("preparar DVSwitch: %w", err)
	}

	wg.Go(func() { b.relay(gateway, id, cfg.mmdvmLocal) })
	for _, process := range cfg.processes(ctx) {
		if err := process.Start(); err != nil {
			return fmt.Errorf("arrancar %s: %w", filepath.Base(process.Path), err)
		}
		wg.Go(func() {
			err := process.Wait()
			cancel(fmt.Errorf("%s se detuvo: %v", filepath.Base(process.Path), err))
		})
	}
	// Regreso YSF → EchoLink.
	wg.Go(func() {
		var buf [2048]byte
		var back voice
		for {
			n, addr, err := usrp.ReadFromUDP(buf[:])
			if errors.Is(err, net.ErrClosed) {
				return
			}
			if err == nil && addr.IP.IsLoopback() {
				back.add(buf[:n], func(pcm []byte) { b.source.Send(audio, pcm) })
			}
		}
	})

	b.report(true, "")
	log.Printf("Puente EchoLink: activo hacia el reflector %s", id)
	defer b.report(false, "")

	target := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: cfg.usrpIn}
	if err := transmit(ctx, audio, func(packet []byte) {
		usrp.WriteToUDP(packet, target)
	}); err != nil {
		return err
	}
	return context.Cause(ctx)
}

// relay une MMDVM_Bridge con el puerto vigente del reflector en ambos sentidos.
func (b *Bridge) relay(conn *net.UDPConn, id string, mmdvmPort int) {
	loopback := net.IPv4(127, 0, 0, 1)
	reflector := 0
	var buf [2048]byte
	for {
		n, addr, err := conn.ReadFromUDP(buf[:])
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil || n < 4 || !addr.IP.Equal(loopback) {
			continue
		}
		switch {
		case addr.Port == mmdvmPort:
			if port, ok := b.port(id); ok {
				reflector = port
				conn.WriteToUDP(buf[:n], &net.UDPAddr{IP: loopback, Port: port})
			}
		case addr.Port == reflector:
			conn.WriteToUDP(buf[:n], &net.UDPAddr{IP: loopback, Port: mmdvmPort})
		}
	}
}

func freePorts(count int) ([]int, error) {
	ports := make([]int, count)
	for i := range ports {
		conn, err := net.ListenUDP("udp4", &net.UDPAddr{})
		if err != nil {
			return nil, err
		}
		// Se cierran juntos al final para que no se repitan.
		defer conn.Close()
		ports[i] = conn.LocalAddr().(*net.UDPAddr).Port
	}
	return ports, nil
}
