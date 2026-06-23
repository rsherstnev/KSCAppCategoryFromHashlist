package main

import (
	"fmt"
	"os"

	"github.com/fatih/color"
)

func reportSuccess(message string) {
	color.New(color.FgGreen, color.Bold).Printf("[SUCCESS] ")
	fmt.Println(message)
}

func reportFail(message string) {
	color.New(color.FgRed, color.Bold).Printf("[FAIL] ")
	fmt.Println(message)
}

func reportError(message string) {
	color.New(color.FgRed, color.Bold).Printf("[ERROR] ")
	fmt.Println(message)
}

func reportErrorf(format string, args ...any) {
	color.New(color.FgRed, color.Bold).Printf("[ERROR] ")
	fmt.Printf(format+"\n", args...)
}

func reportWarning(format string, args ...any) {
	color.New(color.FgYellow, color.Bold).Printf("[WARNING] ")
	fmt.Printf(format+"\n", args...)
}

func reportInfo(format string, args ...any) {
	fmt.Printf(format+"\n", args...)
}

func fatal(message string) {
	reportError(message)
	os.Exit(1)
}

func fatalf(format string, args ...any) {
	reportErrorf(format, args...)
	os.Exit(1)
}
