//go:build linux && (amd64 || arm64)

package mbelib

import (
	"encoding/binary"
	"errors"
	"math/bits"
	"sync"
	"unsafe"

	"modernc.org/libc"
)

// Decoder holds the synthesis state for one AMBE voice stream.
type Decoder struct {
	tls *libc.TLS
	mem [7]uintptr
}

var synthesisMu sync.Mutex

func New() (*Decoder, error) {
	d := &Decoder{tls: libc.NewTLS()}
	sizes := [...]uint64{
		uint64(unsafe.Sizeof(mbe_parms{})), uint64(unsafe.Sizeof(mbe_parms{})),
		uint64(unsafe.Sizeof(mbe_parms{})), 49, 320, 8, 1024,
	}
	for i, size := range sizes {
		d.mem[i] = libc.Xcalloc(d.tls, 1, size)
		if d.mem[i] == 0 {
			d.Close()
			return nil, errors.New("no se pudo reservar memoria para el decodificador AMBE")
		}
	}
	d.Reset()
	return d, nil
}

func (d *Decoder) Reset() {
	mbe_initMbeParms(d.tls, d.mem[0], d.mem[1], d.mem[2])
}

func (d *Decoder) Decode(bits [49]byte) [320]byte {
	synthesisMu.Lock()
	defer synthesisMu.Unlock()
	copy(unsafe.Slice((*byte)(unsafe.Pointer(d.mem[3])), len(bits)), bits[:])
	mbe_processAmbe2450Data(d.tls, d.mem[4], d.mem[5], d.mem[5]+4, d.mem[6],
		d.mem[3], d.mem[0], d.mem[1], d.mem[2], 3)
	samples := unsafe.Slice((*int16)(unsafe.Pointer(d.mem[4])), 160)
	var pcm [320]byte
	for i, sample := range samples {
		binary.LittleEndian.PutUint16(pcm[2*i:], uint16(sample/4))
	}
	return pcm
}

func (d *Decoder) Close() {
	if d.tls == nil {
		return
	}
	for _, ptr := range d.mem {
		if ptr != 0 {
			libc.Xfree(d.tls, ptr)
		}
	}
	d.tls.Close()
	d.tls = nil
}

// Golay24 decodes an extended Golay codeword and rejects uncorrectable errors.
func Golay24(code uint32) (uint16, bool) {
	synthesisMu.Lock()
	defer synthesisMu.Unlock()
	block := int64(code >> 1)
	mbe_checkGolayBlock__ccgo_gp(nil, unsafe.Pointer(&block))
	data := uint16(block)
	var parity uint32
	for i, generator := range golayGenerator {
		if data&(1<<uint(11-i)) != 0 {
			parity ^= uint32(generator)
		}
	}
	word := (uint32(data)<<11 | parity) << 1
	word |= uint32(bits.OnesCount32(word) & 1)
	return data, bits.OnesCount32(word^code) <= 3
}
