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
	if haveArchExp {
		return archExp(x)
	}
	return exp(x)
}

// Exp2 returns 2**x, the base-2 exponential of x.
//
// Special cases are the same as Exp.
func Exp2(x float32) float32 {
	if haveArchExp2 {
		return archExp2(x)
	}
	return exp2(x)
}

func exp2(x float32) float32 {
	const (
		Ln2Hi = 6.9313812256e-01
		Ln2Lo = 9.0580006145e-06

		Overflow  = 128  // 2**128 is larger than the largest float32
		Underflow = -150 // 2**-150 is rounded to 0
	)

	// special cases
	switch {
	case IsNaN(x):
		return x
	case x >= Overflow:
		return Inf(1)
	case x <= Underflow:
		return 0
	}

	// argument reduction; x = r×lg(e) + k with |r| ≤ ln(2)/2.
	// computed as r = hi - lo for extra precision.
	k := int(x + halfWithSign(x))
	t := x - float32(k)
	hi := t * Ln2Hi
	lo := -t * Ln2Lo

	// compute
	return expmulti(hi, lo, k)
}

// halfWithSign returns 0.5 with the sign of x, to round x to the nearest
// integer. It has no branches, because the sign is often unpredictable.
func halfWithSign(x float32) float32 {
	const half = 0x3f000000 // the bits of 0.5
	return Float32frombits(half | Float32bits(x)&signMask)
}

// exp1 returns e**r × 2**k where r = hi - lo and |r| ≤ ln(2)/2.
func expmulti(hi, lo float32, k int) float32 {
	const (
		P1 = float32(1.6666667163e-01)  /* 0x3e2aaaab */
		P2 = float32(-2.7777778450e-03) /* 0xbb360b61 */
		P3 = float32(6.6137559770e-05)  /* 0x388ab355 */
		P4 = float32(-1.6533901999e-06) /* 0xb5ddea0e */
		P5 = float32(4.1381369442e-08)  /* 0x3331bb4c */
	)

	r := hi - lo
	t := r * r
	c := r - t*(P1+t*(P2+t*(P3+t*(P4+t*P5))))
	y := 1 - ((lo - (r*c)/(2-c)) - hi)
	return scalb(y, k)
}

// scalb returns y × 2**k. It is a faster Ldexp for the results of expmulti,
// where y is close to 1. y has to be a positive normal number, and the result
// must not overflow.
func scalb(y float32, k int) float32 {
	const denormal = 32 // shifts the smallest results into the normal range

	bits := Float32bits(y)
	if int(bits>>shift)+k > 0 {
		return Float32frombits(bits + uint32(k)<<shift)
	}
	return Float32frombits(bits+uint32(k+denormal)<<shift) * (1.0 / (1 << denormal))
}
