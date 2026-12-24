package glyphs

import (
	"errors"
	"fmt"
	"syscall"

	"github.com/Alia5/SWOutlawsMixedInput/config"
	"github.com/Alia5/SWOutlawsMixedInput/game"
	"github.com/Alia5/SWOutlawsMixedInput/hook"
	"github.com/Alia5/SWOutlawsMixedInput/log"
)

const name = "glyphs"

var ErrUnknownGlyphType = errors.New("unknown glyph type")

var gamepadTypes = map[config.GlyphType]game.GamepadType{
	config.GlyphTypeXbox:   game.GamepadTypeXONE,
	config.GlyphTypePS4:    game.GamepadTypePS4,
	config.GlyphTypePS5:    game.GamepadTypePS5,
	config.GlyphTypeSwitch: game.GamepadTypeSwitch,
	config.GlyphTypeStadia: game.GamepadTypeStadia,
}

// Glyphs shows the button icons of the configured gamepad type.
type Glyphs struct {
	log        *log.TraceLogger
	installErr error

	glyphType   config.GlyphType
	gamepadType game.GamepadType

	getGamepadTypeDetour hook.Detour
}

func New(glyphType config.GlyphType) *Glyphs {
	return &Glyphs{
		log:       log.TraceLoggerWith("mod", name),
		glyphType: glyphType,
	}
}

func (*Glyphs) Name() string {
	return name
}

func (g *Glyphs) Install() error {
	g.installErr = g.install()

	return g.installErr
}

func (g *Glyphs) Installed() (bool, error) {
	return g.getGamepadTypeDetour.Installed(), g.installErr
}

func (g *Glyphs) Remove() error {
	return g.getGamepadTypeDetour.Restore()
}

func (g *Glyphs) install() error {
	gamepadType, known := gamepadTypes[g.glyphType]
	if !known {
		return fmt.Errorf("%w: %q", ErrUnknownGlyphType, g.glyphType)
	}

	g.gamepadType = gamepadType

	module, image, err := game.Module()
	if err != nil {
		return err
	}

	getGamepadType, err := hook.FindUniquePattern(module, image, GetGamepadTypePattern)
	if err != nil {
		return fmt.Errorf("getGamepadType: %w", err)
	}

	err = g.getGamepadTypeDetour.Apply(getGamepadType, syscall.NewCallback(g.getGamepadType))
	if err != nil {
		return fmt.Errorf("getGamepadType: %w", err)
	}

	g.log.Debug("hooked gamepad type",
		"getGamepadType", fmt.Sprintf("%#x", getGamepadType),
		"glyphs", g.glyphType)

	return nil
}
