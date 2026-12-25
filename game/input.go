package game

type DeviceType uint32

const (
	DeviceTypeKeyboard DeviceType = 0
	DeviceTypeMouse    DeviceType = 1
	DeviceTypeGamepad  DeviceType = 2
)

const EventTypeRawMouseMovement uint32 = 60061

// Controls as actions are bound to them: device in the upper half, control in the lower.
const (
	ControlRightStickRight uint32 = 0x200013
	ControlRightStickLeft  uint32 = 0x208013
	ControlRightStickUp    uint32 = 0x200014
	ControlRightStickDown  uint32 = 0x208014
)

const StickFullDeflection float32 = 1

// GamepadType picks the button icons.
type GamepadType uint32

const (
	GamepadTypeXONE   GamepadType = 0
	GamepadTypePS4    GamepadType = 1
	GamepadTypePS5    GamepadType = 2
	GamepadTypeSwitch GamepadType = 3
	GamepadTypeStadia GamepadType = 4
)
