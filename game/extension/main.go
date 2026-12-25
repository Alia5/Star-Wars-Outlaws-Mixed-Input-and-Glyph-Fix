package main

import "C"

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/Alia5/SWOutlawsMixedInput/config"
	"github.com/Alia5/SWOutlawsMixedInput/console"
	"github.com/Alia5/SWOutlawsMixedInput/hook"
	"github.com/Alia5/SWOutlawsMixedInput/log"
	"github.com/Alia5/SWOutlawsMixedInput/meta"
	"github.com/Alia5/SWOutlawsMixedInput/mod"
)

const (
	logFileName = "SWOutlawsMixedInput.log"

	logLevelEnv   = "SWOMI_LOG_LEVEL"
	logConsoleEnv = "SWOMI_LOG_CONSOLE"
)

func main() {}

func init() {
	go func() {
		hook.RecoverPanic(serve)
	}()
}

func serve() {
	library, libraryErr := modulePath()

	moduleDir := ""
	logFile := ""
	if libraryErr == nil {
		moduleDir = filepath.Dir(library)
		logFile = filepath.Join(moduleDir, logFileName)
	}

	cfg, cfgErr := config.Load(moduleDir)

	var consoleErr error
	if os.Getenv(logConsoleEnv) != "" {
		consoleErr = console.Open()
	}

	logLevel := os.Getenv(logLevelEnv)

	_, _, err := log.SetupLogger(logLevel, logFile, log.ExtensionConsolePrefix)
	if err != nil {
		_, _, _ = log.SetupLogger(logLevel, "", log.ExtensionConsolePrefix)

		slog.Error("log file unavailable, logging to the console only", "file", logFile, "err", err)
	}

	if libraryErr != nil {
		slog.Error("own module path lookup failed", "err", libraryErr)
	}

	if consoleErr != nil {
		slog.Error("console unavailable", "err", consoleErr)
	}

	if cfgErr != nil {
		slog.Error("config load failed, using defaults", "err", cfgErr)
	}

	slog.Info("SWOutlawsMixedInput loaded",
		"pid", os.Getpid(),
		"version", meta.Version,
		"commit", meta.Commit,
		"date", meta.Date,
		"library", library,
		"mixedInput", cfg.MixedInput,
		"glyphs", cfg.Glyphs)

	installMods(&cfg)
}

func installMods(cfg *config.Global) {
	for _, m := range mod.All(cfg) {
		logger := slog.With("mod", m.Name())

		err := m.Install()
		if err != nil {
			logger.Error("mod install failed", "err", err)

			continue
		}

		logger.Info("mod installed")
	}
}
