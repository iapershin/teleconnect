package log

import (
	"github.com/fatih/color"
)

func Success(message string) {
	color.New(color.FgGreen, color.Bold).Println(message)
}

func Error(message string) {
	color.New(color.FgHiRed, color.Bold).Println(message)
}

func Info(message string) {
	color.New(color.FgHiWhite).Println(message)
}
