package config

import (
	"errors"
	"io"

	"github.com/alecthomas/kong"
)

func KongOptions(moduleDir string) []kong.Option {
	return []kong.Option{
		kong.Configuration(TOMLLoader, CandidatePaths(moduleDir)...),
	}
}

func Load(moduleDir string) (Global, error) {
	cfg, err := parse(KongOptions(moduleDir))
	if err != nil {
		var defaultsErr error

		cfg, defaultsErr = parse(nil)
		err = errors.Join(err, defaultsErr)
	}

	return cfg, err
}

func parse(configOptions []kong.Option) (Global, error) {
	var cfg Global

	options := append(
		configOptions,
		kong.Name(AppDirName),
		kong.Writers(io.Discard, io.Discard),
		kong.Exit(func(int) {}),
	)

	parser, err := kong.New(&cfg, options...)
	if err != nil {
		return cfg, err
	}

	_, err = parser.Parse(nil)
	if err != nil {
		return cfg, err
	}

	return cfg, nil
}
