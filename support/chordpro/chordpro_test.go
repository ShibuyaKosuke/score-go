package chordpro

import (
	"encoding/json"
	"reflect"
	"testing"
)

func assertJSON(t *testing.T, want string, got any) {
	t.Helper()
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var w, g any
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("bad expectation: %v", err)
	}
	if err := json.Unmarshal(b, &g); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(w, g) {
		t.Errorf("JSON mismatch\nwant: %s\n got: %s", want, b)
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			"parses chords, sections and chorus",
			"{c:Aメロ}\n歌い出し[C]あい[G7]うえ\n\n\n{soc}\n[Am]さび\n{eoc}\n\n",
			`[
				{"type":"section","text":"Aメロ"},
				{"type":"line","chorus":false,"segments":[
					{"chord":null,"lyric":"歌い出し"},
					{"chord":"C","lyric":"あい"},
					{"chord":"G7","lyric":"うえ"}
				]},
				{"type":"blank"},
				{"type":"line","chorus":true,"segments":[{"chord":"Am","lyric":"さび"}]}
			]`,
		},
		{"ignores metadata directives", "{title: 曲名}\n{key:C}", `[]`},
		{
			"chord-only line with bars becomes measures",
			"|: [C] [G/B] | [Am7] | | [%] :| x2",
			`[{"type":"measures","chorus":false,"measures":[
				{"left":"|:","chords":[{"name":"C","beats":null,"accent":false},{"name":"G/B","beats":null,"accent":false}],"right":null,"note":null},
				{"left":"|","chords":[{"name":"Am7","beats":null,"accent":false}],"right":null,"note":null},
				{"left":"|","chords":[],"right":null,"note":null},
				{"left":"|","chords":[{"name":"%","beats":null,"accent":false}],"right":":|","note":null}
			],"note":"x2","text":null}]`,
		},
		{
			"bracket headings",
			"【1サビ】\n【Intro】Piano only",
			`[
				{"type":"section","text":"1サビ"},
				{"type":"section","text":"Intro"},
				{"type":"line","chorus":false,"segments":[{"chord":null,"lyric":"Piano only"}]}
			]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertJSON(t, tt.want, Parse(tt.body))
		})
	}
}

func TestParseFirstBlockField(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		field func(Block) any
		want  string
	}{
		{
			"measures without leading or trailing bar",
			"[F] || [G]",
			func(b Block) any { return b.Measures },
			`[
				{"left":null,"chords":[{"name":"F","beats":null,"accent":false}],"right":null,"note":null},
				{"left":"||","chords":[{"name":"G","beats":null,"accent":false}],"right":null,"note":null}
			]`,
		},
		{
			"chordwiki rhythm notation",
			"|[Dm9]----[Em7/D]----|[Am]---- ----|---- ----|[Dsus4]---- ---[D]>|",
			func(b Block) any { return b },
			`{"type":"measures","chorus":false,"measures":[
				{"left":"|","chords":[{"name":"Dm9","beats":4,"accent":false},{"name":"Em7/D","beats":4,"accent":false}],"right":null,"note":null},
				{"left":"|","chords":[{"name":"Am","beats":8,"accent":false}],"right":null,"note":null},
				{"left":"|","chords":[],"right":null,"note":null},
				{"left":"|","chords":[{"name":"Dsus4","beats":7,"accent":false},{"name":"D","beats":1,"accent":true}],"right":"|","note":null}
			],"note":null,"text":null}`,
		},
		{
			"chordwiki accents, offbeat start and annotations",
			"|[Em7]>>>> --[E7]>-|--[C]------|[Am]---- ---(rit.)|",
			func(b Block) any { return b.Measures },
			`[
				{"left":"|","chords":[{"name":"Em7","beats":6,"accent":true},{"name":"E7","beats":2,"accent":true}],"right":null,"note":null},
				{"left":"|","chords":[{"name":null,"beats":2,"accent":false},{"name":"C","beats":6,"accent":false}],"right":null,"note":null},
				{"left":"|","chords":[{"name":"Am","beats":7,"accent":false}],"right":"|","note":"rit."}
			]`,
		},
		{
			"text after last bar is kept",
			"||[G]---- ----|[D/F#]---- ----||　ひかりのなかで",
			func(b Block) any {
				return map[string]any{"type": b.Type, "text": b.Text, "note": b.Note, "right": b.Measures[1].Right}
			},
			`{"type":"measures","text":"ひかりのなかで","note":null,"right":"||"}`,
		},
		{
			"bracketed bars in lyric lines",
			"あさ[|] [D]ひかり",
			func(b Block) any { return b.Segments },
			`[{"chord":null,"lyric":"あさ"},{"bar":"|"},{"chord":null,"lyric":" "},{"chord":"D","lyric":"ひかり"}]`,
		},
		{
			"line with lyrics and rhythm but no bars stays a line",
			"[Am]---- ---(rit.) あ[Dm7]さひ",
			func(b Block) any { return b.Type },
			`"line"`,
		},
		{
			"bars inside lyric lines",
			"|[C]うさぎ|お[G]いし||",
			func(b Block) any { return b.Segments },
			`[
				{"bar":"|"},
				{"chord":"C","lyric":"うさぎ"},
				{"bar":"|"},
				{"chord":null,"lyric":"お"},
				{"chord":"G","lyric":"いし"},
				{"bar":"||"}
			]`,
		},
		{"line with bars and words is not measures", "| [C] ラララ |", func(b Block) any { return b.Type }, `"line"`},
		{"chords without bars are not measures", "[C] [G]", func(b Block) any { return b.Type }, `"line"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blocks := Parse(tt.body)
			if len(blocks) == 0 {
				t.Fatal("no blocks")
			}
			assertJSON(t, tt.want, tt.field(blocks[0]))
		})
	}
}

func TestChords(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []string
	}{
		{"lists unique chords in order", "[C]あ[G/B]い[C]う[ Am ]え", []string{"C", "G/B", "Am"}},
		{"bracketed bars are not chords", "あさ[|] [D]ひかり[||]", []string{"D"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Chords(tt.body); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFromChordsOverLyrics(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{
			"converts chords over lyrics",
			"{c:Aメロ}\nC       G       Am\nうさぎおいし かのやま\n\nF  G  C\n| Dm7 | G7 |",
			"{c:Aメロ}\n[C]うさぎお[G]いし か[Am]のやま\n\n[F] [G] [C]\n| [Dm7] | [G7] |",
		},
		{"chord at second column of wide char goes before it", " C\nあい", "[C]あい"},
		{"chords longer than lyric are appended", "    C  G\nあ", "あ[C][G]"},
		{"lines with words are not chord lines", "Be my baby\nA bad day", "Be my baby\nA bad day"},
		{"bars attached to chords", "|C  |G  |Am F |", "| [C] | [G] | [Am] [F] |"},
		{"extension dashes and repeat sign", "| D---- % | A |", "| [D] [%] | [A] |"},
		{"bars attached to chords over lyrics", "|C  |G\nあいうえ", "|[C]あい|[G]うえ"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FromChordsOverLyrics(tt.text); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
