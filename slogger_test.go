package slogger_test

import (
	"testing"

	slogger "github.com/Taguchi-ivi/analysis_pra"
	"github.com/gostaticanalysis/testutil"
	"golang.org/x/tools/go/analysis/analysistest"
)

// TestAnalyzer is a test for Analyzer.
func TestAnalyzer(t *testing.T) {
	testdata := testutil.WithModules(t, analysistest.TestData(), nil)
	// analysistest.Run(t, testdata, slogger.Analyzer, "a") // testdata/src/a
	analysistest.Run(t, testdata, slogger.Analyzer, "missing_both") // testdata/src/missing_both
}
