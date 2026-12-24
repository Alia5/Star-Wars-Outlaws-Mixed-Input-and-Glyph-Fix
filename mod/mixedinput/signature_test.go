package mixedinput_test

import (
	"testing"

	"github.com/Alia5/SWOutlawsMixedInput/hook"
	"github.com/Alia5/SWOutlawsMixedInput/mod/mixedinput"
	"github.com/Alia5/SWOutlawsMixedInput/pattern"
	"github.com/Alia5/SWOutlawsMixedInput/testing/sigtest"
)

func TestSignatures(t *testing.T) {
	sigtest.RunCases(t, []sigtest.Case{
		{
			Name:    "SUCCESS_SetActiveDevice",
			Pattern: mixedinput.SetActiveDevicePattern,
			Err:     nil,
		},
		{
			Name:    "FAIL_AmbiguousPattern",
			Pattern: pattern.MustParse("48 8B 07"),
			Err:     hook.ErrAmbiguousMatch,
		},
		{
			Name:    "FAIL_UnknownFunctionPattern",
			Pattern: pattern.MustParse("de ad be ef de ad be ef de ad be ef de ad be ef"),
			Err:     hook.ErrPatternNotFound,
		},
	})
}
