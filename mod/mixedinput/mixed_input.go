package mixedinput

import (
	"encoding/binary"
	"errors"
	"fmt"
	"sync/atomic"
	"syscall"

	"github.com/Alia5/SWOutlawsMixedInput/game"
	"github.com/Alia5/SWOutlawsMixedInput/hook"
	"github.com/Alia5/SWOutlawsMixedInput/log"
	"github.com/Alia5/SWOutlawsMixedInput/pattern"
)

const name = "mixed_input"

// MixedInput keeps the gamepad the active device on mouse input. Keyboard input still switches.
// While the gamepad is active, the mouse also steers the ship and moves the right stick in menus and photo mode.
type MixedInput struct {
	log        *log.TraceLogger
	installErr error

	setActiveDeviceDetour hook.Detour
	inputDevicesAddress   uintptr
	activeDeviceOffset    uintptr

	updateShipMouseSteeringDetour hook.Detour
	shipMouseSteeringPatch        hook.CodePatch
	shipMouseMovementOffset       uintptr

	dispatchEventDetour  hook.Detour
	eventTypeOffset      uintptr
	mouseMovementXOffset uintptr
	mouseMovementYOffset uintptr
	mouseMovementX       atomic.Int32
	mouseMovementY       atomic.Int32

	updateMenuCursorDetour hook.Detour
	mouseCapturedOffset    uintptr

	setActionValueAddress uintptr
	gameManagerAddress    uintptr
	playerInputOffset     uintptr
	rightStickMoved       bool

	mouseStickSensitivity float32
	previousMovementX     float32
	previousMovementY     float32
}

func New(mouseStickSensitivity float32) *MixedInput {
	return &MixedInput{
		log:                   log.TraceLoggerWith("mod", name),
		mouseStickSensitivity: mouseStickSensitivity,
	}
}

func (*MixedInput) Name() string {
	return name
}

func (m *MixedInput) Install() error {
	m.installErr = m.install()
	if m.installErr != nil {
		m.installErr = errors.Join(m.installErr, m.Remove())
	}

	return m.installErr
}

func (m *MixedInput) Installed() (bool, error) {
	return m.setActiveDeviceDetour.Installed() &&
		m.shipMouseSteeringPatch.Installed() &&
		m.updateShipMouseSteeringDetour.Installed() &&
		m.dispatchEventDetour.Installed() &&
		m.updateMenuCursorDetour.Installed(), m.installErr
}

func (m *MixedInput) Remove() error {
	return errors.Join(
		m.updateMenuCursorDetour.Restore(),
		m.dispatchEventDetour.Restore(),
		m.updateShipMouseSteeringDetour.Restore(),
		m.shipMouseSteeringPatch.Restore(),
		m.setActiveDeviceDetour.Restore(),
	)
}

func (m *MixedInput) install() error {
	module, image, err := game.Module()
	if err != nil {
		return err
	}

	var setActiveDevice, updateShipMouseSteering, shipMouseMovement, dispatchEvent, updateMenuCursor, playerInput, mouseMovement uintptr

	for _, target := range []struct {
		name    string
		pattern pattern.Pattern
		address *uintptr
	}{
		{
			name:    "setActiveDevice",
			pattern: SetActiveDevicePattern,
			address: &setActiveDevice,
		},
		{
			name:    "updateShipMouseSteering",
			pattern: UpdateShipMouseSteeringPattern,
			address: &updateShipMouseSteering,
		},
		{
			name:    "shipMouseMovement",
			pattern: ShipMouseMovementPattern,
			address: &shipMouseMovement,
		},
		{
			name:    "dispatchEvent",
			pattern: DispatchEventPattern,
			address: &dispatchEvent,
		},
		{
			name:    "updateMenuCursor",
			pattern: UpdateMenuCursorPattern,
			address: &updateMenuCursor,
		},
		{
			name:    "playerInput",
			pattern: PlayerInputPattern,
			address: &playerInput,
		},
		{
			name:    "mouseMovement",
			pattern: MouseMovementPattern,
			address: &mouseMovement,
		},
		{
			name:    "setActionValue",
			pattern: SetActionValuePattern,
			address: &m.setActionValueAddress,
		},
	} {
		*target.address, err = hook.FindUniquePattern(module, image, target.pattern)
		if err != nil {
			return fmt.Errorf("%s: %w", target.name, err)
		}
	}

	var ok bool

	m.inputDevicesAddress, _, ok = hook.ReferencedAddressAt(module, image, updateShipMouseSteering-module+shipInputDevicesOffset)
	if !ok {
		return fmt.Errorf("input devices: %w", hook.ErrReferenceNotFound)
	}

	m.gameManagerAddress, _, ok = hook.ReferencedAddressAt(module, image, playerInput-module)
	if !ok {
		return fmt.Errorf("game manager: %w", hook.ErrReferenceNotFound)
	}

	m.activeDeviceOffset = uintptr(binary.LittleEndian.Uint32(image[setActiveDevice-module+activeDeviceDispOffset:]))
	m.shipMouseMovementOffset = uintptr(binary.LittleEndian.Uint32(image[shipMouseMovement-module+shipMouseMovementDispOffset:]))
	m.playerInputOffset = uintptr(binary.LittleEndian.Uint32(image[playerInput-module+playerInputDispOffset:]))
	m.mouseCapturedOffset = uintptr(image[mouseMovement-module+mouseCapturedDispOffset])
	m.eventTypeOffset = uintptr(image[mouseMovement-module+eventTypeDispOffset])
	m.mouseMovementXOffset = uintptr(image[mouseMovement-module+mouseMovementXDispOffset])
	m.mouseMovementYOffset = uintptr(image[mouseMovement-module+mouseMovementYDispOffset])

	for _, detour := range []struct {
		name     string
		detour   *hook.Detour
		target   uintptr
		callback uintptr
	}{
		{
			name:     "setActiveDevice",
			detour:   &m.setActiveDeviceDetour,
			target:   setActiveDevice,
			callback: syscall.NewCallback(m.setActiveDevice),
		},
		{
			name:     "updateShipMouseSteering",
			detour:   &m.updateShipMouseSteeringDetour,
			target:   updateShipMouseSteering,
			callback: syscall.NewCallback(m.updateShipMouseSteering),
		},
		{
			name:     "dispatchEvent",
			detour:   &m.dispatchEventDetour,
			target:   dispatchEvent,
			callback: syscall.NewCallback(m.dispatchEvent),
		},
		{
			name:     "updateMenuCursor",
			detour:   &m.updateMenuCursorDetour,
			target:   updateMenuCursor,
			callback: syscall.NewCallback(m.updateMenuCursor),
		},
	} {
		err = detour.detour.Apply(detour.target, detour.callback)
		if err != nil {
			return fmt.Errorf("%s: %w", detour.name, err)
		}

		m.log.Debug("hooked", "function", detour.name, "address", fmt.Sprintf("%#x", detour.target))
	}

	err = m.shipMouseSteeringPatch.Apply(updateShipMouseSteering+shipMouseSteeringJumpOffset, []byte{
		hook.JmpRel8,
	})
	if err != nil {
		return fmt.Errorf("ship mouse steering jump: %w", err)
	}

	m.log.Debug("resolved",
		"inputDevices", fmt.Sprintf("%#x", m.inputDevicesAddress),
		"activeDeviceOffset", fmt.Sprintf("%#x", m.activeDeviceOffset),
		"shipMouseMovementOffset", fmt.Sprintf("%#x", m.shipMouseMovementOffset),
		"gameManager", fmt.Sprintf("%#x", m.gameManagerAddress),
		"playerInputOffset", fmt.Sprintf("%#x", m.playerInputOffset),
		"setActionValue", fmt.Sprintf("%#x", m.setActionValueAddress),
		"mouseCapturedOffset", fmt.Sprintf("%#x", m.mouseCapturedOffset),
		"eventTypeOffset", fmt.Sprintf("%#x", m.eventTypeOffset),
		"mouseMovementXOffset", fmt.Sprintf("%#x", m.mouseMovementXOffset),
		"mouseMovementYOffset", fmt.Sprintf("%#x", m.mouseMovementYOffset))

	return nil
}
