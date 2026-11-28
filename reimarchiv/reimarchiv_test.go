package reimarchiv

import (
	"encoding/json"
	"testing"
)

func TestKey(t *testing.T) {
	for word, want := range map[string]string{
		"Nacht": "acht", "Haus": "aus", "Quelle": "e", "Seeln": "eeln", "Brust": "ust", "Licht": "icht", "brrr": "brrr", "Bäume": "e",
	} {
		if got := Key(word); got != want {
			t.Errorf("Key(%q) = %q, want %q", word, got, want)
		}
	}
}

func TestEndWord(t *testing.T) {
	cases := []struct {
		line, word string
		ok         bool
	}{
		{"tief in meiner Brust und sie sind am [Streitn] ", "Streitn", true},
		{"Oh Baby, sag mir mal was ist denn das?", "das", true},
		{"**Strophe 1**", "", false},
		{"* **HOOK = 8 BARS**", "", false},
		{"(Intro)", "", false},
		{"   ", "", false},
		{"!!!", "", false},
	}
	for _, c := range cases {
		if w, ok := EndWord(c.line); w != c.word || ok != c.ok {
			t.Errorf("EndWord(%q) = %q, %v; want %q, %v", c.line, w, ok, c.word, c.ok)
		}
	}
}

func TestBuild(t *testing.T) {
	songs := []Song{
		{ID: 2, Title: "B", Content: "ich lauf durch die Nacht\nkein Licht"},
		{ID: 1, Title: "A", Content: "**Hook**\nwas hast du gemacht\nin der Nacht\nnur ein Haus"},
	}
	a := Build(songs)
	if len(a.Songs) != 2 || a.Songs[0].SongID != 1 {
		t.Fatalf("songs not ordered by id: %+v", a.Songs)
	}
	s := a.Songs[0]
	if len(s.Ends) != 3 || s.Ends[0].Line != 2 || s.Ends[0].Word != "gemacht" {
		t.Fatalf("ends of song 1: %+v", s.Ends)
	}
	if len(s.Families) != 1 || s.Families[0].Key != "acht" || len(s.Families[0].Ends) != 2 {
		t.Fatalf("families of song 1: %+v", s.Families)
	}
	if len(a.Songs[1].Families) != 0 {
		t.Fatalf("song 2 has no rhyme pair: %+v", a.Songs[1].Families)
	}
	if len(a.Keys) != 1 || a.Keys[0].Key != "acht" || len(a.Keys[0].Ends) != 3 {
		t.Fatalf("cross-song keys: %+v", a.Keys)
	}
	if got := a.Keys[0].Words; len(got) != 2 || got[0] != "gemacht" || got[1] != "nacht" {
		t.Fatalf("family words not lower-case, unique, sorted: %v", got)
	}
	// Same input in another order must give the same bytes.
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(Build([]Song{songs[1], songs[0]}))
	if string(x) != string(y) {
		t.Fatal("Build is not deterministic")
	}
}

func TestBuildEmpty(t *testing.T) {
	b, _ := json.Marshal(Build(nil))
	if string(b) != `{"songs":[],"keys":[]}` {
		t.Fatalf("empty archive = %s", b)
	}
}
