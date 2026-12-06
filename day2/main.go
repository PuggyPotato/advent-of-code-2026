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

	//freq map for q2
	freqMap := make([]int, 6)

	for _, char := range input {
		value := mapping[char]
		temp := value - last
		if temp <= 0 {
			temp += 6
		}
		count += temp
		last = value
		
		// adding to freq map for q2
		switch char {
		case 'r':
			freqMap[5]++
		case 'o':
			freqMap[0]++
		case 'y':
			freqMap[1]++
		case 'g':
			freqMap[2]++
		case 'b':
			freqMap[3]++
		case 'v':
			freqMap[4]++
		}
	}

	// count for q2
	q2_count := 0
	//reverse loop through the colors as it provides the largest spaces ( with red at last as waypoint starts with red)
	lastSeen := -1
	for i := 5; i >= 0; i-- {
		if freqMap[i] > 0 {
			// edge case for first color
			if lastSeen == -1 {
				q2_count += 6 * freqMap[i]
			} else {
				q2_count += (i - lastSeen) + 6
				q2_count += (freqMap[i] - 1) * 6
			}
			lastSeen = i
		}
	}


	fmt.Printf("total: %d\n", count)
	fmt.Printf("total for q2: %d\n", q2_count)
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