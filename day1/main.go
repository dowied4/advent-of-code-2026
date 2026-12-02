package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	products := make(map[int]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}

		if val, exists := products[id]; exists {
			products[id] = val + 1
		} else {
			products[id] = 1
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	var topThree [3]int
	var bottomThree [3]int

	for i := 0; i < 3; i++ {
		var max = 0
		var maxKey = 0
		var first = true
		var min = 0
		var minKey = 0

		for key, val := range products {
			if val > max {
				max = val
				maxKey = key
			}

			if first || val < min {
				min = val
				minKey = key
				first = false
			}
		}

		fmt.Printf("Max Key %d: %d\n", maxKey, products[maxKey])
		fmt.Printf("Min Key %d: %d\n", minKey, products[minKey])
		topThree[i] = maxKey
		bottomThree[i] = minKey
		delete(products, maxKey)
		delete(products, minKey)
	}

	maxProduct := 1
	for _, num := range topThree {
		maxProduct *= num
	}

	minProduct := 1
	for _, num := range bottomThree {
		minProduct *= num
	}

	fmt.Printf("Max Product: %d\n", maxProduct)
	fmt.Printf("Min Product: %d\n", minProduct)
}
