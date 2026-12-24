package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Alia5/SWOutlawsMixedInput/config"
)

func TestLoad(t *testing.T) {
	cases := []struct {
		name     string
		toml     string
		expected config.GlyphType
		err      bool
	}{
		{
			name:     "SUCCESS_Unset",
			toml:     "# glyphs = \"ps5\"\n",
			expected: "",
		},
		{
			name:     "SUCCESS_Xbox",
			toml:     "glyphs = \"xbox\"\n",
			expected: config.GlyphTypeXbox,
		},
		{
			name:     "SUCCESS_PS5",
			toml:     "glyphs = \"ps5\"\n",
			expected: config.GlyphTypePS5,
		},
		{
			name:     "FAIL_UnknownGlyphs",
			toml:     "glyphs = \"ps6\"\n",
			expected: "",
			err:      true,
		},
		{
			name:     "FAIL_InvalidTOML",
			toml:     "glyphs = \n",
			expected: "",
			err:      true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()

			err := os.WriteFile(filepath.Join(dir, config.ConfigBaseNames[0]+".toml"), []byte(c.toml), 0o600)
			if err != nil {
				t.Fatal(err)
			}

			cfg, err := config.Load(dir)
			if (err != nil) != c.err {
				t.Fatalf("got error %v, expected error: %t", err, c.err)
			}

			if cfg.Glyphs != c.expected {
				t.Fatalf("got %q, expected %q", cfg.Glyphs, c.expected)
			}
		})
	}
}
