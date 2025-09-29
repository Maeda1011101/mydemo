package main

import "fmt"

func getUniq(s []int) []int {
	seen := make(map[int]bool)
	var result []int
	for _, num := range s {
		// если такого ещё не встречали, то выводим
		if !seen[num] {
			seen[num] = true
			result = append(result, num)
		}
	}
	return result
}

// теперь ищем пересечения
func findIntersection(a, b []int) []int {
	seenInA := make(map[int]bool)
	for _, num := range a {
		seenInA[num] = true
	}

	var result []int
	for _, num := range b {
		if seenInA[num] {
			result = append(result, num)
			seenInA[num] = false
		}
	}
	return result
}

func mainUniq(a, b []int) []int {
	uniqueSet := make(map[int]bool)
	for _, num := range a {
		uniqueSet[num] = true
	}
	for _, num := range b {
		uniqueSet[num] = true
	}
	var result []int
	for num := range uniqueSet {
		result = append(result, num)
	}
	return result
}

func main() {
	a := []int{5, 1, 2, 5}
	b := []int{4, 2, 5, 1, 1, 2}

	uniqueA := getUniq(a)
	uniqueB := getUniq(b)
	intersection := findIntersection(a, b)
	allUniques := mainUniq(a, b)

	fmt.Println(uniqueA, uniqueB)
	fmt.Println(intersection)
	fmt.Println(allUniques)
}
