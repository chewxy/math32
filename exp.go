package math32

// Exp returns e**x, the base-e exponential of x.
//
// Special cases are:
//
//	Exp(+Inf) = +Inf
//	Exp(NaN) = NaN
//
// Very large values overflow to 0 or +Inf.
// Very small values underflow to 1.
func Exp(x float32) float32 {
	return exp(x)
}

// exp computes e**x in pure float32 arithmetic using range reduction
// x = k*ln(2) + r (|r| <= ln(2)/2) and a degree-6 minimax polynomial for e**r.
// Kept as a leaf function (no calls) so the hot path avoids stack-frame overhead.
// Worst-case error is <= 1 ULP across all 2**32 float32 inputs.
func exp(x float32) float32 {
	const (
		invLn2 = float32(0x1.715476p+0)  // 1/ln(2)
		ln2Hi  = float32(0x1.62e4p-1)    // 15-bit hi of ln(2): kf*ln2Hi is exact for |k| <= 512
		ln2Lo  = float32(0x1.7f7d1cp-20) // lo of ln(2)
		magic  = float32(0x1.8p+23)      // 1.5 * 2**23: adding rounds to nearest int
		magicB = 0x4b400000              // Float32bits(magic)
		maxLog = 0x42b17217              // largest x with finite exp(x)
		minLog = 0xc2cff1b4              // smallest x with non-zero exp(x)
		hotMax = 0x42aeac50              // 87.336548: for |x| < hotMax, |k| <= 126 (always normal)

		// Degree-6 Remez minimax coefficients for (e**r - 1 - r) / r**2 on [-ln(2)/2, ln(2)/2].
		c2 = float32(0x1.fffffap-2)
		c3 = float32(0x1.555480p-3)
		c4 = float32(0x1.555972p-5)
		c5 = float32(0x1.1246d8p-7)
		c6 = float32(0x1.69ffb4p-10)
	)

	bits := Float32bits(x)
	abs := bits &^ signMask
	if abs >= hotMax {
		if abs > uvinf {
			return x + x // NaN
		}
		if bits < signMask {
			if bits > maxLog {
				return Float32frombits(uvinf) // +Inf
			}
		} else if bits > minLog {
			return 0
		}
		u := x*invLn2 + magic
		k := int32(Float32bits(u)) - magicB
		kf := u - magic
		r := (x - kf*ln2Hi) - kf*ln2Lo
		r2 := r * r
		p := 1 + (r + r2*((c2+r*c3)+r2*(c4+r*c5+r2*c6)))
		// Split 2**k into two normal power-of-2 factors so the intermediate
		// stays in normal range and subnormals are rounded only once.
		if k > 0 {
			return p * Float32frombits(uint32(k-32+bias)<<shift) * float32(0x1p+32)
		}
		return p * Float32frombits(uint32(k+32+bias)<<shift) * float32(0x1p-32)
	}

	u := x*invLn2 + magic
	k := int32(Float32bits(u)) - magicB
	kf := u - magic
	r := (x - kf*ln2Hi) - kf*ln2Lo
	r2 := r * r
	p := 1 + (r + r2*((c2+r*c3)+r2*(c4+r*c5+r2*c6)))
	return p * Float32frombits(uint32(k+bias)<<shift)
}

// Exp2 returns 2**x, the base-2 exponential of x.
//
// Special cases are the same as Exp.
func Exp2(x float32) float32 {
	return exp2(x)
}

// exp2 computes 2**x in pure float32 arithmetic using range reduction
// x = k + r (|r| <= 0.5) and a degree-6 minimax polynomial for 2**r.
// Kept as a leaf function (no calls) so the hot path avoids stack-frame overhead.
// Worst-case error is <= 1 ULP across all 2**32 float32 inputs.
func exp2(x float32) float32 {
	const (
		magic     = float32(0x1.8p+23)
		magicB    = 0x4b400000
		hotMax    = 0x42fc0000 // 126.0: for |x| < 126, |k| <= 126 (always normal)
		overflow  = 128        // 2**128 overflows float32
		underflow = -150       // 2**-150 rounds to 0

		// Degree-6 Remez minimax coefficients for (2**r - 1) / r on [-0.5, 0.5].
		c1 = float32(0x1.62e430p-1)
		c2 = float32(0x1.ebfbdap-3)
		c3 = float32(0x1.c6aedcp-5)
		c4 = float32(0x1.3b2f82p-7)
		c5 = float32(0x1.5f4508p-10)
		c6 = float32(0x1.4069c8p-13)
	)

	abs := Float32bits(x) &^ signMask
	if abs >= hotMax {
		if abs > uvinf {
			return x + x // NaN
		}
		if x >= overflow {
			return Float32frombits(uvinf) // +Inf
		}
		if x <= underflow {
			return 0
		}
		u := x + magic
		k := int32(Float32bits(u)) - magicB
		r := x - (u - magic)
		r2 := r * r
		p := 1 + (r*c1 + r2*((c2+r*c3)+r2*(c4+r*c5+r2*c6)))
		if k > 0 {
			return p * Float32frombits(uint32(k-32+bias)<<shift) * float32(0x1p+32)
		}
		return p * Float32frombits(uint32(k+32+bias)<<shift) * float32(0x1p-32)
	}

	u := x + magic
	k := int32(Float32bits(u)) - magicB
	r := x - (u - magic)
	r2 := r * r
	p := 1 + (r*c1 + r2*((c2+r*c3)+r2*(c4+r*c5+r2*c6)))
	return p * Float32frombits(uint32(k+bias)<<shift)
}
