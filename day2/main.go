package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func readLinesChannel(file io.ReadCloser) <-chan string {
	out := make(chan string, 1)

	go func() {
		defer file.Close()
		defer close(out)

		line := ""
		for {
			data := make([]byte, 8)

			n, err := file.Read(data)
			if err != nil {
				break
			}

			data = data[:n]

			if index := bytes.IndexByte(data, '\n'); index != -1 {
				line += string(data[:index])
				data = data[index+1:]

				out <- line
				line = ""
			}

			line += string(data)
		}

		if len(line) != 0 {
			out <- line
		}
	}()

	return out
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	lines := readLinesChannel(file)
	programDistance := 0
	pattern := [...]byte{'r', 'o', 'y', 'g', 'b', 'v'}
	pIndex := 0

	var program strings.Builder

	// This will constantly consume until the whole file has been read
	for line := range lines {
		program.WriteString(line)
	}

	for _, char := range program.String() {
		fmt.Printf("Checking %c from program to: %c\n", byte(char), pattern[pIndex%len(pattern)])
		programDistance++
		pIndex++

		for pattern[pIndex%len(pattern)] != byte(char) {
			programDistance++
			pIndex++
		}

		fmt.Printf("Total Distance: %d\n", programDistance)
	}

	fmt.Printf("Program Lines:\n %s\n", program.String())

	fmt.Printf("Total Distance: %d\n", programDistance)
}
