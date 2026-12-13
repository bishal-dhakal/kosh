package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

const chunkSize = 8

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <file path>")
		os.Exit(1)
	}

	filePath := os.Args[1]
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	data := make([]byte, chunkSize)

	for {
		length, err := io.ReadFull(file, data)

		if err == io.EOF {
			return
		}

		if err != nil && err != io.ErrUnexpectedEOF {
			newErr := fmt.Errorf("failed while reading a chunk: %w", err)
			fmt.Println(newErr)
			os.Exit(1)
		}

		fmt.Printf(" %q --- %d \n", data[:length], length)

		if err != nil {
			return
		}
	}
}
