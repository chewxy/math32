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
// Worst-case error is <= 1 ULP across all 2**32 float32 inputs.
func tanh(x float32) float32 {
	const (
		maxX = 0x41102cb3 // largest |x| with |tanh(x)| < 1 (~9.010913)
		tiny = 0x39800000 // 2**-12: below this, tanh(x) rounds to x
		mid  = 0x3f0ccccd // 0.55

		// Degree-5 Remez minimax coefficients for (tanh(x) - x) / x**3 in x**2 on [0, 0.55].
		p1 = float32(-0x1.555550p-2)
		p2 = float32(0x1.110e58p-3)
		p3 = float32(-0x1.b95c38p-5)
		p4 = float32(0x1.5af42ap-6)
		p5 = float32(-0x1.a50f98p-8)

		invLn2 = float32(0x1.715476p+0)
		ln2Hi  = float32(0x1.62e4p-1)
		ln2Lo  = float32(0x1.7f7d1cp-20)
		magic  = float32(0x1.8p+23)
		magicB = 0x4b400000

		c2 = float32(0x1.fffffap-2)
		c3 = float32(0x1.555480p-3)
		c4 = float32(0x1.555972p-5)
		c5 = float32(0x1.1246d8p-7)
		c6 = float32(0x1.69ffb4p-10)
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
	y := ax + ax
	u := y*invLn2 + magic
	k := int32(Float32bits(u)) - magicB
	kf := u - magic
	r := (y - kf*ln2Hi) - kf*ln2Lo
	r2 := r * r
	e := (1 + (r + r2*((c2+r*c3)+r2*(c4+r*c5+r2*c6)))) * Float32frombits(uint32(k+bias)<<shift)
	res := 1 - 2/(e+1)
	return Float32frombits(Float32bits(res) | bits&signMask)
}
