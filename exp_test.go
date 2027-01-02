package math32

import (
	"math"
	"os"
	"runtime"
	"sync"
	"testing"
)

func checkULP(t *testing.T, name string, f func(float32) float32, want func(float64) float64, x float32, maxDiff int64) {
	t.Helper()
	got, w := f(x), float32(want(float64(x)))
	diff := int64(Float32bits(got)) - int64(Float32bits(w)) // consecutive floats have consecutive bits
	if diff < -maxDiff || diff > maxDiff {
		t.Fatalf("%s(%v [%#08x]) = %v (%#08x), want %v (%#08x), diff = %d ULP",
			name, x, Float32bits(x), got, Float32bits(got), w, Float32bits(w), diff)
	}
}

// testAgainst compares f with the float64 function, from and to included.
// maxDiff is the maximum allowed ULP distance between the result and the nearest float32.
func testAgainst(t *testing.T, name string, f func(float32) float32, want func(float64) float64, from, to float32, maxDiff int64) {
	t.Helper()
	for x := from; x <= to; x += 0.00137 {
		checkULP(t, name, f, want, x, maxDiff)
	}
}

func TestExpTanhAccuracy(t *testing.T) {
	testAgainst(t, "Exp", Exp, math.Exp, -110, 95, 1)
	testAgainst(t, "Tanh", Tanh, math.Tanh, -12, 12, 1)
	testAgainst(t, "Exp2", Exp2, math.Exp2, -155, 130, 1)

	// Exhaustively sweep the tightest Tanh transition interval [0.55, 0.563) (~217k floats).
	for bits := uint32(0x3f0ccccd); bits <= 0x3f1020c5; bits++ {
		checkULP(t, "Tanh", Tanh, math.Tanh, Float32frombits(bits), 1)
		checkULP(t, "Tanh", Tanh, math.Tanh, -Float32frombits(bits), 1)
	}

	// Sample across all finite float32 magnitudes and both signs.
	for bits := uint32(0); bits < uvinf; bits += 9973 {
		for _, x := range []float32{Float32frombits(bits), -Float32frombits(bits)} {
			checkULP(t, "Exp", Exp, math.Exp, x, 1)
			checkULP(t, "Exp2", Exp2, math.Exp2, x, 1)
			checkULP(t, "Tanh", Tanh, math.Tanh, x, 1)
		}
	}
}

func TestExpTanhLimits(t *testing.T) {
	const smallest = SmallestNonzeroFloat32
	negZero := Float32frombits(signMask)
	// Exact bit-for-bit boundary expectations (overflow, underflow, exact values, special cases).
	for _, c := range []struct {
		name    string
		f       func(float32) float32
		x, want float32
	}{
		{"Exp", Exp, Float32frombits(0x42b17218), Inf(1)},
		{"Exp", Exp, 1.5e9, Inf(1)}, // previously returned 0 on amd64 asm
		{"Exp", Exp, MaxFloat32, Inf(1)},
		{"Exp", Exp, -MaxFloat32, 0},
		{"Exp", Exp, Float32frombits(0xc2cff1b4), smallest},
		{"Exp", Exp, Float32frombits(0xc2cff1b5), 0},
		{"Exp", Exp, 0, 1},
		{"Exp", Exp, negZero, 1},
		{"Exp", Exp, Inf(1), Inf(1)},
		{"Exp", Exp, Inf(-1), 0},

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

		{"Tanh", Tanh, 0, 0},
		{"Tanh", Tanh, negZero, negZero},
		{"Tanh", Tanh, smallest, smallest},
		{"Tanh", Tanh, -smallest, -smallest},
		{"Tanh", Tanh, Float32frombits(0x397fffff), Float32frombits(0x397fffff)},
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

	// Interior transition points checked to within 1 ULP of the nearest float32.
	for _, c := range []struct {
		name string
		f    func(float32) float32
		want func(float64) float64
		x    float32
	}{
		{"Exp", Exp, math.Exp, Float32frombits(0x42b17217)}, // largest finite result
		{"Exp", Exp, math.Exp, 88.5},                        // previously overflowed on amd64 asm
		{"Exp", Exp, math.Exp, Float32frombits(0x42aeac4f)},
		{"Exp", Exp, math.Exp, Float32frombits(0x42aeac50)},
		{"Exp", Exp, math.Exp, Float32frombits(0xc2aeac4f)},
		{"Exp", Exp, math.Exp, Float32frombits(0xc2aeac50)},
		{"Tanh", Tanh, math.Tanh, Float32frombits(0x39800000)},
		{"Tanh", Tanh, math.Tanh, Float32frombits(0x3f0ccccc)},
		{"Tanh", Tanh, math.Tanh, Float32frombits(0x3f0ccccd)},
	} {
		checkULP(t, c.name, c.f, c.want, c.x, 1)
	}
	if IsInf(Exp(88.5), 0) || IsInf(Exp(Float32frombits(0x42b17217)), 0) {
		t.Error("Exp near maxLog must remain finite")
	}
	if !IsNaN(Exp(NaN())) || !IsNaN(Exp2(NaN())) || !IsNaN(Tanh(NaN())) {
		t.Error("the result for NaN has to be NaN")
	}
}

// TestExpTanhExhaustive checks all 2**32 float32 inputs for Exp, Exp2, and Tanh
// when MATH32_EXHAUSTIVE is set (e.g. MATH32_EXHAUSTIVE=1 go test -run TestExpTanhExhaustive).
func TestExpTanhExhaustive(t *testing.T) {
	if os.Getenv("MATH32_EXHAUSTIVE") == "" {
		t.Skip("set MATH32_EXHAUSTIVE=1 to run full 2^32 sweep")
	}
	cases := []struct {
		name           string
		f              func(float32) float32
		want           func(float64) float64
		loBits, hiBits uint32
	}{
		{"Exp+", Exp, math.Exp, 0x00000000, 0x42b17220},
		{"Exp-", Exp, math.Exp, 0x80000000, 0xc2cff1c0},
		{"Exp2+", Exp2, math.Exp2, 0x00000000, 0x43010000},
		{"Exp2-", Exp2, math.Exp2, 0x80000000, 0xc3170000},
		{"Tanh+", Tanh, math.Tanh, 0x00000000, 0x41200000},
		{"Tanh-", Tanh, math.Tanh, 0x80000000, 0xc1200000},
	}
	nw := runtime.NumCPU()
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			total := uint64(tc.hiBits) - uint64(tc.loBits) + 1
			chunk := (total + uint64(nw) - 1) / uint64(nw)
			var wg sync.WaitGroup
			errs := make(chan string, nw)
			for w := 0; w < nw; w++ {
				s := uint64(tc.loBits) + uint64(w)*chunk
				e := s + chunk - 1
				if s > uint64(tc.hiBits) {
					break
				}
				if e > uint64(tc.hiBits) {
					e = uint64(tc.hiBits)
				}
				wg.Add(1)
				go func(s, e uint64) {
					defer wg.Done()
					for b := s; b <= e; b++ {
						x := Float32frombits(uint32(b))
						got := tc.f(x)
						want := float32(tc.want(float64(x)))
						gb, wb := Float32bits(got), Float32bits(want)
						if gb == wb {
							continue
						}
						diff := int64(gb) - int64(wb)
						if diff < -1 || diff > 1 {
							errs <- tc.name + ": ULP > 1"
							return
						}
					}
				}(s, e)
			}
			wg.Wait()
			close(errs)
			for msg := range errs {
				t.Fatal(msg)
			}
		})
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
