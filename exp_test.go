package math32

import (
	"math"
	"testing"
)

// testAgainst compares f with the float64 function, from and to included.
// maxDiff is how many float32 can be between the result and the nearest one.
func testAgainst(t *testing.T, name string, f func(float32) float32, want func(float64) float64, from, to float32, maxDiff int64) {
	for x := from; x <= to; x += 0.00137 {
		got, w := f(x), float32(want(float64(x)))
		diff := int64(Float32bits(got)) - int64(Float32bits(w)) // consecutive floats have consecutive bits
		if diff < -maxDiff || diff > maxDiff {
			t.Fatalf("%s(%v) = %v, want %v", name, x, got, w)
		}
	}
}

func TestExpTanhAccuracy(t *testing.T) {
	testAgainst(t, "exp", exp, math.Exp, -110, 95, 0)
	testAgainst(t, "tanh", tanh, math.Tanh, -12, 12, 0)
	testAgainst(t, "exp2", exp2, math.Exp2, -149, 127, 1)

	// all magnitudes
	for bits := uint32(0); bits < uvinf; bits += 9973 {
		for _, x := range []float32{Float32frombits(bits), -Float32frombits(bits)} {
			if got, want := exp(x), float32(math.Exp(float64(x))); got != want {
				t.Fatalf("exp(%v) = %v, want %v", x, got, want)
			}
			if got, want := tanh(x), float32(math.Tanh(float64(x))); Float32bits(got) != Float32bits(want) {
				t.Fatalf("tanh(%v) = %v, want %v", x, got, want)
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
		{"exp", exp, Float32frombits(0x42b17217), 3.4027985e38}, // largest finite result
		{"exp", exp, Float32frombits(0x42b17218), Inf(1)},
		{"exp", exp, Float32frombits(0xc2cff1b4), smallest},
		{"exp", exp, Float32frombits(0xc2cff1b5), 0},
		{"exp", exp, 0, 1},
		{"exp", exp, negZero, 1},
		{"exp", exp, Inf(1), Inf(1)},
		{"exp", exp, Inf(-1), 0},
		{"exp2", exp2, 127, 1.7014118e38},
		{"exp2", exp2, 128, Inf(1)},
		{"exp2", exp2, -149, smallest},
		{"exp2", exp2, Float32frombits(0xc315ffff), smallest}, // just above -150
		{"exp2", exp2, -150, 0},
		{"exp2", exp2, 0, 1},
		{"exp2", exp2, Inf(1), Inf(1)},
		{"exp2", exp2, Inf(-1), 0},
		{"tanh", tanh, 0, 0},
		{"tanh", tanh, negZero, negZero},
		{"tanh", tanh, smallest, smallest},
		{"tanh", tanh, Inf(1), 1},
		{"tanh", tanh, Inf(-1), -1},
	} {
		if got := c.f(c.x); Float32bits(got) != Float32bits(c.want) {
			t.Errorf("%s(%v) = %v, want %v", c.name, c.x, got, c.want)
		}
	}
	if !IsNaN(exp(NaN())) || !IsNaN(exp2(NaN())) || !IsNaN(tanh(NaN())) {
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

func BenchmarkExpGo(b *testing.B)      { benchmarkMixed(b, exp) }
func BenchmarkExp2Go(b *testing.B)     { benchmarkMixed(b, exp2) }
func BenchmarkTanh_mixed(b *testing.B) { benchmarkMixed(b, Tanh) }
