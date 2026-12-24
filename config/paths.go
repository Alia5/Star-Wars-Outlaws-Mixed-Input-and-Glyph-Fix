package config

import (
	"os"
	"path/filepath"
)

const AppDirName = "SWOutlawsMixedInput"

var ConfigBaseNames = []string{"SWOutlawsMixedInput", "SWOMI"}

func CandidatePaths(moduleDir string) []string {
	var dirs []string

	userConfigDir, err := os.UserConfigDir()
	if err == nil {
		dirs = append(dirs, filepath.Join(userConfigDir, AppDirName))
	}

	if moduleDir != "" {
		dirs = append(dirs, moduleDir)
	}

	wd, err := os.Getwd()
	if err == nil {
		dirs = append(dirs, wd)
	}

	var tomlPaths []string

	for _, dir := range dirs {
		for _, base := range ConfigBaseNames {
			tomlPaths = append(tomlPaths, filepath.Join(dir, base+".toml"))
		}
	}

	return tomlPaths
}
