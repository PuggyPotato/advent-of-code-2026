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


	scanner := bufio.NewScanner(file)
	freqMap := make([]int, 1000)

	for scanner.Scan() {
		num, err := strconv.Atoi(string(scanner.Bytes()))
		if err != nil {
			fmt.Println("invalid num", err)
			continue
		}
		freqMap[num] += 1
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	mostFrequent1 := -1
	key1 := 0

	mostFrequent2 := -1
	key2 := 0

	mostFrequent3 := 1000
	key3 := 0

	leastFrequent1 := 1000
	least1 := 1

	leastFrequent2 := 1000
	least2 := 1

	leastFrequent3 := 1000
	least3 := 1

	for key, value := range freqMap {
		if value == 0 {
			continue
		}
		if value > mostFrequent1 {
			mostFrequent1, mostFrequent2, mostFrequent3 = value, mostFrequent1, mostFrequent2
			key1, key2, key3 = key, key1, key2

		} else if value > mostFrequent2 {
			mostFrequent2, mostFrequent3 = value, mostFrequent2
			key2, key3 = key, key2

		} else if value > mostFrequent3{
			mostFrequent3 = value
			key3 = key
		}

		if value < leastFrequent1 {
			leastFrequent1, leastFrequent2, leastFrequent3 = value, leastFrequent1, leastFrequent2
			least1, least2, least3 = key, least1, least2

		} else if value < leastFrequent2 {
			leastFrequent2, leastFrequent3 = value, leastFrequent2
			least2, least3 = key, least2

		} else if value < leastFrequent3{
			least3 = value
			least3 = key
		}
	}

	fmt.Printf("most frequent 3 key multiplied: %d\n", key1 * key2 * key3)
	fmt.Printf("least frequent 3 key multiplied: %d\n", least1 * least2 * least3)
}