package echobridge

import (
	"context"
	"encoding/binary"
	"time"

	"ameriboard/internal/listenlive"
)

const (
	frameBytes = 320 // 20 ms de PCM a 8 kHz
	// Margen para no cortar la transmisión por el retardo normal entre paquetes.
	hangFrames = 30
	// Límite de la cola: descarta lo más antiguo si el origen va más deprisa.
	maxQueued = 100
)

// usrpPacket arma una trama de voz USRP (tipo 0).
func usrpPacket(sequence uint32, keyed bool, pcm []byte) []byte {
	packet := make([]byte, 32, 32+len(pcm))
	copy(packet, "USRP")
	binary.BigEndian.PutUint32(packet[4:], sequence)
	if keyed {
		binary.BigEndian.PutUint32(packet[12:], 1)
	}
	return append(packet, pcm...)
}

// voice reagrupa en bloques de envío la voz que Analog_Bridge entrega por USRP.
type voice struct{ pcm []byte }

// add procesa un paquete USRP; al soltar el PTT completa el bloque con silencio.
func (v *voice) add(packet []byte, send func([]byte)) {
	if len(packet) < 32 || string(packet[:4]) != "USRP" || binary.BigEndian.Uint32(packet[20:]) != 0 {
		return
	}
	if len(packet) == 32+frameBytes {
		v.pcm = append(v.pcm, packet[32:]...)
	}
	if binary.BigEndian.Uint32(packet[12:]) == 0 && len(v.pcm) > 0 {
		v.pcm = append(v.pcm, make([]byte, listenlive.SendBytes-len(v.pcm))...)
	}
	if len(v.pcm) >= listenlive.SendBytes {
		send(v.pcm[:listenlive.SendBytes])
		v.pcm = append(v.pcm[:0], v.pcm[listenlive.SendBytes:]...)
	}
}

// ptt convierte el audio que llega a ráfagas en transmisiones USRP continuas.
type ptt struct {
	queue    []byte
	sequence uint32
	keyed    bool
	silent   int
}

func (p *ptt) push(pcm []byte) {
	p.queue = append(p.queue, pcm...)
	if excess := len(p.queue) - maxQueued*frameBytes; excess > 0 {
		p.queue = p.queue[excess:]
	}
}

// next devuelve el paquete que toca enviar cada 20 ms, o nil en reposo.
func (p *ptt) next() []byte {
	frame := make([]byte, frameBytes)
	if len(p.queue) >= frameBytes {
		copy(frame, p.queue)
		p.queue = p.queue[frameBytes:]
		p.keyed, p.silent = true, 0
	} else if !p.keyed {
		return nil
	} else if p.silent++; p.silent > hangFrames {
		p.keyed, p.silent = false, 0
		return p.packet(false, nil)
	}
	return p.packet(true, frame)
}

func (p *ptt) packet(keyed bool, pcm []byte) []byte {
	packet := usrpPacket(p.sequence, keyed, pcm)
	p.sequence++
	return packet
}

// transmit envía el audio hasta que se cancela el contexto o se cierra el origen.
func transmit(ctx context.Context, audio <-chan []byte, send func([]byte)) error {
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	var state ptt
	for {
		select {
		case <-ctx.Done():
			return nil
		case pcm, ok := <-audio:
			if !ok {
				return errAudioClosed
			}
			state.push(pcm)
		case <-ticker.C:
			if packet := state.next(); packet != nil {
				send(packet)
			}
		}
	}
}
