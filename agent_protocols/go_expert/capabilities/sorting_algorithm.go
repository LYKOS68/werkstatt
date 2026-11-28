// Package capabilities sorts the serialized vowel lists deterministically.
//
// Order is by Unicode code point: for valid UTF-8, byte order and code point order are identical,
// so sort.Strings gives the code point order without decoding runes. As a result uppercase comes
// before lowercase ("Zug" < "aus") and umlauts come after z ("zu" < "Äst").
package capabilities

import (
	"encoding/json"
	"errors"
	"sort"
	"unicode/utf8"
)

// ErrInvalidUTF8 reports a word that is not valid UTF-8; its byte order would not match code point order.
var ErrInvalidUTF8 = errors.New("word is not valid UTF-8")

// SortWords returns a sorted copy of words and leaves the input untouched.
// The result is never nil, so it serializes as [] and not as null.
func SortWords(words []string) ([]string, error) {
	sorted := make([]string, len(words))
	copy(sorted, words)
	for _, w := range sorted {
		if !utf8.ValidString(w) {
			return nil, ErrInvalidUTF8
		}
	}
	// Stable keeps the result identical across runs, even though equal strings are interchangeable.
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	return sorted, nil
}

// SortJSON reads a JSON array of strings, sorts it and writes it back in the format of the
// *_one_syllable.json files: two-space indent, umlauts unescaped.
func SortJSON(data []byte) ([]byte, error) {
	var words []string
	if err := json.Unmarshal(data, &words); err != nil {
		return nil, err
	}
	sorted, err := SortWords(words)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(sorted, "", "  ")
}
