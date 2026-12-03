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

func get_next_position(current_position rune, counter map[rune]int) (rune, int) {
	best_distance := 0
	var best_rune rune
	for r, count := range counter {
		candidate_distance := get_distance_traveled(current_position, r)
		if count > 0 && candidate_distance > best_distance {
			best_distance = candidate_distance
			best_rune = r
		}
	}
	return best_rune, best_distance
}

func main() {
	var input string
	current_position := 'r'
	distance_traveled := 0
	fmt.Scan(&input)
	counter := map[rune]int{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}

	for _, r := range input {
		counter[r]++
	}

	for len(counter) > 0 {
		fmt.Println(counter['r'], counter['o'], counter['y'], counter['g'], counter['b'], counter['v'])
		distance_traveled += counter[current_position] * 6
		delete(counter, current_position)
		next_step, distance := get_next_position(current_position, counter)
		if distance == 0 {
			break
		}

		counter[next_step]--
		distance_traveled += distance
		current_position = next_step
	}

	fmt.Println(distance_traveled)
}
