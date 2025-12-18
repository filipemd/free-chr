package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	TileSize      = 16
	TilesPerRow   = 16
	PixelsPerTile = 8
)

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Usage:\n %s [input_file] [output_file]\n", os.Args[0])
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	inputExt := strings.ToLower(filepath.Ext(inputFile))
	outputExt := strings.ToLower(filepath.Ext(outputFile))

	var err error

	if inputExt == ".chr" && outputExt == ".png" {
		err = DecodeCHR(inputFile, outputFile)
	} else if inputExt == ".png" && outputExt == ".chr" {
		err = EncodeCHR(inputFile, outputFile)
	} else {
		fmt.Printf("Error: Invalid extension combination: %s -> %s\n", inputExt, outputExt)
		fmt.Println("Expected .chr -> .png OR .png -> .chr")
		os.Exit(1)
	}

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Success! Processed %s -> %s\n", inputFile, outputFile)
}
