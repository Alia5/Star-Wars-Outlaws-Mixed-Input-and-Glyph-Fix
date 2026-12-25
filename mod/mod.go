package mod

import (
	"github.com/Alia5/SWOutlawsMixedInput/config"
	"github.com/Alia5/SWOutlawsMixedInput/mod/glyphs"
	"github.com/Alia5/SWOutlawsMixedInput/mod/mixedinput"
)

type Mod interface {
	Name() string
	Install() error
	Installed() (bool, error)
	Remove() error
}

var mods = []Mod{}

func All(cfg *config.Global) []Mod {
	if len(mods) == 0 {
		if cfg.MixedInput {
			mods = append(mods, mixedinput.New(cfg.MouseStickSensitivity))
		}

		if cfg.Glyphs != "" {
			mods = append(mods, glyphs.New(cfg.Glyphs))
		}
	}

	return mods
}

func ModByType[T any]() T {
	for _, mod := range mods {
		if m, ok := mod.(T); ok {
			return m
		}
	}

	var zero T

	return zero
}
