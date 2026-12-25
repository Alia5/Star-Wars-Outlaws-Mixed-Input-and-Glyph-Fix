package mixedinput

import (
	"math"
	"syscall"
	"unsafe"

	"github.com/Alia5/SWOutlawsMixedInput/game"
)

// void dispatchEvent(ui, event).
func (m *MixedInput) dispatchEvent(ui, event uintptr) uintptr {
	if *(*uint32)(unsafe.Pointer(event + m.eventTypeOffset)) == game.EventTypeRawMouseMovement {
		m.mouseMovementX.Add(int32(*(*float32)(unsafe.Pointer(event + m.mouseMovementXOffset))))
		m.mouseMovementY.Add(int32(*(*float32)(unsafe.Pointer(event + m.mouseMovementYOffset))))
	}

	return m.dispatchEventDetour.CallOriginal(ui, event)
}

// void updateMenuCursor(menuCursor).
func (m *MixedInput) updateMenuCursor(menuCursor uintptr) uintptr {
	m.moveRightStick(menuCursor)

	return m.updateMenuCursorDetour.CallOriginal(menuCursor)
}

func (m *MixedInput) moveRightStick(menuCursor uintptr) {
	movementX := float32(m.mouseMovementX.Swap(0))
	movementY := float32(m.mouseMovementY.Swap(0))
	mouseCaptured := *(*byte)(unsafe.Pointer(menuCursor + m.mouseCapturedOffset)) != 0

	if mouseCaptured || !m.gamepadActive() {
		movementX, movementY = 0, 0
		m.previousMovementX, m.previousMovementY = 0, 0
	}

	right := (movementX + m.previousMovementX) / 2 * m.mouseStickSensitivity
	down := (movementY + m.previousMovementY) / 2 * m.mouseStickSensitivity
	m.previousMovementX, m.previousMovementY = movementX, movementY

	deflection := float32(math.Hypot(float64(right), float64(down)))
	if deflection == 0 && !m.rightStickMoved {
		return
	}

	if deflection > game.StickFullDeflection {
		right *= game.StickFullDeflection / deflection
		down *= game.StickFullDeflection / deflection
	}

	gameManager := *(*uintptr)(unsafe.Pointer(m.gameManagerAddress))
	if gameManager == 0 {
		return
	}

	playerInput := *(*uintptr)(unsafe.Pointer(gameManager + m.playerInputOffset))
	if playerInput == 0 {
		return
	}

	m.setActionValue(playerInput, game.ControlRightStickLeft, max(-right, 0))
	m.setActionValue(playerInput, game.ControlRightStickRight, max(right, 0))
	m.setActionValue(playerInput, game.ControlRightStickDown, max(down, 0))
	m.setActionValue(playerInput, game.ControlRightStickUp, max(-down, 0))

	m.rightStickMoved = deflection != 0
}

// SyscallN loads the third argument into xmm2 as well.
func (m *MixedInput) setActionValue(playerInput uintptr, control uint32, value float32) {
	_, _, _ = syscall.SyscallN(m.setActionValueAddress, playerInput, uintptr(control), uintptr(math.Float32bits(value)), 0, 0)
}
