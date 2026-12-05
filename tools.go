package main

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"unicode"
)

const (
	minBase         = 2
	maxBase         = 36
	missingLetter   = '?'
	defaultFromBase = 10
)

func rotations(input, _ string) (success bool, results map[string][]string) {
	lines := make([]string, 0, 26)
	for shift := 1; shift <= 26; shift++ {
		lines = append(lines, fmt.Sprintf("%d: %s", shift, rotate(input, shift)))
	}
	return true, map[string][]string{"ROT": lines}
}

func rotate(input string, shift int) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return 'a' + (r-'a'+rune(shift))%26
		case r >= 'A' && r <= 'Z':
			return 'A' + (r-'A'+rune(shift))%26
		}
		return r
	}, input)
}

// nthLetters uses 1-based positions and ignores non-letters. The sequence repeats if there are more words than numbers.
func nthLetters(input, sequence string) (success bool, results map[string][]string) {
	numbers, err := parseSequence(sequence)
	if err != nil || len(numbers) == 0 {
		return false, nil
	}

	all := onlyLetters(input)
	positions := make([]rune, 0, len(numbers))
	for _, number := range numbers {
		positions = append(positions, letterAt(all, number))
	}

	var perWord []rune
	for i, word := range strings.Fields(input) {
		perWord = append(perWord, letterAt(onlyLetters(word), numbers[i%len(numbers)]))
	}

	results = map[string][]string{
		"Letters at positions":  {string(positions)},
		"Letter from each word": {string(perWord)},
	}
	if len(numbers) == 1 && numbers[0] > 0 {
		var every []rune
		for i := numbers[0] - 1; i < len(all); i += numbers[0] {
			every = append(every, all[i])
		}
		results["Every nth letter"] = []string{string(every)}
	}
	return true, results
}

func parseSequence(sequence string) ([]int, error) {
	fields := strings.FieldsFunc(sequence, func(r rune) bool {
		return !unicode.IsDigit(r)
	})
	numbers := make([]int, 0, len(fields))
	for _, field := range fields {
		number, err := strconv.Atoi(field)
		if err != nil {
			return nil, err
		}
		numbers = append(numbers, number)
	}
	return numbers, nil
}

func onlyLetters(input string) []rune {
	var letters []rune
	for _, r := range input {
		if unicode.IsLetter(r) {
			letters = append(letters, r)
		}
	}
	return letters
}

func letterAt(letters []rune, position int) rune {
	if position < 1 || position > len(letters) {
		return missingLetter
	}
	return letters[position-1]
}

// convertBases reads each space separated number in input in every base it is valid in, and converts it from the
// "from" base (decimal if empty) to every base.
func convertBases(input, from string) (success bool, results map[string][]string) {
	source := defaultFromBase
	if from != "" {
		var err error
		source, err = strconv.Atoi(from)
		if err != nil || source < minBase || source > maxBase {
			return false, nil
		}
	}

	tokens := strings.Fields(input)
	var fromLines, toLines []string
	for base := minBase; base <= maxBase; base++ {
		if numbers, ok := parseNumbers(tokens, base); ok {
			fromLines = append(fromLines, fmt.Sprintf("%d: %s", base, formatNumbers(numbers, defaultFromBase)))
		}
	}
	if len(fromLines) == 0 {
		return false, nil
	}
	if numbers, ok := parseNumbers(tokens, source); ok {
		for base := minBase; base <= maxBase; base++ {
			toLines = append(toLines, fmt.Sprintf("%d: %s", base, formatNumbers(numbers, base)))
		}
	}
	return true, map[string][]string{
		"From each base, in decimal":                      fromLines,
		fmt.Sprintf("To each base, from base %d", source): toLines,
	}
}

func parseNumbers(tokens []string, base int) ([]*big.Int, bool) {
	numbers := make([]*big.Int, 0, len(tokens))
	for _, token := range tokens {
		number, ok := new(big.Int).SetString(token, base)
		if !ok {
			return nil, false
		}
		numbers = append(numbers, number)
	}
	return numbers, true
}

func formatNumbers(numbers []*big.Int, base int) string {
	formatted := make([]string, 0, len(numbers))
	for _, number := range numbers {
		formatted = append(formatted, number.Text(base))
	}
	return strings.Join(formatted, " ")
}
