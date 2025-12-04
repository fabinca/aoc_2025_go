package main

import (
	"bufio"
	"fmt"
	"log"
	"os"

	u "github.com/fabinca/aoc_2025_go/aoc_utils"
)

func main() {
	result := solve("../input.txt")
	fmt.Println("result: ", result)
}

func solve(inputfile string) int {
	file, err := os.Open(inputfile)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	total := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		if current_num == 0 {
			total++
		}

	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return total
}
