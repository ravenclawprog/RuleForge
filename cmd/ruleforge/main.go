package main

import (
	"flag"
	"log"
	"ruleforge/internal/logger"
	"ruleforge/internal/scanner"
)

func main() {
	sourcePath := flag.String("source", "./", "source where to find model")

	if err := logger.Init(true, "debug"); err != nil {
		log.Fatalf("Logger initialization error: %v", err)
	}
	defer logger.Sync()

	logger.Info("Start RuleForge")

	files, err := scanner.FindCppFiles(*sourcePath)

	if err != nil {
		logger.Errorf("Scan error: %v", err)
		return
	}

	logger.Infof("Finded files: %d", len(files))
	for index, value := range files {
		logger.Infof("%d. \"%s\"", index, value)
	}
}
