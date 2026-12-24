package glyphs

import "github.com/Alia5/SWOutlawsMixedInput/pattern"

// GamepadType *getGamepadType(inputDevices, GamepadType *type, int gamepad, bool ignoreOverride)
// Returns the override when it is a known type, the connected gamepad's type otherwise.
//
//	40 53                 push  rbx
//	48 83 EC imm8         sub   rsp, frame size
//	8B 81 disp32          mov   eax, [rcx+type override]
//	48 8B DA              mov   rbx, rdx
//	45 84 C9              test  r9b, r9b                  ; ignoreOverride
//	75 rel8               jnz   ask gamepad
//	83 F8 imm8            cmp   eax, last known type
//	77 rel8               ja    ask gamepad
//	89 02                 mov   [rdx], eax

var GetGamepadTypePattern = pattern.MustParse(
	"40 53 48 83 EC ?? 8B 81 ?? ?? ?? ?? 48 8B DA 45 84 C9 75 ?? 83 F8 ?? 77 ?? 89 02")
