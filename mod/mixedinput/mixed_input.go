package mixedinput

import (
	"encoding/binary"
	"fmt"
	"syscall"

	"github.com/Alia5/SWOutlawsMixedInput/game"
	"github.com/Alia5/SWOutlawsMixedInput/hook"
	"github.com/Alia5/SWOutlawsMixedInput/log"
)

const name = "mixed_input"

// MixedInput keeps the gamepad the active device on mouse input. Keyboard input still switches.
type MixedInput struct {
	log        *log.TraceLogger
	installErr error

	setActiveDeviceDetour hook.Detour
	activeDeviceOffset    uintptr
}

func New() *MixedInput {
	return &MixedInput{
		log: log.TraceLoggerWith("mod", name),
	}
}

func (*MixedInput) Name() string {
	return name
}

func (m *MixedInput) Install() error {
	m.installErr = m.install()

	return m.installErr
}

func (m *MixedInput) Installed() (bool, error) {
	return m.setActiveDeviceDetour.Installed(), m.installErr
}

func (m *MixedInput) Remove() error {
	return m.setActiveDeviceDetour.Restore()
}

func (m *MixedInput) install() error {
	module, image, err := game.Module()
	if err != nil {
		return err
	}

	setActiveDevice, err := hook.FindUniquePattern(module, image, SetActiveDevicePattern)
	if err != nil {
		return fmt.Errorf("setActiveDevice: %w", err)
	}

	m.activeDeviceOffset = uintptr(binary.LittleEndian.Uint32(image[setActiveDevice-module+activeDeviceDispOffset:]))

	err = m.setActiveDeviceDetour.Apply(setActiveDevice, syscall.NewCallback(m.setActiveDevice))
	if err != nil {
		return fmt.Errorf("setActiveDevice: %w", err)
	}

	m.log.Debug("hooked active device",
		"setActiveDevice", fmt.Sprintf("%#x", setActiveDevice),
		"activeDeviceOffset", fmt.Sprintf("%#x", m.activeDeviceOffset))

	return nil
}
