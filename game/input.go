package game

type DeviceType uint32

const (
	DeviceTypeKeyboard DeviceType = 0
	DeviceTypeMouse    DeviceType = 1
	DeviceTypeGamepad  DeviceType = 2
)

// GamepadType picks the button icons.
type GamepadType uint32

const (
	GamepadTypeXONE   GamepadType = 0
	GamepadTypePS4    GamepadType = 1
	GamepadTypePS5    GamepadType = 2
	GamepadTypeSwitch GamepadType = 3
	GamepadTypeStadia GamepadType = 4
)
