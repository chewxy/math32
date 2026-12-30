//go:build wasm && !tinygo && !noasm
// +build wasm,!tinygo,!noasm

#include "textflag.h"

// func archLog(x float32) float32
TEXT ·archLog(SB),NOSPLIT,$0
	JMP ·log(SB)

// func archRemainder(x, y float32) float32
TEXT ·archRemainder(SB),NOSPLIT,$0
	JMP ·remainder(SB)

// func archSqrt(x float32) float32
TEXT ·archSqrt(SB),NOSPLIT,$0
	JMP ·sqrt(SB)
