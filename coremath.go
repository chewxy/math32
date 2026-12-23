// The functions in this file are ported to Go from expf.c and tanhf.c, which are
// part of the CORE-MATH project (https://core-math.gitlabpages.inria.fr/).
//
// Copyright (c) 2022-2025 Alexei Sibidanov.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package math32

import "math"

// The functions in this file calculate with float64, and return the float32
// that is nearest to the exact result.
//
// The explicit float64 conversions of the products are needed: they prevent the
// compiler from fusing them with the next addition, which it only does on some
// architectures. The results are the same on all of them because of that.

// exp2Table contains the bits of 2**(i/64) as float64.
var exp2Table = [64]uint64{
	0x3ff0000000000000, 0x3ff02c9a3e778061, 0x3ff059b0d3158574, 0x3ff0874518759bc8,
	0x3ff0b5586cf9890f, 0x3ff0e3ec32d3d1a2, 0x3ff11301d0125b51, 0x3ff1429aaea92de0,
	0x3ff172b83c7d517b, 0x3ff1a35beb6fcb75, 0x3ff1d4873168b9aa, 0x3ff2063b88628cd6,
	0x3ff2387a6e756238, 0x3ff26b4565e27cdd, 0x3ff29e9df51fdee1, 0x3ff2d285a6e4030b,
	0x3ff306fe0a31b715, 0x3ff33c08b26416ff, 0x3ff371a7373aa9cb, 0x3ff3a7db34e59ff7,
	0x3ff3dea64c123422, 0x3ff4160a21f72e2a, 0x3ff44e086061892d, 0x3ff486a2b5c13cd0,
	0x3ff4bfdad5362a27, 0x3ff4f9b2769d2ca7, 0x3ff5342b569d4f82, 0x3ff56f4736b527da,
	0x3ff5ab07dd485429, 0x3ff5e76f15ad2148, 0x3ff6247eb03a5585, 0x3ff6623882552225,
	0x3ff6a09e667f3bcd, 0x3ff6dfb23c651a2f, 0x3ff71f75e8ec5f74, 0x3ff75feb564267c9,
	0x3ff7a11473eb0187, 0x3ff7e2f336cf4e62, 0x3ff82589994cce13, 0x3ff868d99b4492ed,
	0x3ff8ace5422aa0db, 0x3ff8f1ae99157736, 0x3ff93737b0cdc5e5, 0x3ff97d829fde4e50,
	0x3ff9c49182a3f090, 0x3ffa0c667b5de565, 0x3ffa5503b23e255d, 0x3ffa9e6b5579fdbf,
	0x3ffae89f995ad3ad, 0x3ffb33a2b84f15fb, 0x3ffb7f76f2fb5e47, 0x3ffbcc1e904bc1d2,
	0x3ffc199bdd85529c, 0x3ffc67f12e57d14b, 0x3ffcb720dcef9069, 0x3ffd072d4a07897c,
	0x3ffd5818dcfba487, 0x3ffda9e603db3285, 0x3ffdfc97337b9b5f, 0x3ffe502ee78b3ff6,
	0x3ffea4afa2a490da, 0x3ffefa1bee615a27, 0x3fff50765b6e4540, 0x3fffa7c1819e90d8,
}

func exp(x float32) float32 {
	const (
		Ln2Inv   = 0x1.71547652b82fep+0 // 1/ln(2)
		Ln2InvHi = 0x1.7154765p+0       // the same, in two parts
		Ln2InvLo = 0x1.5c17f0bbbe88p-31 //
		Big      = 0x1.8p46             // adding it rounds a float64 to a multiple of 1/64
		MaxErr   = 1.45e-10             // relative error of the fast polynomial
		MaxLog   = 0x42b17217           // bits of the largest x with a finite result
		MinLog   = 0xc2ce8ec0           // bits of the smallest x that needs no special case
		AbsMax   = 0x42b17217 << 1      // bits of the largest |x| that needs no special case
		AbsMin   = 0x37c9c09f << 1      // bits of the smallest |x| that needs no special case
		AbsInf   = uvinf << 1           //

		// fast polynomial for 2**h
		B1 = 0x1.62e42fef4c4e7p-1
		B2 = 0x1.ebfd1b232f475p-3
		B3 = 0x1.c6b19384ecd93p-5

		// accurate polynomial for (2**h - 1) / h
		C0 = 0x1.62e42fefa39efp-1
		C1 = 0x1.ebfbdff82c58fp-3
		C2 = 0x1.c6b08d702e0edp-5
		C3 = 0x1.3b2ab6fb92e5ep-7
		C4 = 0x1.5d886e6d54203p-10
		C5 = 0x1.430976b8ce6efp-13
	)

	z := float64(x)
	bits := Float32bits(x)
	if abs := bits << 1; abs > AbsMax || abs < AbsMin {
		switch {
		case abs < AbsMin:
			return float32(1 + float64(z*(1+float64(z*0.5))))
		case abs > AbsInf:
			return x + x // NaN
		case abs == AbsInf && bits != uvinf:
			return 0 // -Inf
		case bits < signMask && bits > MaxLog:
			return Inf(1)
		case bits > MinLog:
			// The result is either the smallest denormal, or 0.
			y := 0x1p-149 + float64((z+0x1.9d1d9fccf477p+6)*0x1.71547652b82edp-150)
			return float32(math.Max(y, 0x1p-151))
		}
	}

	// exp(x) = 2**(x/ln(2)) = 2**(n/64) * 2**h, with n an integer
	a := float64(Ln2Inv * z)
	u := a + Big
	n := Big - u // -n/64
	h := a + n
	ub := math.Float64bits(u)
	s := math.Float64frombits(exp2Table[ub&63] + ub>>6<<52)
	h2 := float64(h * h)
	r := (1 + float64(h*B1) + float64(h2*(B2+float64(h*B3)))) * s
	fast := float32(r)
	if fast == float32(r-float64(r*MaxErr)) {
		return fast
	}

	// The fast result is too close to the middle of two float32 to round it.
	h = float64(Ln2InvHi*z) + n + float64(Ln2InvLo*z)
	h2 = float64(h * h)
	p := C2 + float64(h*C3) + float64(h2*(C4+float64(h*C5)))
	p = C0 + float64(h*C1) + float64(h2*p)
	return float32(s + float64(float64(s*h)*p))
}

func tanh(x float32) float32 {
	const (
		// tanh(x) = x * N(x**2) / D(x**2)
		N1 = 0x1.30877b8b72d33p-3
		N2 = 0x1.694aa09ae9e5ep-8
		N3 = 0x1.4101377abb729p-14
		N4 = 0x1.e0392b1db0018p-22
		N5 = 0x1.2533756e546f7p-30
		N6 = 0x1.d62e5abe6ae8ap-41
		N7 = 0x1.b06be534182dep-54

		D1 = 0x1.ed99131b0ebeap-2
		D2 = 0x1.0d27ed6c95a69p-5
		D3 = 0x1.7cbdaca0e9fccp-11
		D4 = 0x1.b4e60b892578ep-18
		D5 = 0x1.a6f707c5c71abp-26
		D6 = 0x1.35a8b6e2cd94cp-35
		D7 = 0x1.ca8230677aa01p-47

		Max  = 0x41102cb3 // bits of the largest |x| with |tanh(x)| < 1
		Tiny = 0x39000000 // bits of 2**-13
	)

	abs := Float32bits(x) &^ signMask
	z := float64(x)
	switch {
	case abs > uvinf:
		return x + x // NaN
	case abs > Max:
		return Copysign(1, x)
	case abs == 0:
		return x // correctly return -0
	case abs < Tiny:
		return float32(z - float64(z*z*z)/3)
	}

	z2 := float64(z * z)
	z4 := float64(z2 * z2)
	z8 := float64(z4 * z4)
	n := 1 + float64(z2*N1) + float64(z4*(N2+float64(z2*N3))) +
		float64(z8*(N4+float64(z2*N5)+float64(z4*(N6+float64(z2*N7)))))
	d := 1 + float64(z2*D1) + float64(z4*(D2+float64(z2*D3))) +
		float64(z8*(D4+float64(z2*D5)+float64(z4*(D6+float64(z2*D7)))))
	return float32(z * n / d)
}
