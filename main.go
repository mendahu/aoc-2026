package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/mendahu/aoc-2026/solutions/day_01"
	"github.com/mendahu/aoc-2026/solutions/day_02"
	"github.com/mendahu/aoc-2026/utilities"
)

func main() {
	//defaults
	day := "01"
	part := "1"
	sample := false

	args := os.Args[1:]
	if len(args) > 0 {
		day = args[0]
	}
	if len(args) > 1 {
		part = args[1]
	}
	if len(args) > 2 {
		sample = args[2] == "true"
	}

	dayInt, error := strconv.Atoi(day)
	if error != nil {
		fmt.Println(errors.New("invalid day property. Could not convert to integer."))
		os.Exit(1)
	}
	if dayInt < 1 || dayInt > 12 {
		fmt.Println(errors.New("invalid day property. Must be between 1 and 12."))
		os.Exit(1)
	}
	if part != "1" && part != "2" {
		fmt.Println(errors.New("invalid part property. Must be 1 or 2."))
		os.Exit(1)
	}

	input, error := utilities.ParseInput(dayInt, sample)
	if error != nil {
		fmt.Println(error)
	}
	result := ""
	switch dayInt {
	case 1:
		result, error = day_01.Day01(input, part)
	case 2:
		result, error = day_02.Day02(input, part)
	default:
		fmt.Println(errors.New("invalid day property. No solution implemented for this day."))
		os.Exit(1)
	}
	if error != nil {
		fmt.Println(error)
		os.Exit(1)
	}
	fmt.Println(result)
}
