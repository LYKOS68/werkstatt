// Package reimarchiv builds the personal rhyme archive from finished songs: the end word of every
// lyric line, its rhyme key, and the rhyme families per song and across all songs.
// It does no I/O, so the caller decides where songs come from and where the archive goes.
package reimarchiv

import (
	"slices"
	"strings"
	"unicode"
)

// Song is the input: one finished song text.
type Song struct {
	ID      int
	Title   string
	Content string
}

// End is one lyric line reduced to its end word; Line counts from 1 in the original text.
type End struct {
	SongID int    `json:"song_id"`
	Line   int    `json:"line"`
	Word   string `json:"word"`
	Key    string `json:"key"`
	Text   string `json:"text"`
}

// Family is a set of end words with the same rhyme key, found in at least two lines.
type Family struct {
	Key   string   `json:"key"`
	Words []string `json:"words"`
	Ends  []End    `json:"ends"`
}

// SongRhymes is the archive entry of one song.
type SongRhymes struct {
	SongID   int      `json:"song_id"`
	Title    string   `json:"title"`
	Ends     []End    `json:"ends"`
	Families []Family `json:"families"`
}

// Archive is the whole personal rhyme archive. It has no timestamp, so equal songs give byte-equal files.
type Archive struct {
	Songs []SongRhymes `json:"songs"`
	Keys  []Family     `json:"keys"`
}

// isVowel matches web/rhyme.js: aeiouyäöü, but u after q belongs to the consonant (Quelle).
func isVowel(w []rune, i int) bool {
	return strings.ContainsRune("aeiouyäöü", w[i]) && !(w[i] == 'u' && i > 0 && w[i-1] == 'q')
}

// Key returns the word from its last vowel group to the end (Nacht → acht, Haus → aus),
// the same rule as rhymeKey in web/rhyme.js, so archive and canvas search agree.
func Key(word string) string {
	w := []rune(strings.ToLower(word))
	i := len(w) - 1
	for i >= 0 && !isVowel(w, i) {
		i--
	}
	for i > 0 && isVowel(w, i-1) {
		i--
	}
	if i < 0 {
		return string(w)
	}
	return string(w[i:])
}

// isHeader reports section markers like "**Strophe 1**", "(Intro)" or "[Hook]"; they carry no rhyme.
func isHeader(line string) bool {
	return line == "" || strings.ContainsRune("*([#", rune(line[0]))
}

// EndWord returns the last run of letters in a line; ok is false for header and empty lines.
func EndWord(line string) (word string, ok bool) {
	line = strings.TrimSpace(line)
	if isHeader(line) {
		return "", false
	}
	r := []rune(line)
	end := len(r)
	for end > 0 && !unicode.IsLetter(r[end-1]) {
		end--
	}
	start := end
	for start > 0 && unicode.IsLetter(r[start-1]) {
		start--
	}
	if start == end {
		return "", false
	}
	return string(r[start:end]), true
}

// families groups ends by key, keeps keys found in ≥ 2 lines, largest family first, then by key.
func families(ends []End) []Family {
	byKey := map[string][]End{}
	for _, e := range ends {
		byKey[e.Key] = append(byKey[e.Key], e)
	}
	out := []Family{}
	for k, es := range byKey {
		if len(es) < 2 {
			continue
		}
		words := []string{}
		for _, e := range es {
			if w := strings.ToLower(e.Word); !slices.Contains(words, w) {
				words = append(words, w)
			}
		}
		slices.Sort(words)
		out = append(out, Family{Key: k, Words: words, Ends: es})
	}
	slices.SortFunc(out, func(a, b Family) int {
		if d := len(b.Ends) - len(a.Ends); d != 0 {
			return d
		}
		return strings.Compare(a.Key, b.Key)
	})
	return out
}

// Build scans every song line by line; songs are ordered by ID, so the result is deterministic.
func Build(songs []Song) Archive {
	songs = slices.Clone(songs)
	slices.SortFunc(songs, func(a, b Song) int { return a.ID - b.ID })
	arch := Archive{Songs: []SongRhymes{}}
	all := []End{}
	for _, s := range songs {
		ends := []End{}
		for i, line := range strings.Split(s.Content, "\n") {
			if w, ok := EndWord(line); ok {
				ends = append(ends, End{SongID: s.ID, Line: i + 1, Word: w, Key: Key(w), Text: strings.TrimSpace(line)})
			}
		}
		all = append(all, ends...)
		arch.Songs = append(arch.Songs, SongRhymes{SongID: s.ID, Title: s.Title, Ends: ends, Families: families(ends)})
	}
	arch.Keys = families(all)
	return arch
}
