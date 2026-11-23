//go:build darwin && arm64

#include "textflag.h"

GLOBL ·hostInitTrampolinePC(SB), NOPTR|RODATA, $8
DATA ·hostInitTrampolinePC(SB)/8, $·hostInitTrampoline(SB)

// C ABI input: target in x0, argument address in x1, metatype in x2.
// Swift ABI call: argument address in x0, swiftself metatype in x20.
// Link the native x29/LR frame for Darwin unwinders. The x20 save lives
// below the frame record and does not interrupt the frame chain.
TEXT ·hostInitTrampoline(SB), NOSPLIT|NOFRAME, $0
	SUB  $32, RSP
	STP  (R29, R30), 16(RSP)
	ADD  $16, RSP, R29
	MOVD R20, (RSP)
	MOVD R0, R9
	MOVD R1, R0
	MOVD R2, R20
	BL   (R9)
	MOVD (RSP), R20
	LDP  16(RSP), (R29, R30)
	ADD  $32, RSP
	RET
