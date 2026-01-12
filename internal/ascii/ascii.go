package internal

import (
	"fmt"
	"os"

	internal "ascii-art-web/internal/transform"
)

func ToASCII(text string, flagType string) string {
	asciiMap, err := internal.FileRead(flagType)
	if err != nil {
		fmt.Printf("Error during dictionary creation: %v\n", err)
		os.Exit(1)
	}

	output := internal.TransformChar(text, asciiMap)

	return output
}
