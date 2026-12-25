package mixedinput

import (
	"unsafe"

	"github.com/Alia5/SWOutlawsMixedInput/game"
)

// bool setActiveDevice(inputDevices, DeviceType device).
func (m *MixedInput) setActiveDevice(inputDevices, device uintptr) uintptr {
	activeDevice := *(*game.DeviceType)(unsafe.Pointer(inputDevices + m.activeDeviceOffset))
	if game.DeviceType(device) == game.DeviceTypeMouse && activeDevice == game.DeviceTypeGamepad {
		return 0
	}

	return m.setActiveDeviceDetour.CallOriginal(inputDevices, device)
}

func (m *MixedInput) gamepadActive() bool {
	inputDevices := *(*uintptr)(unsafe.Pointer(m.inputDevicesAddress))
	if inputDevices == 0 {
		return false
	}

	return *(*game.DeviceType)(unsafe.Pointer(inputDevices + m.activeDeviceOffset)) == game.DeviceTypeGamepad
}
