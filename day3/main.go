package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
)

func realLinesThroughChannel(file io.ReadCloser) <-chan string {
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

func solveMapCount(fullMap [][]byte, initRow int, initCol int) int {
	cols := len(fullMap[0])
	count := 0
	row, col := initRow, initCol+1 // We already know this one is a hash

	for col < cols {
		squareSize := col - initCol

		if initRow+squareSize >= cols {
			return count
		}

		if fullMap[row][col] == '#' && fullMap[initRow+squareSize][initCol] == '#' && fullMap[initRow+squareSize][col] == '#' {
			count++
		}

		col++
	}

	return count
}

func main() {
	file, err := os.Open("inputFinal.txt")
	if err != nil {
		log.Fatal(err)
	}

	lines := realLinesThroughChannel(file)

	pattern := []string{}

	for line := range lines {
		pattern = append(pattern, line)
	}

	// convert to 2d array
	fullMap := make([][]byte, len(pattern))

	for i, s := range pattern {
		fullMap[i] = []byte(s)
		fmt.Println(s)
	}

	count := 0
	for x := range fullMap {
		if x >= len(fullMap)-1 {
			break
		}

		for y := range fullMap {
			if y >= len(fullMap[x])-1 {
				break
			}

			if fullMap[x][y] == '#' {
				count += solveMapCount(fullMap, x, y)
			}

		}

	}

	fmt.Printf("Count for input is: %d\n", count)
}
