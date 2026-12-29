package listenlive

import (
	"encoding/binary"
	"math"
)

// Codificador GSM 06.10. El análisis usa coma flotante (no es idéntico bit a bit
// a la referencia), pero cuantifica y reconstruye igual que el decodificador.

var (
	gsmA     = [8]float64{20, 20, 20, 20, 13.637, 15, 8.334, 8.824}
	gsmLARB  = [8]float64{0, 0, 4, -5, 0.184, -3.5, -0.666, -2.235}
	gsmMAC   = [8]int32{31, 31, 15, 15, 7, 7, 3, 3}
	gsmNRFAC = [8]int32{29128, 26215, 23832, 21846, 20165, 18725, 17476, 16384}
	// Filtro de ponderación RPE en unidades de 1/8192.
	gsmH = [11]float64{-134, -374, 0, 2054, 5741, 8192, 5741, 2054, 0, -374, -134}
)

type gsmEncoder struct {
	x1, y1, s1 float64    // filtro de continua y preénfasis
	u          [8]float64 // filtro de análisis de corto plazo
	larpp      [8]int32
	dp         [120]float64 // residuo reconstruido, como lo verá el decodificador
}

type gsmWriter struct {
	b   []byte
	pos uint
}

func (w *gsmWriter) put(n uint, v int32) {
	for i := int(n) - 1; i >= 0; i-- {
		w.b[w.pos>>3] |= byte((v>>i)&1) << (7 - (w.pos & 7))
		w.pos++
	}
}

// encode convierte 160 muestras PCM (320 bytes) en una trama de 33 bytes.
func (s *gsmEncoder) encode(pcm, frame []byte) {
	var so [160]float64
	for k := range so {
		x := float64(int16(binary.LittleEndian.Uint16(pcm[2*k:]))) / 2
		s.y1 = x - s.x1 + s.y1*32735/32768
		s.x1 = x
		so[k] = s.y1 - s.s1*28180/32768
		s.s1 = s.y1
	}

	clear(frame[:gsmFrameSize])
	w := gsmWriter{b: frame}
	w.put(4, 0xd)
	larc := gsmQuantizeLAR(&so)
	for i := range larc {
		w.put(gsmLARBits[i], larc[i])
	}

	larpp := gsmLAR(&larc)
	prev := s.larpp
	s.larpp = larpp
	var d [160]float64
	gsmSegments(&prev, &larpp, func(start, end int, rp *[8]int32) {
		for k := start; k < end; k++ {
			di, sav := so[k], so[k]
			for i := range s.u {
				ui, r := s.u[i], float64(rp[i])/32768
				s.u[i] = sav
				sav = ui + r*di
				di += r * ui
			}
			d[k] = di
		}
	})
	for j := range 4 {
		s.subframe(d[40*j:40*j+40], &w)
	}
}

// gsmQuantizeLAR calcula los coeficientes de reflexión (Levinson-Durbin) y los
// cuantifica como razones logarítmicas de área.
func gsmQuantizeLAR(so *[160]float64) (larc [8]int32) {
	var acf [9]float64
	for lag := range acf {
		for k := lag; k < len(so); k++ {
			acf[lag] += so[k] * so[k-lag]
		}
	}
	var reflection [8]float64
	var a [9]float64
	energy := acf[0]
	for m := 1; m <= 8 && energy > 0; m++ {
		acc := acf[m]
		for i := 1; i < m; i++ {
			acc += a[i] * acf[m-i]
		}
		k := -acc / energy
		if math.Abs(k) >= 1 {
			break
		}
		reflection[m-1] = k
		previous := a
		for i := 1; i < m; i++ {
			a[i] = previous[i] + k*previous[m-i]
		}
		a[m] = k
		energy *= 1 - k*k
	}
	for i, r := range reflection {
		lar := math.Abs(r)
		switch {
		case lar < 0.675:
		case lar < 0.95:
			lar = 2*lar - 0.675
		default:
			lar = 8*lar - 6.375
		}
		value := int32(math.Round(gsmA[i]*math.Copysign(lar, r) + gsmLARB[i]))
		larc[i] = min(max(value, gsmMIC[i]), gsmMAC[i]) - gsmMIC[i]
	}
	return larc
}

func (s *gsmEncoder) subframe(d []float64, w *gsmWriter) {
	// Predicción de largo plazo: el retardo que mejor explica el subbloque.
	lag, best, gain := 40, 0.0, 0.0
	for n := 40; n <= 120; n++ {
		var cross, power float64
		for k := range 40 {
			past := s.dp[120+k-n]
			cross += d[k] * past
			power += past * past
		}
		if cross > 0 && cross*cross/power > best {
			lag, best, gain = n, cross*cross/power, cross/power
		}
	}
	bc := int32(0)
	for _, limit := range [3]float64{0.2, 0.5, 0.8} {
		if gain > limit {
			bc++
		}
	}
	var predicted, e [40]float64
	for k := range e {
		predicted[k] = float64(gsmQLB[bc]) / 32768 * s.dp[120+k-lag]
		e[k] = d[k] - predicted[k]
	}

	var x [40]float64
	for k := range x {
		for i, h := range gsmH {
			if n := k + i - 5; n >= 0 && n < 40 {
				x[k] += e[n] * h / 8192
			}
		}
	}
	mc, strongest := 0, -1.0
	for m := range 4 {
		var power float64
		for i := range 13 {
			power += x[m+3*i] * x[m+3*i]
		}
		if power > strongest {
			mc, strongest = m, power
		}
	}
	var xm [13]int32
	var xmax int32
	for i := range xm {
		xm[i] = gsmSat(int32(math.Round(x[mc+3*i])))
		xmax = max(xmax, gsmAbs(xm[i]))
	}
	var scale int32
	for t := xmax >> 9; t > 0 && scale < 6; t >>= 1 {
		scale++
	}
	xmaxc := xmax>>(scale+5) + scale<<3
	exp, mant := gsmAPCM(xmaxc)
	var xmc [13]int32
	for i := range xmc {
		t := int32(int16(xm[i] << (6 - exp)))
		xmc[i] = min(max((t*gsmNRFAC[mant]>>15)>>12+4, 0), 7)
	}

	w.put(7, int32(lag))
	w.put(2, bc)
	w.put(2, int32(mc))
	w.put(6, xmaxc)
	for _, v := range xmc {
		w.put(3, v)
	}

	erp := gsmExcitation(int32(mc), xmaxc, &xmc)
	copy(s.dp[:], s.dp[40:])
	for k := range 40 {
		s.dp[80+k] = min(max(float64(erp[k])+predicted[k], -32768), 32767)
	}
}
