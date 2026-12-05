package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/csmith/kowalski/v6"
)

type wordsFunctionWithContext func(context.Context, []*kowalski.SpellChecker, string, ...kowalski.MultiplexOption) ([][]string, error)
type wordsFunction func([]*kowalski.SpellChecker, string, ...kowalski.MultiplexOption) [][]string

func stripWhitespace(input string) string {
	return strings.Join(strings.Fields(input), "")
}

func getResultsWithContext(ctx context.Context, checker []*kowalski.SpellChecker, input string, function wordsFunctionWithContext) (success bool, results map[string][]string) {
	input = stripWhitespace(input)
	if input == "" || len(input) > 100 {
		success = false
		results = make(map[string][]string)
	} else {
		success = true
		tmpResults, err := function(ctx, checker, input, kowalski.Dedupe)
		if err != nil {
			success = false
		}
		results = map[string][]string{"Standard": tmpResults[0], "Urban Dictionary": tmpResults[1]}
	}
	return
}

func getResults(checker []*kowalski.SpellChecker, input string, function wordsFunction) (success bool, results map[string][]string) {
	input = stripWhitespace(input)
	if input == "" || len(input) > 100 {
		success = false
		results = make(map[string][]string)
	} else {
		success = true
		tmpResults := function(checker, input, kowalski.Dedupe)
		results = map[string][]string{"Standard": tmpResults[0], "Urban Dictionary": tmpResults[1]}
	}
	return
}

func analyse(words *kowalski.SpellChecker, input string) (success bool, result []string) {
	success = true
	result = append(kowalski.Analyse(words, input), analyseBinaryLetters(input)...)
	return
}

// analyseBinaryLetters reports input where every 8 bit group starts 010 or 011, the prefixes of A-Z and a-z in ASCII.
func analyseBinaryLetters(input string) []string {
	bits := stripWhitespace(input)
	if bits == "" || len(bits)%8 != 0 {
		return nil
	}
	decoded := make([]byte, 0, len(bits)/8)
	for i := 0; i < len(bits); i += 8 {
		value, err := strconv.ParseUint(bits[i:i+8], 2, 8)
		if err != nil || value>>6 != 0b01 {
			return nil
		}
		decoded = append(decoded, byte(value))
	}
	return []string{fmt.Sprintf("Binary groups all start 010 or 011 - might be ASCII letters: %s", decoded)}
}

func loadWords(wordlistFolder string) []*kowalski.SpellChecker {
	files, err := os.ReadDir(wordlistFolder)
	if err != nil {
		return nil
	}
	files, err = os.ReadDir(wordlistFolder)
	if err != nil {
		return nil
	}
	var wls []*kowalski.SpellChecker
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".wl") {
			wl, err := loadWordList(filepath.Join(wordlistFolder, file.Name()))
			if err == nil {
				wls = append(wls, wl)
			} else {
				slog.Error("Unable to load wordlist", "file", filepath.Join(wordlistFolder, file.Name()), "error", err)
			}
		}
	}
	return wls
}

func loadWordList(wordfile string) (*kowalski.SpellChecker, error) {
	slog.Info("Loading wordlist", "file", wordfile)
	f, err := os.Open(wordfile)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
	}()
	return kowalski.LoadSpellChecker(f)
}
