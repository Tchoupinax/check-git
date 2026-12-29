package main

import (
	"fmt"
	"os"

	"github.com/fatih/color"
)

type commandMode uint8

const (
	modeScan commandMode = iota
	modeDetails
	modePull
)

// parseMode takes the arguments after the folder name.
func parseMode(args []string) (commandMode, error) {
	if len(args) == 0 {
		return modeScan, nil
	}
	if len(args) > 1 {
		return modeScan, fmt.Errorf("expected at most one mode after the folder name")
	}

	switch args[0] {
	case "d", "detail", "details":
		return modeDetails, nil
	case "p", "pull":
		return modePull, nil
	default:
		return modeScan, fmt.Errorf("unknown mode %q (expected d, detail, details, p or pull)", args[0])
	}
}

func Usage(args []string) {
	if len(args) == 0 {
		bold := color.New(color.Bold).SprintFunc()
		italic := color.New(color.Italic).SprintFunc()

		fmt.Println()
		fmt.Println(bold("Usage:"))
		fmt.Println()
		fmt.Println(bold("ckg"), italic("foldername [d|detail|details|p|pull]"))
		os.Exit(0)
	}
}
