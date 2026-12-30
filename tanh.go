package math32

// Tanh returns the hyperbolic tangent of x.
//
// Special cases are:
//
//	Tanh(±0) = ±0
//	Tanh(±Inf) = ±1
//	Tanh(NaN) = NaN
func Tanh(x float32) float32 {
	return tanh(x)
}

// tanh computes the hyperbolic tangent in pure float32 arithmetic.
// For |x| < 0.55 it evaluates an odd degree-11 Remez minimax polynomial;
// for 0.55 <= |x| <= 9.010913 it uses 1 - 2/(exp(2|x|) + 1).
// Results are within 1 ULP of the correctly rounded float32 across all 2**32 inputs.
func tanh(x float32) float32 {
	const (
		maxX = 0x41102cb3 // largest |x| with |tanh(x)| < 1 (~9.010913)
		tiny = 0x39800000 // 2**-12: below this, tanh(x) rounds to x
		mid  = 0x3f0ccccd // 0.55

		// Degree-4 Remez minimax polynomial in x**2 for (tanh(x) - x) / x**3 on [0, 0.55].
		p1 = float32(-0x1.555550p-2)
		p2 = float32(0x1.110e58p-3)
		p3 = float32(-0x1.b95c38p-5)
		p4 = float32(0x1.5af42ap-6)
		p5 = float32(-0x1.a50f98p-8)
	)

	bits := Float32bits(x)
	abs := bits &^ signMask
	if abs > maxX {
		if abs > uvinf {
			return x + x // NaN
		}
		return Float32frombits(0x3f800000 | bits&signMask) // ±1
	}
	if abs < mid {
		if abs < tiny {
			return x // also preserves ±0 and subnormals
		}
		z2 := x * x
		z4 := z2 * z2
		p := p1 + z2*p2 + z4*(p3+z2*(p4+z2*p5))
		return x + (x*z2)*p
	}

	// 0.55 <= |x| <= 9.010913 => 1.1 <= 2|x| <= 18.022 => k in [2, 26], always normal.
	ax := Float32frombits(abs)
	p, k := expKernel(ax + ax)
	e := p * Float32frombits(uint32(k+bias)<<shift)
	res := 1 - 2/(e+1)
	return Float32frombits(Float32bits(res) | bits&signMask)
}
