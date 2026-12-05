package main

import (
	"context"
	"reflect"
	"testing"

	"github.com/csmith/kowalski/v6"
)

func TestRotations(t *testing.T) {
	success, results := rotations("Az, b!", "")
	lines := results["ROT"]
	if !success || len(lines) != 26 {
		t.Fatalf("got success %v with %d lines", success, len(lines))
	}
	if lines[0] != "1: Ba, c!" {
		t.Errorf("ROT1 = %q", lines[0])
	}
	if lines[25] != "26: Az, b!" {
		t.Errorf("ROT26 = %q", lines[25])
	}
}

func TestNthLetters(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		sequence string
		success  bool
		want     map[string][]string
	}{
		{
			name:     "multiple numbers",
			input:    "hello, world",
			sequence: "1 6,10",
			success:  true,
			want: map[string][]string{
				"Letters at positions":  {"hwd"},
				"Letter from each word": {"h?"},
			},
		},
		{
			name:     "single number repeats and adds every nth",
			input:    "abc def",
			sequence: "2",
			success:  true,
			want: map[string][]string{
				"Letters at positions":  {"b"},
				"Letter from each word": {"be"},
				"Every nth letter":      {"bdf"},
			},
		},
		{
			name:     "out of range",
			input:    "ab",
			sequence: "0 3",
			success:  true,
			want: map[string][]string{
				"Letters at positions":  {"??"},
				"Letter from each word": {"?"},
			},
		},
		{name: "no sequence", input: "ab", sequence: "x"},
		{name: "overflowing number", input: "ab", sequence: "99999999999999999999"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			success, results := nthLetters(tt.input, tt.sequence)
			if success != tt.success {
				t.Fatalf("success = %v", success)
			}
			if !reflect.DeepEqual(results, tt.want) {
				t.Errorf("results = %v", results)
			}
		})
	}
}

func TestConvertBases(t *testing.T) {
	success, results := convertBases("ff 10", "16")
	if !success {
		t.Fatal("expected success")
	}
	from := results["From each base, in decimal"]
	if len(from) != 21 || from[0] != "16: 255 16" {
		t.Errorf("from = %v", from)
	}
	to := results["To each base, from base 16"]
	if len(to) != 35 || to[0] != "2: 11111111 10000" || to[8] != "10: 255 16" {
		t.Errorf("to = %v", to)
	}
}

func TestConvertBasesDefaultsToDecimal(t *testing.T) {
	_, results := convertBases("255", "")
	if to := results["To each base, from base 10"]; len(to) != 35 || to[14] != "16: ff" {
		t.Errorf("to = %v", to)
	}
}

func TestConvertBasesInvalid(t *testing.T) {
	for _, tt := range []struct{ input, from string }{
		{"!", ""},
		{"10", "1"},
		{"10", "37"},
		{"10", "x"},
	} {
		if success, _ := convertBases(tt.input, tt.from); success {
			t.Errorf("convertBases(%q, %q) succeeded", tt.input, tt.from)
		}
	}
}

func TestConvertBasesInputNotValidInFromBase(t *testing.T) {
	success, results := convertBases("9", "2")
	if !success || results["To each base, from base 2"] != nil {
		t.Errorf("success = %v, results = %v", success, results)
	}
}

func TestAnalyseBinaryLetters(t *testing.T) {
	const hint = "Binary groups all start 010 or 011 - might be ASCII letters: "
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{name: "spaced", input: "01001000 01101001", want: []string{hint + "Hi"}},
		{name: "unspaced", input: "0100100001101001", want: []string{hint + "Hi"}},
		{name: "group with other prefix", input: "01001000 00100000"},
		{name: "not a multiple of 8", input: "0100100"},
		{name: "not binary", input: "abcdefgh"},
		{name: "empty", input: "  "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := analyseBinaryLetters(tt.input); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v", got)
			}
		})
	}
}

func TestGetResultsStripsWhitespace(t *testing.T) {
	var got string
	withContext := func(_ context.Context, _ []*kowalski.SpellChecker, input string, _ ...kowalski.MultiplexOption) ([][]string, error) {
		got = input
		return [][]string{nil, nil}, nil
	}
	without := func(_ []*kowalski.SpellChecker, input string, _ ...kowalski.MultiplexOption) [][]string {
		got = input
		return [][]string{nil, nil}
	}

	if success, _ := getResultsWithContext(context.Background(), nil, " a b\tc\n", withContext); !success || got != "abc" {
		t.Errorf("with context: success = %v, input = %q", success, got)
	}
	if success, _ := getResults(nil, " 2 3\n", without); !success || got != "23" {
		t.Errorf("without context: success = %v, input = %q", success, got)
	}
	if success, _ := getResults(nil, " \t ", without); success {
		t.Error("whitespace only input succeeded")
	}
}
