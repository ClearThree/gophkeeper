// Package utils contains common useful functions
package utils

import "github.com/fatih/color"

// ColorMessage print message with args in provided color
func ColorMessage(message string, intColor color.Attribute, args ...interface{}) {
	msg := color.New(intColor).PrintfFunc()
	msg(message+"\n", args...)
}
