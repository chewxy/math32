//go:build !noasm
// +build !noasm

package math32

import "math"

const haveArchSqrt = true

// archSqrt is the f32.sqrt instruction: the compiler turns this expression into it, under Go
// and TinyGo. Unlike an assembly stub it inlines into Sqrt and its callers, which in WebAssembly
// saves a call that costs more than the root. Rounding the 64-bit root to 32 bits gives the
// correctly rounded 32-bit root, so the result is the same as sqrt's, bit for bit.
func archSqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }
