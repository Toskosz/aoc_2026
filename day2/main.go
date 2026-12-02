package main

import "fmt"

func get_distance_traveled(current_position rune, destination rune) int {
	// Source - https://stackoverflow.com/a/18342312
	// Posted by squiguy, modified by community. See post 'Timeline' for change history
	// Retrieved 2026-12-02, License - CC BY-SA 4.0

	myMap := map[rune]map[rune]int{
		'r': {'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5},
		'o': {'r': 5, 'o': 6, 'y': 1, 'g': 2, 'b': 3, 'v': 4},
		'y': {'r': 4, 'o': 5, 'y': 6, 'g': 1, 'b': 2, 'v': 3},
		'g': {'r': 3, 'o': 4, 'y': 5, 'g': 6, 'b': 1, 'v': 2},
		'b': {'r': 2, 'o': 3, 'y': 4, 'g': 5, 'b': 6, 'v': 1},
		'v': {'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6},
	}
	return myMap[current_position][destination]
}

func main() {
	var input string
	current_position := 'r'
	distance_traveled := 0
	fmt.Scan(&input)

	for _, r := range input {
		fmt.Printf("%c ", current_position)
		distance_traveled += get_distance_traveled(current_position, r)
		current_position = r
	}
	fmt.Println(distance_traveled)
}
