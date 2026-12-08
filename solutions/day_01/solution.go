package day_01

import (
	"sort"
	"strconv"
)

func sortSliceByValue(input []struct {
	key   string
	value int
}, direction string) {
	sort.Slice(input, func(i, j int) bool {
		if direction == "ascending" {
			return input[i].value < input[j].value
		}
		return input[i].value > input[j].value
	})
}

func sortSliceByPart(input []struct {
	key   string
	value int
}, part string) {
	if part == "1" {
		sortSliceByValue(input, "ascending")
	} else if part == "2" {
		sortSliceByValue(input, "descending")
	}
}

func shouldReplace(subject int, object int, part string) bool {
	if part == "1" {
		return subject > object
	} else if part == "2" {
		return subject < object
	}
	return false
}

func Day01(input []string, part string) (string, error) {
	counts := map[string]int{}

	for _, line := range input {

		if _, ok := counts[line]; ok {
			counts[line]++
		} else {
			counts[line] = 0
		}
	}


	three := [3]struct {
		key   string
		value int		
	}{

	}

	sortSliceByPart(three[:], part)

	i := 0
	for key, value := range counts {
		if i < 3 {
			three[i].key = key
			three[i].value = value
			i++
			continue
		}
		
		if shouldReplace(value, three[0].value, part) {
			three[0].key = key
			three[0].value = value
			sortSliceByPart(three[:], part)
		} else if shouldReplace(value, three[1].value, part) {
			three[1].key = key
			three[1].value = value
			sortSliceByPart(three[:], part)
		} else if shouldReplace(value, three[2].value, part) {
			three[2].key = key
			three[2].value = value
			sortSliceByPart(three[:], part)
		} else {
			continue
		}
	}

	var numbers [3]int
	var error error
	numbers[0], error = strconv.Atoi(three[0].key)
	if error != nil {
		return "", error
	}
	numbers[1], error = strconv.Atoi(three[1].key)
	if error != nil {
		return "", error
	}
	numbers[2], error = strconv.Atoi(three[2].key)
	if error != nil {
		return "", error
	}
	product := numbers[0] * numbers[1] * numbers[2]
	solution := strconv.Itoa(product)
	return solution, nil
}
