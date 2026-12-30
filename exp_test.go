package math32

import (
	"math"
	"testing"
)

// testAgainst compares f with the float64 function, from and to included.
// maxDiff is the maximum allowed ULP distance between the result and the nearest float32.
func testAgainst(t *testing.T, name string, f func(float32) float32, want func(float64) float64, from, to float32, maxDiff int64) {
	t.Helper()
	for x := from; x <= to; x += 0.00137 {
		got, w := f(x), float32(want(float64(x)))
		diff := int64(Float32bits(got)) - int64(Float32bits(w)) // consecutive floats have consecutive bits
		if diff < -maxDiff || diff > maxDiff {
			t.Fatalf("%s(%v) = %v (%#08x), want %v (%#08x), diff = %d ULP",
				name, x, got, Float32bits(got), w, Float32bits(w), diff)
		}
	}
}

func TestExpTanhAccuracy(t *testing.T) {
	testAgainst(t, "Exp", Exp, math.Exp, -110, 95, 1)
	testAgainst(t, "Tanh", Tanh, math.Tanh, -12, 12, 1)
	testAgainst(t, "Exp2", Exp2, math.Exp2, -155, 130, 1)

	// Sample across all finite float32 magnitudes and both signs.
	for bits := uint32(0); bits < uvinf; bits += 9973 {
		for _, x := range []float32{Float32frombits(bits), -Float32frombits(bits)} {
			for _, tc := range []struct {
				name string
				f    func(float32) float32
				want func(float64) float64
			}{
				{"Exp", Exp, math.Exp},
				{"Exp2", Exp2, math.Exp2},
				{"Tanh", Tanh, math.Tanh},
			} {
				got, w := tc.f(x), float32(tc.want(float64(x)))
				diff := int64(Float32bits(got)) - int64(Float32bits(w))
				if diff < -1 || diff > 1 {
					t.Fatalf("%s(%v [%#08x]) = %v (%#08x), want %v (%#08x)",
						tc.name, x, Float32bits(x), got, Float32bits(got), w, Float32bits(w))
				}
			}
		}
	}
}

func TestExpTanhLimits(t *testing.T) {
	const smallest = SmallestNonzeroFloat32
	negZero := Float32frombits(signMask)
	for _, c := range []struct {
		name    string
		f       func(float32) float32
		x, want float32
	}{
		// Exp boundaries (including normal/subnormal, overflow, underflow, and large inputs).
		{"Exp", Exp, Float32frombits(0x42b17217), 3.4027985e38}, // largest finite result
		{"Exp", Exp, Float32frombits(0x42b17218), Inf(1)},
		{"Exp", Exp, 88.5, float32(math.Exp(88.5))}, // previously overflowed on amd64 asm
		{"Exp", Exp, 1.5e9, Inf(1)},                 // previously returned 0 on amd64 asm
		{"Exp", Exp, MaxFloat32, Inf(1)},
		{"Exp", Exp, -MaxFloat32, 0},
		{"Exp", Exp, Float32frombits(0x42aeac4f), float32(math.Exp(float64(Float32frombits(0x42aeac4f))))},
		{"Exp", Exp, Float32frombits(0x42aeac50), float32(math.Exp(float64(Float32frombits(0x42aeac50))))},
		{"Exp", Exp, Float32frombits(0xc2aeac4f), float32(math.Exp(float64(Float32frombits(0xc2aeac4f))))},
		{"Exp", Exp, Float32frombits(0xc2aeac50), float32(math.Exp(float64(Float32frombits(0xc2aeac50))))},
		{"Exp", Exp, Float32frombits(0xc2cff1b4), smallest},
		{"Exp", Exp, Float32frombits(0xc2cff1b5), 0},
		{"Exp", Exp, 0, 1},
		{"Exp", Exp, negZero, 1},
		{"Exp", Exp, Inf(1), Inf(1)},
		{"Exp", Exp, Inf(-1), 0},

		// Exp2 boundaries.
		{"Exp2", Exp2, 126, float32(math.Exp2(126))},
		{"Exp2", Exp2, -126, float32(math.Exp2(-126))},
		{"Exp2", Exp2, 127, 1.7014118e38},
		{"Exp2", Exp2, 128, Inf(1)},
		{"Exp2", Exp2, MaxFloat32, Inf(1)},
		{"Exp2", Exp2, -MaxFloat32, 0},
		{"Exp2", Exp2, -149, smallest},
		{"Exp2", Exp2, Float32frombits(0xc315ffff), smallest}, // just above -150
		{"Exp2", Exp2, -150, 0},
		{"Exp2", Exp2, 0, 1},
		{"Exp2", Exp2, negZero, 1},
		{"Exp2", Exp2, Inf(1), Inf(1)},
		{"Exp2", Exp2, Inf(-1), 0},

		// Tanh boundaries.
		{"Tanh", Tanh, 0, 0},
		{"Tanh", Tanh, negZero, negZero},
		{"Tanh", Tanh, smallest, smallest},
		{"Tanh", Tanh, -smallest, -smallest},
		{"Tanh", Tanh, Float32frombits(0x397fffff), Float32frombits(0x397fffff)},
		{"Tanh", Tanh, Float32frombits(0x39800000), float32(math.Tanh(float64(Float32frombits(0x39800000))))},
		{"Tanh", Tanh, Float32frombits(0x3f0ccccc), float32(math.Tanh(float64(Float32frombits(0x3f0ccccc))))},
		{"Tanh", Tanh, Float32frombits(0x3f0ccccd), float32(math.Tanh(float64(Float32frombits(0x3f0ccccd))))},
		{"Tanh", Tanh, Float32frombits(0x41102cb3), Float32frombits(0x3f7fffff)},
		{"Tanh", Tanh, Float32frombits(0x41102cb4), 1},
		{"Tanh", Tanh, -Float32frombits(0x41102cb3), -Float32frombits(0x3f7fffff)},
		{"Tanh", Tanh, -Float32frombits(0x41102cb4), -1},
		{"Tanh", Tanh, MaxFloat32, 1},
		{"Tanh", Tanh, -MaxFloat32, -1},
		{"Tanh", Tanh, Inf(1), 1},
		{"Tanh", Tanh, Inf(-1), -1},
	} {
		if got := c.f(c.x); Float32bits(got) != Float32bits(c.want) {
			t.Errorf("%s(%v [%#08x]) = %v (%#08x), want %v (%#08x)",
				c.name, c.x, Float32bits(c.x), got, Float32bits(got), c.want, Float32bits(c.want))
		}
	}
	if !IsNaN(Exp(NaN())) || !IsNaN(Exp2(NaN())) || !IsNaN(Tanh(NaN())) {
		t.Error("the result for NaN has to be NaN")
	}
}

var benchSink float32

func benchmarkMixed(b *testing.B, f func(float32) float32) {
	var in [4096]float32
	for i := range in {
		in[i] = float32(i*7919&4095)/512 - 4 // mixed signs
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchSink = f(in[i&4095])
	}
}

func BenchmarkExpMixed(b *testing.B)  { benchmarkMixed(b, Exp) }
func BenchmarkExp2Mixed(b *testing.B) { benchmarkMixed(b, Exp2) }
func BenchmarkTanhMixed(b *testing.B) { benchmarkMixed(b, Tanh) }
