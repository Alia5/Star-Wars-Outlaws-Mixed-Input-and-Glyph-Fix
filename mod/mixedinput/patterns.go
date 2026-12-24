package mixedinput

import "github.com/Alia5/SWOutlawsMixedInput/pattern"

const activeDeviceDispOffset = 9 // 8B 81 disp32

// bool setActiveDevice(inputDevices, DeviceType device)
// The only store of the active device, which picks keyboard or gamepad prompts. The event dispatch calls it
// with Mouse for every raw mouse packet, zero movement included, and for the wheel.
//
//	40 55                 push  rbp
//	57                    push  rdi
//	48 83 EC imm8         sub   rsp, frame size
//	8B 81 disp32          mov   eax, [rcx+active device]
//	89 D5                 mov   ebp, edx
//	48 89 CF              mov   rdi, rcx
//	39 C2                 cmp   edx, eax
//	0F 84 rel32           jz    return false

var SetActiveDevicePattern = pattern.MustParse(
	"40 55 57 48 83 EC ?? 8B 81 ?? ?? ?? ?? 89 D5 48 89 CF 39 C2 0F 84")
