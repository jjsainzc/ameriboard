//go:build linux && (amd64 || arm64)

package reflectorlive

import (
	"bytes"
	"encoding/binary"
	"math"
	"math/bits"

	mbelib "ameriboard/internal/nxdnlive/decoder"
)

const (
	ysfPCMMinActiveDBFS = -55.0
	ysfPCMTargetDBFS    = -23.0
	ysfPCMMaxGain       = 8.0
)

type ysfHeader struct {
	frameType byte
	dataType  byte
}

func bitAt(data []byte, bit int) byte {
	return (data[bit/8] >> uint(7-bit%8)) & 1
}

// YSF FICH uses a 16-state, rate-1/2 convolutional code followed by Golay.
func decodeYSFHeader(packet []byte) (ysfHeader, bool) {
	if len(packet) != 155 || !bytes.Equal(packet[:4], []byte("YSFD")) ||
		!bytes.Equal(packet[35:40], []byte{0xd4, 0x71, 0xc9, 0x63, 0x4d}) {
		return ysfHeader{}, false
	}
	fich := packet[40:65]
	var metric [16]int
	for i := 1; i < len(metric); i++ {
		metric[i] = 1000
	}
	var previous [100][16]byte
	for step := 0; step < 100; step++ {
		encodedBit := 2 * ((step%5)*20 + step/5)
		first, second := bitAt(fich, encodedBit), bitAt(fich, encodedBit+1)
		var next [16]int
		for i := range next {
			next[i] = 1000
		}
		for state, cost := range metric {
			for value := 0; value < 2; value++ {
				g1 := byte(value ^ (state>>2)&1 ^ (state>>3)&1)
				g2 := byte(value ^ state&1 ^ (state>>1)&1 ^ (state>>3)&1)
				target := ((state << 1) | value) & 15
				distance := cost + bits.OnesCount8((g1^first)<<1|(g2^second))
				if distance < next[target] {
					next[target] = distance
					previous[step][target] = byte(state)
				}
			}
		}
		metric = next
	}
	var decoded [100]byte
	state := byte(0)
	for step := 99; step >= 0; step-- {
		decoded[step] = state & 1
		state = previous[step][state]
	}
	var raw [6]byte
	for block := 0; block < 4; block++ {
		var word uint32
		for _, bit := range decoded[block*24 : (block+1)*24] {
			word = word<<1 | uint32(bit)
		}
		value, valid := mbelib.Golay24(word)
		if !valid {
			return ysfHeader{}, false
		}
		for i := 0; i < 12; i++ {
			index := block*12 + i
			raw[index/8] |= byte((value>>uint(11-i))&1) << uint(7-index%8)
		}
	}
	var crc uint16
	for _, value := range raw[:4] {
		crc ^= uint16(value) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	crc = ^crc
	if raw[4] != byte(crc>>8) || raw[5] != byte(crc) {
		return ysfHeader{}, false
	}
	return ysfHeader{frameType: raw[0] >> 6, dataType: raw[2] & 3}, true
}

// decodeYSFVoice convierte un paquete DN/VD2 en PCM de 8 kHz.
func decodeYSFVoice(codec *mbelib.Decoder, packet []byte) []byte {
	frames := ysfVoiceFrames(packet)
	pcm := make([]byte, 0, len(frames)*320)
	for _, frame := range frames {
		samples := codec.Decode(frame)
		pcm = append(pcm, samples[:]...)
	}
	boostYSFPCM(pcm)
	return pcm
}

func boostYSFPCM(pcm []byte) {
	if len(pcm) == 0 {
		return
	}
	sumSquares := 0.0
	samples := len(pcm) / 2
	for i := 0; i+1 < len(pcm); i += 2 {
		sample := float64(int16(binary.LittleEndian.Uint16(pcm[i:])))
		sumSquares += sample * sample
	}
	rmsDBFS := 20 * math.Log10(math.Sqrt(sumSquares/float64(samples))/32768)
	gain := 1.0
	if rmsDBFS >= ysfPCMMinActiveDBFS {
		gain = math.Pow(10, (ysfPCMTargetDBFS-rmsDBFS)/20)
		if gain > ysfPCMMaxGain {
			gain = ysfPCMMaxGain
		}
	}
	if gain <= 1 {
		return
	}
	for i := 0; i+1 < len(pcm); i += 2 {
		sample := int32(math.Round(float64(int16(binary.LittleEndian.Uint16(pcm[i:]))) * gain))
		if sample > 32767 {
			sample = 32767
		} else if sample < -32768 {
			sample = -32768
		}
		binary.LittleEndian.PutUint16(pcm[i:], uint16(int16(sample)))
	}
}

func ysfVoiceFrames(packet []byte) [][49]byte {
	frames := make([][49]byte, 5)
	for frame := range frames {
		channel := packet[70+18*frame : 83+18*frame]
		var unwhitened [104]byte
		lfsr := uint16(0x1c9)
		for i := range unwhitened {
			source := (i%26)*4 + i/26
			unwhitened[i] = bitAt(channel, source) ^ byte(lfsr&1)
			lfsr = lfsr>>1 | ((lfsr^(lfsr>>4))&1)<<8
		}
		for i := 0; i < 27; i++ {
			base := i * 3
			unwhitenedBit := unwhitened[base] + unwhitened[base+1] + unwhitened[base+2]
			if unwhitenedBit >= 2 {
				frames[frame][i] = 1
			}
		}
		copy(frames[frame][27:], unwhitened[81:103])
	}
	return frames
}
