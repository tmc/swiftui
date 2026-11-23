//go:build darwin && arm64

#include "textflag.h"

GLOBL ·CallerPC(SB), NOPTR|RODATA, $8
DATA ·CallerPC(SB)/8, $·caller(SB)
GLOBL ·TargetPC(SB), NOPTR|RODATA, $8
DATA ·TargetPC(SB)/8, $·target(SB)

// Call the shim with target and the address of the backtrace buffer.
// Use different sentinels for the C caller's x20 and swiftself.
TEXT ·caller(SB), NOSPLIT|NOFRAME, $0
	SUB  $32, RSP
	STP  (R29, R30), 16(RSP)
	ADD  $16, RSP, R29
	MOVD R20, (RSP)
	MOVD $111, R20
	MOVD R0, R9
	MOVD R1, R0
	MOVD R2, R1
	MOVD $222, R2
	BL   (R9)
	CMP  $111, R20
	BEQ  restored
	MOVD $-1, R0
restored:
	MOVD (RSP), R20
	LDP  16(RSP), (R29, R30)
	ADD  $32, RSP
	RET

// The shim's single argument is a pointer to the backtrace function and
// a 16-word output buffer. Call backtrace on the same native stack.
TEXT ·target(SB), NOSPLIT|NOFRAME, $0
	CMP  $222, R20
	BEQ  trace
	MOVD $-2, R0
	RET
trace:
	SUB  $16, RSP
	STP  (R29, R30), (RSP)
	MOVD RSP, R29
	MOVD (R0), R9
	ADD  $8, R0, R0
	MOVD $16, R1
	BL   (R9)
	LDP  (RSP), (R29, R30)
	ADD  $16, RSP
	RET
