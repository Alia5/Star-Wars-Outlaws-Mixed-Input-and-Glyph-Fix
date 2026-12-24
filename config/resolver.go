package config

import (
	"io"
	"strings"

	"github.com/alecthomas/kong"
	"github.com/pelletier/go-toml"
)

type mapResolver struct {
	values map[string]any
}

func (r *mapResolver) Validate(_ *kong.Application) error {
	return nil
}

func (r *mapResolver) Resolve(_ *kong.Context, _ *kong.Path, flag *kong.Flag) (any, error) {
	key := strings.ReplaceAll(flag.Name, "-", "_")

	value, found := lookup(r.values, strings.Split(key, "."))
	if found {
		return value, nil
	}

	value, found = r.values[key]
	if found {
		return value, nil
	}

	return nil, nil
}

func lookup(values map[string]any, parts []string) (any, bool) {
	var current any = values

	for _, part := range parts {
		branch, isMap := current.(map[string]any)
		if !isMap {
			return nil, false
		}

		next, found := branch[part]
		if !found {
			return nil, false
		}

		current = next
	}

	return current, true
}

func TOMLLoader(r io.Reader) (kong.Resolver, error) {
	tree, err := toml.LoadReader(r)
	if err != nil {
		return nil, err
	}

	return &mapResolver{values: tree.ToMap()}, nil
}
