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

const (
	shipInputDevicesOffset      = 32 // 48 8B 05 rel32
	shipMouseSteeringJumpOffset = 58 // 75 rel8
)

// updateShipMouseSteering(input, tuning, vec2 *cursor, vec2 *steering, bool)
// Moves the ship's steering cursor by the raw mouse delta. Zeroes cursor and steering instead while the gamepad
// is the active device. The caller adds the stick to the steering in both cases.
//
//	40 53                 push  rbx
//	57                    push  rdi
//	41 54                 push  r12
//	41 57                 push  r15
//	48 81 EC imm32        sub   rsp, frame size
//	48 8B 05 rel32        mov   rax, [security cookie]
//	48 33 C4              xor   rax, rsp
//	48 89 84 24 disp32    mov   [rsp+cookie], rax
//	48 8B 05 rel32        mov   rax, [input devices]
//	49 8B F9              mov   rdi, r9
//	49 8B D8              mov   rbx, r8
//	4C 8B FA              mov   r15, rdx
//	4C 8B E1              mov   r12, rcx
//	83 B8 disp32 02       cmp   [rax+active device], Gamepad
//	75 rel8               jnz   mouse steering

var UpdateShipMouseSteeringPattern = pattern.MustParse(
	"40 53 57 41 54 41 57 48 81 EC ?? ?? ?? ?? 48 8B 05 ?? ?? ?? ?? 48 33 C4 48 89 84 24 ?? ?? ?? ?? " +
		"48 8B 05 ?? ?? ?? ?? 49 8B F9 49 8B D8 4C 8B FA 4C 8B E1 83 B8 ?? ?? ?? ?? 02 75")

const shipMouseMovementDispOffset = 25 // C4 C1 6A 59 84 24 disp32

// In updateShipMouseSteering: adds the frame's raw mouse movement, a vec2 in the input, to the cursor.
//
//	C5 F8 57 C0           vxorps xmm0, xmm0, xmm0
//	C5 FA 2A 44 24 disp8  vcvtsi2ss xmm0, [rsp+mouse sensitivity setting]
//	C4 C1 7A 59 97 disp32 vmulss xmm2, xmm0, [r15+sensitivity]
//	C4 C1 6A 59 84 24 disp32 vmulss xmm0, xmm2, [r12+mouse movement]
//	C5 FA 58 3B           vaddss xmm7, xmm0, [rbx]
//	C5 EA 59 C1           vmulss xmm0, xmm2, xmm1
//	C5 FA 58 73 04        vaddss xmm6, xmm0, [rbx+4]

var ShipMouseMovementPattern = pattern.MustParse(
	"C5 F8 57 C0 C5 FA 2A 44 24 ?? C4 C1 7A 59 97 ?? ?? ?? ?? C4 C1 6A 59 84 24 ?? ?? ?? ?? " +
		"C5 FA 58 3B C5 EA 59 C1 C5 FA 58 73 04")

// void dispatchEvent(ui, event)
// Every UI event goes through here, raw mouse movement included.
//
//	40 55                 push  rbp
//	53                    push  rbx
//	57                    push  rdi
//	48 8B EC              mov   rbp, rsp
//	48 83 EC imm8         sub   rsp, frame size
//	80 3D rel32 00        cmp   [ui disabled], 0
//	48 8B FA              mov   rdi, rdx
//	48 8B D9              mov   rbx, rcx
//	0F 85 rel32           jnz   return
//	83 7A disp8 00        cmp   [rdx+event time], 0

var DispatchEventPattern = pattern.MustParse(
	"40 55 53 57 48 8B EC 48 83 EC ?? 80 3D ?? ?? ?? ?? 00 48 8B FA 48 8B D9 0F 85 ?? ?? ?? ?? 83 7A ?? 00")

// void updateMenuCursor(menuCursor)
// Called once per frame, in gameplay and in menus.
//
//	40 53                 push  rbx
//	55                    push  rbp
//	48 83 EC imm8         sub   rsp, frame size
//	48 8B D9              mov   rbx, rcx
//	48 8B 0D rel32        mov   rcx, [game manager]
//	E8 rel32              call  get viewport
//	48 8B E8              mov   rbp, rax
//	48 85 C0              test  rax, rax
//	0F 84 rel32           jz    return
//	48 8B 48 disp8        mov   rcx, [rax+viewport window]
//	B2 01                 mov   dl, 1

var UpdateMenuCursorPattern = pattern.MustParse(
	"40 53 55 48 83 EC ?? 48 8B D9 48 8B 0D ?? ?? ?? ?? E8 ?? ?? ?? ?? 48 8B E8 48 85 C0 0F 84 ?? ?? ?? ?? 48 8B 48 ?? B2 01")

const playerInputDispOffset = 50 // 48 8B 83 disp32

// In the viewport's mouse event filter: loads the player input the filter passes events on to.
//
//	48 8B 1D rel32        mov   rbx, [game manager]
//	4C 89 A4 24 disp32    mov   [rsp+saved], r12
//	4C 89 AC 24 disp32    mov   [rsp+saved], r13
//	4C 89 B4 24 disp32    mov   [rsp+saved], r14
//	48 8B 8B disp32       mov   rcx, [rbx+systems]
//	48 8B 0C C1           mov   rcx, [rcx+rax*8]
//	E8 rel32              call
//	48 8B 83 disp32       mov   rax, [rbx+player input]
//	48 89 44 24 disp8     mov   [rsp+player input], rax

var PlayerInputPattern = pattern.MustParse(
	"48 8B 1D ?? ?? ?? ?? 4C 89 A4 24 ?? ?? ?? ?? 4C 89 AC 24 ?? ?? ?? ?? 4C 89 B4 24 ?? ?? ?? ?? " +
		"48 8B 8B ?? ?? ?? ?? 48 8B 0C C1 E8 ?? ?? ?? ?? 48 8B 83 ?? ?? ?? ?? 48 89 44 24")

const (
	mouseCapturedDispOffset  = 2  // 80 7F disp8
	eventTypeDispOffset      = 8  // 8B 46 disp8
	mouseMovementXDispOffset = 20 // C5 FA 2C 46 disp8
	mouseMovementYDispOffset = 25 // C5 FA 10 46 disp8
)

// In the same filter: sums up raw mouse movement while gameplay has captured the mouse. Menus release it.
//
//	80 7F disp8 00        cmp   [rdi+mouse captured], 0
//	74 rel8               jz    return
//	8B 46 disp8           mov   eax, [rsi+event type]
//	3D 9D EA 00 00        cmp   eax, raw mouse movement
//	75 rel8               jnz   next type
//	C5 FA 2C 46 disp8     vcvttss2si eax, [rsi+movement x]
//	C5 FA 10 46 disp8     vmovss xmm0, [rsi+movement y]
//	01 47 disp8           add   [rdi+sum x], eax

var MouseMovementPattern = pattern.MustParse(
	"80 7F ?? 00 74 ?? 8B 46 ?? 3D 9D EA 00 00 75 ?? C5 FA 2C 46 ?? C5 FA 10 46 ?? 01 47")

// void setActionValue(playerInput, uint32 control, float value, bool wheel, uint32 time)
// Sets every action bound to the control. The gamepad's sticks arrive here on change, one call per half axis.
//
//	44 88 4C 24 20        mov   [rsp+20h], r9b
//	55                    push  rbp
//	53                    push  rbx
//	41 55                 push  r13
//	48 8D 6C 24 disp8     lea   rbp, [rsp-frame]
//	48 81 EC imm32        sub   rsp, frame size
//	80 3D rel32 00        cmp   [keyboard enabled], 0
//	8B DA                 mov   ebx, edx

var SetActionValuePattern = pattern.MustParse(
	"44 88 4C 24 20 55 53 41 55 48 8D 6C 24 ?? 48 81 EC ?? ?? ?? ?? 80 3D ?? ?? ?? ?? 00 8B DA")
