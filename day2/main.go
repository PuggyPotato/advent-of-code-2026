package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	input := strings.TrimSpace(string((file)))
	count := 0

	mapping := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	last := 0

	for _, char := range input {
		value := mapping[char]
		temp := value - last
		if temp <= 0 {
			temp += 6
		}
		count += temp
		last = value
	}

	fmt.Printf("total: %d\n", count)
}

// to go from red -> red it would take 6 step
// this is the same pattern for each color
// red -> orange = 1
// red -> yellow = 2
// red -> green = 3
// red -> blue = 4
// red -> violet = 5

// mark all color with a value, then we calculate the distance by adding/deducting
//r -> r = 6
//r -> o = 1
//o -> y = 1
//y -> g = 1
//g -> b = 1
//b -> v = 1