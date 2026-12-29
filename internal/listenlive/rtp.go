package listenlive

/**
 * Este archivo contiene funciones para procesar paquetes RTP y RTCP
 * utilizados por el servicio Listen-live.
 */

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// gsmPayload extracts complete GSM frames from an RTP packet.
func gsmPayload(packet []byte) ([]byte, error) {
	if len(packet) < 12 || packet[0]>>6 != 2 || packet[1]&0x7f != 3 {
		return nil, errors.New("paquete RTP/GSM inválido")
	}
	offset := 12 + int(packet[0]&0x0f)*4
	if offset > len(packet) {
		return nil, errors.New("cabecera RTP truncada")
	}
	if packet[0]&0x10 != 0 {
		if offset+4 > len(packet) {
			return nil, errors.New("extensión RTP truncada")
		}
		offset += 4 + int(binary.BigEndian.Uint16(packet[offset+2:offset+4]))*4
	}
	end := len(packet)
	if packet[0]&0x20 != 0 {
		padding := int(packet[end-1])
		if padding == 0 || padding > end-offset {
			return nil, errors.New("relleno RTP inválido")
		}
		end -= padding
	}
	if offset > end || (end-offset)%gsmFrameSize != 0 || offset == end {
		return nil, fmt.Errorf("carga GSM inválida: %d bytes", end-offset)
	}
	return packet[offset:end], nil
}

// rtpGSM arma un paquete RTP con el SSRC que anuncia rtcpSDES.
func rtpGSM(encoder *gsmEncoder, sequence uint16, timestamp uint32, pcm []byte) []byte {
	packet := make([]byte, 12+len(pcm)/320*gsmFrameSize)
	packet[0], packet[1] = 0x80, 3
	binary.BigEndian.PutUint16(packet[2:], sequence)
	binary.BigEndian.PutUint32(packet[4:], timestamp)
	binary.BigEndian.PutUint32(packet[8:], 1)
	for i := range len(pcm) / 320 {
		encoder.encode(pcm[i*320:], packet[12+i*gsmFrameSize:])
	}
	return packet
}

func rtcpSDES() []byte {
	const name = "AMERIBOARDLISTEN"
	body := []byte{0, 0, 0, 1, 1, byte(len(name))}
	body = append(body, name...)
	body = append(body, 2, byte(len(name)))
	body = append(body, name...)
	body = append(body, 0)
	for len(body)%4 != 0 {
		body = append(body, 0)
	}
	packet := []byte{0x80, 201, 0, 1, 0, 0, 0, 1, 0x81, 202, 0, byte(len(body) / 4)}
	return append(packet, body...)
}

var rtcpBye = []byte{0x80, 201, 0, 1, 0, 0, 0, 1, 0x81, 203, 0, 1, 0, 0, 0, 1}
