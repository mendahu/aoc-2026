package day_02

import (
	"errors"
	"strconv"
	"strings"
)

func Day02(input []string, part string) (string, error) {
	if part == "1" {
		return Day02Part01(input, part)
	} else if part == "2" {
		return Day02Part02(input, part)
	}
	return "", errors.New("invalid part")
}

func Day02Part01(input []string, part string) (string, error) {
	valMap := map[string]map[string]int{
		"r": {
			"o": 1,
			"y": 2,
			"g": 3,
			"b": 4,
			"v": 5,
			"r": 6,
		},
		"o": {
			"y": 1,
			"g": 2,
			"b": 3,
			"v": 4,
			"r": 5,
			"o": 6,
		},
		"y": {
			"g": 1,
			"b": 2,
			"v": 3,
			"r": 4,
			"o": 5,
			"y": 6,
		},
		"g": {
			"b": 1,
			"v": 2,
			"r": 3,
			"o": 4,
			"y": 5,
			"g": 6,
		},
		"b": {
			"v": 1,
			"r": 2,
			"o": 3,
			"y": 4,
			"g": 5,
			"b": 6,
		},
		"v": {
			"r": 1,
			"o": 2,
			"y": 3,
			"g": 4,
			"b": 5,
			"v": 6,
		},
	}

	program := input[0]
	program = strings.Join([]string{"r", program}, "")

	distance := 0

	for i := 0; i < len(program) - 1; i++ {
		first := string(program[i])
		second := string(program[i+1])
		value := valMap[first][second]
		distance += value
	}
	return strconv.Itoa(distance), nil
}

type Values struct {
	key string
	value int
}

func findValuesIndexByProgramValue(values []Values, programValue int) int {
	index := -1
	for i, v := range values {
		if v.key == string(programValue) {
			index = i
			break
		}
	}
	return index
}

func Day02Part02(input []string, part string) (string, error) {
	program := input[0]
	program = strings.Join([]string{"r", program}, "")

	values := []Values{}

	for i := 0; i < len(program); i++ {
		index := findValuesIndexByProgramValue(values, int(program[i]))
		if index == -1 {
			values = append(values, struct {
				key string
				value int
			}{
				key: string(program[i]),
				value: 1,
			})
		} else {
			values[index].value++
		}
	}

	result := ""

	for i := 0; i < len(values); i++ {
		subResult := ""
		for j := 0; j < values[i].value; j++ {
			subResult += values[i].key
		}
		result += subResult
	}

	return Day02Part01([]string{result}, "1")
}
