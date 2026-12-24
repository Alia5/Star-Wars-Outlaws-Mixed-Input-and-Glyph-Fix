package glyphs

import (
	"unsafe"

	"github.com/Alia5/SWOutlawsMixedInput/game"
)

// GamepadType *getGamepadType(inputDevices, GamepadType *type, int gamepad, bool ignoreOverride).
func (g *Glyphs) getGamepadType(inputDevices, gamepadType, gamepad, ignoreOverride uintptr) uintptr {
	if byte(ignoreOverride) != 0 {
		return g.getGamepadTypeDetour.CallOriginal(inputDevices, gamepadType, gamepad, ignoreOverride)
	}

	*(*game.GamepadType)(unsafe.Pointer(gamepadType)) = g.gamepadType

	return gamepadType
}
