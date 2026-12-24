package glyphs_test

import (
	"testing"

	"github.com/Alia5/SWOutlawsMixedInput/mod/glyphs"
	"github.com/Alia5/SWOutlawsMixedInput/testing/sigtest"
)

func TestSignatures(t *testing.T) {
	sigtest.RunCases(t, []sigtest.Case{
		{
			Name:    "SUCCESS_GetGamepadType",
			Pattern: glyphs.GetGamepadTypePattern,
			Err:     nil,
		},
	})
}
