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

	current_num := 50
	total := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		println(line)
		multiplier := 1
		if line[0] == 'L' {
			multiplier = -1
		}
		num := u.AtoiRemoveNonDigit(line)
		current_num += multiplier * num
		println(current_num)
		for current_num < 0 {

			current_num += 100
			total++

		}
		for current_num >= 100 {
			current_num -= 100
			total++
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return total
}
