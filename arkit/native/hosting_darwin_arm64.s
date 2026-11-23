//go:build darwin && arm64

#include "textflag.h"

GLOBL ·hostInitTrampolinePC(SB), NOPTR|RODATA, $8
DATA ·hostInitTrampolinePC(SB)/8, $·hostInitTrampoline(SB)

// C ABI input: target in x0, argument address in x1, metatype in x2.
// Swift ABI call: argument address in x0, swiftself metatype in x20.
TEXT ·hostInitTrampoline(SB), NOSPLIT|NOFRAME, $0
	SUB  $16, RSP
	STP  (R20, R30), (RSP)
	MOVD R0, R9
	MOVD R1, R0
	MOVD R2, R20
	BL   (R9)
	LDP  (RSP), (R20, R30)
	ADD  $16, RSP
	RET
