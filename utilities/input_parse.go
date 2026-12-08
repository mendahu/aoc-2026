package utilities

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func ParseInput(day int, sample bool) ([]string, error) {
	path := fmt.Sprintf("inputs/day_%02d", day)
	if sample {
		path += "/sample.txt"
		} else {
			path += "/data.txt"
		}
		
	contents, error := os.ReadFile(path)
	if error != nil {
		fmt.Println(error)
		return nil, errors.New("could not read input file.")
	}

	input := strings.Split(string(contents), "\n")

	return input, nil
}
