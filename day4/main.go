package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func countColors(code string) int {
	n := len(code)

	for length := 1; length <= n; length++ {
		if isValidPattern(code, length) {
			return length
		}
	}

	return n
}

func isValidPattern(code string, length int) bool {
	pattern := make([]byte, length)

	for i, char := range code {
		if char == '?' {
			continue
		}

		mod := i % length
		if pattern[mod] == 0 {
			pattern[mod] = byte(char)
		} else if pattern[mod] != byte(char) {
			return false
		}
	}

	return true
}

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
				break // Done reading file
			}

			data = data[:n]
			for index := bytes.IndexByte(data, '\n'); index != -1; index = bytes.IndexByte(data, '\n') {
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

	var code strings.Builder
	for line := range readLinesChannel(file) {
		code.WriteString(line)
	}

	fmt.Printf("Code: %s\n", code.String())
	fmt.Printf("Sum for all codes: %d\n", countColors(code.String()))

	// Part 1
	// scanner := bufio.NewScanner(file)
	// for scanner.Scan() {
	// 	code := []byte(scanner.Text())
	//
	// 	fmt.Printf("Code: %s\n", string(code))
	//
	// 	count := countColors(code)
	// 	fmt.Printf("Count: %d\n", count)
	// 	sum += count
	// }

	// fmt.Printf("Sum for all codes: %d\n", sum)
}
