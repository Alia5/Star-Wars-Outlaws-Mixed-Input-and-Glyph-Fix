package mixedinput

import "unsafe"

// updateShipMouseSteering(input, tuning, vec2 *cursor, vec2 *steering, bool).
func (m *MixedInput) updateShipMouseSteering(input, tuning, cursor, steering, unknown uintptr) uintptr {
	movement := *(*[2]float32)(unsafe.Pointer(input + m.shipMouseMovementOffset))

	if m.gamepadActive() && movement == [2]float32{} {
		*(*[2]float32)(unsafe.Pointer(cursor)) = [2]float32{}
	}

	return m.updateShipMouseSteeringDetour.CallOriginal(input, tuning, cursor, steering, unknown)
}
