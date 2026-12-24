package mod

type Mod interface {
	Name() string
	Install() error
	Installed() (bool, error)
	Remove() error
}

var mods = []Mod{}

func All() []Mod {
	if len(mods) == 0 {
		mods = []Mod{}
	}

	return mods
}

func ModByType[T any]() T {
	for _, mod := range All() {
		if m, ok := mod.(T); ok {
			return m
		}
	}

	var zero T

	return zero
}
