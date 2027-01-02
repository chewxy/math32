package math32

const (
	expInvLn2 = float32(0x1.715476p+0)  // 1/ln(2)
	expLn2Hi  = float32(0x1.62e4p-1)    // 15-bit hi of ln(2): kf*expLn2Hi is exact for |k| <= 512
	expLn2Lo  = float32(0x1.7f7d1cp-20) // lo of ln(2)
	expMagic  = float32(0x1.8p+23)      // 1.5 * 2**23: adding rounds to nearest int
	expMagicB = 0x4b400000              // Float32bits(expMagic)

	// Degree-4 Remez minimax polynomial for (e**r - 1 - r) / r**2 on [-ln(2)/2, ln(2)/2]
	// (degree-6 overall approximation to e**r).
	expC2 = float32(0x1.fffffap-2)
	expC3 = float32(0x1.555480p-3)
	expC4 = float32(0x1.555972p-5)
	expC5 = float32(0x1.1246d8p-7)
	expC6 = float32(0x1.69ffb4p-10)

	// Degree-5 Remez minimax polynomial for (2**r - 1) / r on [-0.5, 0.5]
	// (degree-6 overall approximation to 2**r).
	exp2C1 = float32(0x1.62e430p-1)
	exp2C2 = float32(0x1.ebfbdap-3)
	exp2C3 = float32(0x1.c6aedcp-5)
	exp2C4 = float32(0x1.3b2f82p-7)
	exp2C5 = float32(0x1.5f4508p-10)
	exp2C6 = float32(0x1.4069c8p-13)
)

// expKernel performs range reduction x = k*ln(2) + r (|r| <= ln(2)/2) and
// returns (e**r, k). Kept small so it inlines into exp and tanh.
func expKernel(x float32) (float32, int32) {
	u := x*expInvLn2 + expMagic
	k := int32(Float32bits(u)) - expMagicB
	kf := u - expMagic
	r := (x - kf*expLn2Hi) - kf*expLn2Lo
	r2 := r * r
	p := 1 + (r + r2*((expC2+r*expC3)+r2*(expC4+r*expC5+r2*expC6)))
	return p, k
}

// exp2Kernel performs range reduction x = k + r (|r| <= 0.5) and returns (2**r, k).
// Kept small so it inlines into exp2.
func exp2Kernel(x float32) (float32, int32) {
	u := x + expMagic
	k := int32(Float32bits(u)) - expMagicB
	r := x - (u - expMagic)
	r2 := r * r
	p := 1 + (r*exp2C1 + r2*((exp2C2+r*exp2C3)+r2*(exp2C4+r*exp2C5+r2*exp2C6)))
	return p, k
}

// Exp returns e**x, the base-e exponential of x.
//
// Special cases are:
//
//	Exp(+Inf) = +Inf
//	Exp(-Inf) = 0
//	Exp(NaN) = NaN
//
// Very large values overflow to 0 or +Inf.
// Very small values underflow to 1.
func Exp(x float32) float32 {
	return exp(x)
}

// exp computes e**x in pure float32 arithmetic.
// Results are within 1 ULP of the correctly rounded float32 across all 2**32 inputs.
func exp(x float32) float32 {
	const (
		maxLog = 0x42b17217 // largest x with finite exp(x)
		minLog = 0xc2cff1b4 // smallest x with non-zero exp(x)
		hotMax = 0x42aeac50 // 87.336548: for |x| < hotMax, |k| <= 126 (always normal)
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
		p, k := expKernel(x)
		// Split 2**k into two normal power-of-2 factors so the intermediate
		// stays in normal range and subnormals are rounded only once.
		if k > 0 {
			return p * Float32frombits(uint32(k-32+bias)<<shift) * float32(0x1p+32)
		}
		return p * Float32frombits(uint32(k+32+bias)<<shift) * float32(0x1p-32)
	}

	p, k := expKernel(x)
	return p * Float32frombits(uint32(k+bias)<<shift)
}

// Exp2 returns 2**x, the base-2 exponential of x.
//
// Special cases are the same as Exp.
func Exp2(x float32) float32 {
	return exp2(x)
}

// exp2 computes 2**x in pure float32 arithmetic.
// Results are within 1 ULP of the correctly rounded float32 across all 2**32 inputs.
func exp2(x float32) float32 {
	const (
		hotMax    = 0x42fc0000 // 126.0: for |x| < 126, |k| <= 126 (always normal)
		overflow  = 128        // 2**128 overflows float32
		underflow = -150       // 2**-150 rounds to 0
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
		p, k := exp2Kernel(x)
		if k > 0 {
			return p * Float32frombits(uint32(k-32+bias)<<shift) * float32(0x1p+32)
		}
		return p * Float32frombits(uint32(k+32+bias)<<shift) * float32(0x1p-32)
	}

	p, k := exp2Kernel(x)
	return p * Float32frombits(uint32(k+bias)<<shift)
}
