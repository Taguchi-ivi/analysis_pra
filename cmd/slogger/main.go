package main

import (
	slogger "github.com/Taguchi-ivi/analysis_pra"
	"golang.org/x/tools/go/analysis/unitchecker"
)

func main() { unitchecker.Main(slogger.Analyzer) }
