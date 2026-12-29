//go:build linux && (amd64 || arm64)

package reflectorlive

import (
	"context"
	"errors"
	"sync"
	"time"

	mbelib "ameriboard/internal/nxdnlive/decoder"
)

const maxRelayListeners = 50

// Relays decodifica el audio de los reflectores que corren dentro de Ameriboard.
type Relays struct {
	subscribe   func(id string) (<-chan []byte, func(), error)
	mu          sync.Mutex
	listeners   int
	unsupported map[string]time.Time
}

type Relay struct {
	relays *Relays
	id     string
}

func NewRelays(subscribe func(id string) (<-chan []byte, func(), error)) *Relays {
	return &Relays{subscribe: subscribe, unsupported: map[string]time.Time{}}
}

func (r *Relays) Source(id string) Relay { return Relay{relays: r, id: id} }

func (r *Relays) UnsupportedMode(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return time.Now().Before(r.unsupported[id])
}

func (r Relay) Subscribe(context.Context) (<-chan []byte, func(), error) {
	relays := r.relays
	relays.mu.Lock()
	defer relays.mu.Unlock()
	if relays.listeners >= maxRelayListeners {
		return nil, nil, errors.New("demasiados oyentes")
	}
	packets, unsubscribe, err := relays.subscribe(r.id)
	if err != nil {
		return nil, nil, err
	}
	codec, err := mbelib.New()
	if err != nil {
		unsubscribe()
		return nil, nil, err
	}
	relays.listeners++
	audio := make(chan []byte, 16)
	go func() {
		defer close(audio)
		defer codec.Close()
		for packet := range packets {
			header, valid := decodeYSFHeader(packet)
			switch {
			case !valid:
			case header.frameType == 0 || header.frameType == 2:
				codec.Reset()
			case header.frameType == 1 && header.dataType == 2:
				relays.setUnsupported(r.id, time.Time{})
				select {
				case audio <- decodeYSFVoice(codec, packet):
				default:
				}
			case header.frameType == 1 && header.dataType != 1:
				relays.setUnsupported(r.id, time.Now().Add(10*time.Second))
			}
		}
	}()
	var once sync.Once
	return audio, func() {
		once.Do(func() {
			unsubscribe()
			relays.mu.Lock()
			relays.listeners--
			relays.mu.Unlock()
		})
	}, nil
}

func (r *Relays) setUnsupported(id string, until time.Time) {
	r.mu.Lock()
	r.unsupported[id] = until
	r.mu.Unlock()
}
