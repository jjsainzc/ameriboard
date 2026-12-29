package listenlive

// GSM synthesis adapted from https://github.com/cloudburrow/cloudburrow
// (internal/embedding/gsm.go), with RTP bit packing and ETSI lag handling.
//
// Copyright (c) 2026 The CloudBurrow Authors
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the “Software”), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED “AS IS”, WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

import (
	"encoding/binary"
	"errors"
)

const gsmFrameSize = 33

var (
	gsmFAC     = [8]int32{18431, 20479, 22527, 24575, 26623, 28671, 30719, 32767}
	gsmQLB     = [4]int32{3277, 11469, 21299, 32767}
	gsmB       = [8]int32{0, 0, 2048, -2560, 94, -1792, -341, -1144}
	gsmMIC     = [8]int32{-32, -32, -16, -16, -8, -8, -4, -4}
	gsmINVA    = [8]int32{13107, 13107, 13107, 13107, 19223, 17476, 31454, 29708}
	gsmLARBits = [8]uint{6, 6, 5, 5, 4, 4, 3, 3}
)

func gsmSat(v int32) int32    { return min(max(v, -32768), 32767) }
func gsmAdd(a, b int32) int32 { return gsmSat(a + b) }
func gsmSub(a, b int32) int32 { return gsmSat(a - b) }

func gsmMultR(a, b int32) int32 {
	if a == -32768 && b == -32768 {
		return 32767
	}
	return (a*b + 16384) >> 15
}

func gsmAbs(a int32) int32 {
	if a == -32768 {
		return 32767
	}
	if a < 0 {
		return -a
	}
	return a
}

func gsmAsr(a, n int32) int32 {
	if n >= 16 {
		if a < 0 {
			return -1
		}
		return 0
	}
	if n <= -16 {
		return 0
	}
	if n < 0 {
		return int32(int16(a << -n))
	}
	return a >> n
}

func gsmAsl(a, n int32) int32 {
	if n >= 16 {
		return 0
	}
	if n <= -16 {
		if a < 0 {
			return -1
		}
		return 0
	}
	if n < 0 {
		return gsmAsr(a, -n)
	}
	return int32(int16(a << n))
}

type gsmDecoder struct {
	dp    [120]int32
	larpp [8]int32
	v     [9]int32
	msr   int32
	nrp   int32
}

type gsmBits struct {
	b   []byte
	pos uint
}

func (r *gsmBits) get(n uint) int32 {
	var v int32
	for range n {
		v = v<<1 | int32((r.b[r.pos>>3]>>(7-(r.pos&7)))&1)
		r.pos++
	}
	return v
}

func (s *gsmDecoder) decode(frame []byte, out []byte) error {
	if len(frame) != gsmFrameSize || frame[0]>>4 != 0xd || len(out) < 320 {
		return errors.New("trama GSM inválida")
	}
	r := gsmBits{b: frame, pos: 4}
	var larc [8]int32
	for i := range larc {
		larc[i] = r.get(gsmLARBits[i])
	}
	var wt [160]int32
	for j := 0; j < 4; j++ {
		nc, bc, mc, xmaxc := r.get(7), r.get(2), r.get(2), r.get(6)
		var xmc [13]int32
		for i := range xmc {
			xmc[i] = r.get(3)
		}
		erp := gsmExcitation(mc, xmaxc, &xmc)
		if s.nrp == 0 {
			s.nrp = 40
		}
		nr := nc
		if nr < 40 || nr > 120 {
			nr = s.nrp
		}
		s.nrp = nr
		var drp [40]int32
		for k := range drp {
			var prev int32
			if i := k - int(nr); i < 0 {
				prev = s.dp[120+i]
			} else {
				prev = drp[i]
			}
			drp[k] = gsmAdd(erp[k], gsmMultR(gsmQLB[bc], prev))
		}
		copy(s.dp[:], s.dp[40:])
		copy(s.dp[80:], drp[:])
		copy(wt[40*j:], drp[:])
	}
	larpp := gsmLAR(&larc)
	prev := s.larpp
	s.larpp = larpp
	gsmSegments(&prev, &larpp, func(start, end int, rp *[8]int32) {
		for k := start; k < end; k++ {
			sri := wt[k]
			for i := 7; i >= 0; i-- {
				sri = gsmSub(sri, gsmMultR(rp[i], s.v[i]))
				s.v[i+1] = gsmAdd(s.v[i], gsmMultR(rp[i], sri))
			}
			s.v[0] = sri
			s.msr = gsmAdd(sri, gsmMultR(s.msr, 28180))
			binary.LittleEndian.PutUint16(out[k*2:], uint16(int16(gsmAdd(s.msr, s.msr)&^7)))
		}
	})
	return nil
}

// gsmAPCM obtiene el exponente y la mantisa del máximo cuantificado de un bloque.
func gsmAPCM(xmaxc int32) (exp, mant int32) {
	if xmaxc > 15 {
		exp = (xmaxc >> 3) - 1
	}
	mant = xmaxc - exp<<3
	if mant == 0 {
		return -4, 7
	}
	for mant <= 7 {
		mant = mant<<1 | 1
		exp--
	}
	return exp, mant - 8
}

func gsmExcitation(mc, xmaxc int32, xmc *[13]int32) (erp [40]int32) {
	exp, mant := gsmAPCM(xmaxc)
	factor := gsmFAC[mant]
	shift := gsmSub(6, exp)
	rounding := gsmAsl(1, gsmSub(shift, 1))
	for i := range xmc {
		t := (xmc[i]<<1 - 7) << 12
		t = gsmMultR(factor, t)
		t = gsmAdd(t, rounding)
		erp[int(mc)+3*i] = gsmAsr(t, shift)
	}
	return erp
}

func gsmLAR(larc *[8]int32) (larpp [8]int32) {
	for i := range larpp {
		t := int32(int16(gsmAdd(larc[i], gsmMIC[i]) << 10))
		t = gsmSub(t, gsmB[i]<<1)
		t = gsmMultR(gsmINVA[i], t)
		larpp[i] = gsmAdd(t, t)
	}
	return larpp
}

// gsmSegments interpola los coeficientes de reflexión en los cuatro tramos de la trama.
func gsmSegments(prev, current *[8]int32, filter func(start, end int, rp *[8]int32)) {
	segment := func(start, end int, interp func(p, c int32) int32) {
		var rp [8]int32
		for i := range rp {
			l := interp(prev[i], current[i])
			t := gsmAbs(l)
			switch {
			case t < 11059:
				t <<= 1
			case t < 20070:
				t += 11059
			default:
				t = gsmAdd(t>>2, 26112)
			}
			if l < 0 {
				t = -t
			}
			rp[i] = t
		}
		filter(start, end, &rp)
	}
	segment(0, 13, func(p, c int32) int32 { return gsmAdd(gsmAdd(p>>2, c>>2), p>>1) })
	segment(13, 27, func(p, c int32) int32 { return gsmAdd(p>>1, c>>1) })
	segment(27, 40, func(p, c int32) int32 { return gsmAdd(gsmAdd(p>>2, c>>2), c>>1) })
	segment(40, 160, func(_, c int32) int32 { return c })
}
