// Package chordpro は ChordPro 形式（のサブセット）の本文を表示用の構造に変換する。
//
//	[C]歌詞の[G]途中に[Am]コード   … コードは直後の歌詞の上に載る
//	{c:Aメロ} / {comment:サビ}     … セクション見出し
//	{soc} ... {eoc}                … サビ（コーラス）範囲
//	| || |: :|                     … 小節線（コードと小節線だけの行は小節を揃えて表示。行末の x2 は繰り返し回数）
//
// ChordWiki の書き方も読める:
//
//	|[Dm9]----[Em7/D]----|         … - は 8 分音符 1 つ分。小節内のコードを拍数に比例した幅で並べる
//	[D]>--                         … > はアクセント
//	歌[|] [D]詞                     … 括弧に入った小節線
//	|[G]---- ----|…||　歌詞 / (rit.) … 小節行の後ろの文字・括弧書きの注記
//	【1サビ】                        … 見出し
//	空行                           … 段落区切り
//
// {title:} などのメタ情報は曲情報フォームで持つので本文では無視する。
package chordpro

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/text/width"
)

// PHP の正規表現との対応:
//   - /u 付きの \s・\d は PCRE2_UCP により Unicode 版（\s は U+3000 を含む）、/u 無しの \s は ASCII の空白（\v を含む）。
//     RE2 の \s は \v を含まないので明示する。
//   - \R は PCRE の既定（BSR_UNICODE）に合わせる。
const (
	wsU = `\t\n\v\f\r\p{Z}`
	wsA = `\t\n\v\f\r `
	bar = `\|\||\|:|:\||\|`
)

var (
	newlineRe   = regexp.MustCompile(`\r\n|[\n\v\f\r\x{85}\x{2028}\x{2029}]`)
	directiveRe = regexp.MustCompile(`(?i)^\{[` + wsA + `]*([a-z_]+)[` + wsA + `]*(?::[` + wsA + `]*(.*?))?[` + wsA + `]*\}$`)
	headingRe   = regexp.MustCompile(`^【(.+?)】[` + wsU + `]*(.*)$`)

	// コード上段形式の 1 トークン（コード・N.C.・1 小節リピートの %）
	chordTokenRe = regexp.MustCompile(`^(N\.?C\.?|%|[A-G][#b♯♭]?[^` + wsU + `/|]*(/[A-G][#b♯♭]?)?)$`)
	barOnlyRe    = regexp.MustCompile(`^(?:` + bar + `)$`)
	bracketBarRe = regexp.MustCompile(`^\[[` + wsA + `]*(` + bar + `)[` + wsA + `]*\]$`)
	tokenSplitRe = regexp.MustCompile(`(\[[^\]]*\]|` + bar + `)`)
	chordLineRe  = regexp.MustCompile(bar + `|[^` + wsU + `|]+`)
	bracketedRe  = regexp.MustCompile(`\[([^\]\r\n]+)\]`)

	// 小節の中に書ける文字（空白・ChordWiki の拍の記号 - と アクセント >）
	rhythmRe = regexp.MustCompile(`^[` + wsU + `　\-－>]*$`)
	// 小節行の行末に置ける繰り返し回数（x2, ×3, (x4) など）
	repeatNoteRe  = regexp.MustCompile(`(?i)^[` + wsU + `]*[(（]?[` + wsU + `]*[x×][` + wsU + `]*\p{Nd}+[` + wsU + `]*[)）]?[` + wsU + `]*$`)
	annotationRe  = regexp.MustCompile(`\(([^)]*)\)|（([^）]*)）`)
	beatRe        = regexp.MustCompile(`[-－>]`)
	mbTrimRe      = regexp.MustCompile(`^[` + wsU + `　]+|[` + wsU + `　]+$`)
	commentNames  = []string{"c", "comment", "ci", "comment_italic", "cb", "comment_box"}
	phpTrimCutset = " \t\n\r\x00\x0b"
)

// Block は表示用の 1 ブロック。Type で使うフィールドが決まる（JSON の形は MarshalJSON を参照）。
type Block struct {
	Type     string // section / blank / line / measures
	Text     *string
	Chorus   bool
	Segments []Segment
	Measures []Measure
	Note     *string
}

// Segment は歌詞行の一部。Bar が空でなければ小節線 {"bar":"|"}、そうでなければ {"chord":..,"lyric":..}。
type Segment struct {
	Bar   string
	Chord *string
	Lyric string
}

// Measure は小節行の 1 小節。左の小節線を持ち、右は行末の小節だけ持つ（折り返しても小節線が行頭に来るように）。
type Measure struct {
	Left   *string `json:"left"`
	Chords []Chord `json:"chords"`
	Right  *string `json:"right"`
	Note   *string `json:"note"`
}

// Chord は小節内のコード。Beats は 8 分音符の数で、拍の記号が無ければ nil（等分に並べる）。
// Name が nil のものは小節の頭がコードで始まらないときの空き。
type Chord struct {
	Name   *string `json:"name"`
	Beats  *int    `json:"beats"`
	Accent bool    `json:"accent"`
}

func (b Block) MarshalJSON() ([]byte, error) {
	switch b.Type {
	case "section":
		text := ""
		if b.Text != nil {
			text = *b.Text
		}
		return json.Marshal(struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}{b.Type, text})
	case "line":
		return json.Marshal(struct {
			Type     string    `json:"type"`
			Chorus   bool      `json:"chorus"`
			Segments []Segment `json:"segments"`
		}{b.Type, b.Chorus, nonNil(b.Segments)})
	case "measures":
		return json.Marshal(struct {
			Type     string    `json:"type"`
			Chorus   bool      `json:"chorus"`
			Measures []Measure `json:"measures"`
			Note     *string   `json:"note"`
			Text     *string   `json:"text"`
		}{b.Type, b.Chorus, nonNil(b.Measures), b.Note, b.Text})
	default:
		return json.Marshal(struct {
			Type string `json:"type"`
		}{b.Type})
	}
}

func (s Segment) MarshalJSON() ([]byte, error) {
	if s.Bar != "" {
		return json.Marshal(struct {
			Bar string `json:"bar"`
		}{s.Bar})
	}
	return json.Marshal(struct {
		Chord *string `json:"chord"`
		Lyric string  `json:"lyric"`
	}{s.Chord, s.Lyric})
}

func (m Measure) MarshalJSON() ([]byte, error) {
	type plain Measure
	m.Chords = nonNil(m.Chords)
	return json.Marshal(plain(m))
}

// PHP の空配列は [] になるので nil スライスを null にしない
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

type token struct {
	kind  string // chord / bar / text
	value string
}

func ptr[T any](v T) *T { return &v }

func phpTrim(s string) string  { return strings.Trim(s, phpTrimCutset) }
func phpRtrim(s string) string { return strings.TrimRight(s, phpTrimCutset) }

// mbTrim は全角スペースも落とす trim。
func mbTrim(s string) string { return mbTrimRe.ReplaceAllString(s, "") }

func withoutAnnotations(s string) string { return annotationRe.ReplaceAllString(s, "") }

// Parse は本文を表示用のブロックに変換する。
func Parse(body string) []Block {
	blocks := []Block{}
	inChorus := false

	for _, raw := range newlineRe.Split(body, -1) {
		line := phpRtrim(raw)

		if line == "" {
			// 空行が続いても段落区切りは 1 つ
			if len(blocks) > 0 && blocks[len(blocks)-1].Type != "blank" {
				blocks = append(blocks, Block{Type: "blank"})
			}
			continue
		}

		if m := directiveRe.FindStringSubmatch(phpTrim(line)); m != nil {
			name := strings.ToLower(m[1])
			value := m[2]

			switch {
			case slices.Contains(commentNames, name) && value != "":
				blocks = append(blocks, Block{Type: "section", Text: ptr(value)})
			case name == "soc" || name == "start_of_chorus":
				inChorus = true
			case name == "eoc" || name == "end_of_chorus":
				inChorus = false
			}
			continue
		}

		if m := headingRe.FindStringSubmatch(phpTrim(line)); m != nil {
			blocks = append(blocks, Block{Type: "section", Text: ptr(m[1])})
			if phpTrim(m[2]) == "" {
				continue
			}
			line = m[2]
		}

		tokens := tokenize(line)

		if b, ok := measures(tokens, inChorus); ok {
			blocks = append(blocks, b)
		} else {
			blocks = append(blocks, Block{Type: "line", Chorus: inChorus, Segments: segments(tokens)})
		}
	}

	for len(blocks) > 0 && blocks[len(blocks)-1].Type == "blank" {
		blocks = blocks[:len(blocks)-1]
	}

	return blocks
}

// Chords は本文に出てくるコードを出現順に重複なしで返す。
func Chords(body string) []string {
	chords := []string{}
	for _, m := range bracketedRe.FindAllStringSubmatch(body, -1) {
		c := phpTrim(m[1])
		if barOnlyRe.MatchString(c) || slices.Contains(chords, c) {
			continue
		}
		chords = append(chords, c)
	}
	return chords
}

type columnToken struct {
	column int
	text   string
}

// FromChordsOverLyrics は「コード行の下に歌詞行」形式のテキストを ChordPro 形式に変換する。
// コードの位置は等幅表示の桁で合わせる（全角文字は 2 桁）。
func FromChordsOverLyrics(text string) string {
	lines := newlineRe.Split(phpRtrim(text), -1)
	out := []string{}

	for i := 0; i < len(lines); i++ {
		line := phpRtrim(lines[i])
		chords := chordLine(line)

		if chords == nil {
			out = append(out, line)
			continue
		}

		if i+1 < len(lines) && phpTrim(lines[i+1]) != "" && chordLine(phpRtrim(lines[i+1])) == nil {
			out = append(out, merge(chords, phpRtrim(lines[i+1])))
			i++
		} else {
			texts := make([]string, len(chords))
			for k, c := range chords {
				texts[k] = c.text
			}
			out = append(out, strings.Join(texts, " "))
		}
	}

	return strings.Join(out, "\n")
}

// chordLine はコード（と小節線）だけの行なら桁と書き出す文字列の一覧、そうでなければ nil。
func chordLine(line string) []columnToken {
	if phpTrim(line) == "" || strings.Contains(line, "[") {
		return nil
	}

	tokens := []columnToken{}
	hasChord := false

	// 「|C |G |」のように小節線とコードがくっついていても分ける
	for _, loc := range chordLineRe.FindAllStringIndex(line, -1) {
		tok := line[loc[0]:loc[1]]
		column := strWidth(line[:loc[0]])

		// 「D----」の伸ばし記号は捨てる
		chord := strings.TrimRight(tok, "-")

		switch {
		case barOnlyRe.MatchString(tok):
			tokens = append(tokens, columnToken{column, tok})
		case chordTokenRe.MatchString(chord):
			tokens = append(tokens, columnToken{column, "[" + chord + "]"})
			hasChord = true
		case chord != "":
			// コードでも伸ばし記号でもない語があれば歌詞行
			return nil
		}
	}

	if !hasChord {
		return nil
	}
	return tokens
}

func merge(chords []columnToken, lyric string) string {
	var b strings.Builder
	w, k := 0, 0

	for _, r := range lyric {
		rw := runeWidth(r)
		// 全角文字の 2 桁目に掛かったコードもその文字の頭に置く
		for k < len(chords) && chords[k].column < w+rw {
			b.WriteString(chords[k].text)
			k++
		}
		b.WriteRune(r)
		w += rw
	}

	for ; k < len(chords); k++ {
		b.WriteString(chords[k].text)
	}

	return b.String()
}

// runeWidth は PHP の mb_strwidth と同じく East Asian Width が W/F の文字を 2 桁とする。
func runeWidth(r rune) int {
	switch width.LookupRune(r).Kind() {
	case width.EastAsianWide, width.EastAsianFullwidth:
		return 2
	}
	return 1
}

func strWidth(s string) int {
	n := 0
	for _, r := range s {
		n += runeWidth(r)
	}
	return n
}

// tokenize は行をコード・小節線・文字に分ける。
func tokenize(line string) []token {
	var parts []string
	pos := 0
	for _, loc := range tokenSplitRe.FindAllStringIndex(line, -1) {
		if loc[0] > pos {
			parts = append(parts, line[pos:loc[0]])
		}
		if loc[1] > loc[0] {
			parts = append(parts, line[loc[0]:loc[1]])
		}
		pos = loc[1]
	}
	if pos < len(line) {
		parts = append(parts, line[pos:])
	}

	tokens := make([]token, 0, len(parts))
	for _, part := range parts {
		switch {
		case bracketBarRe.MatchString(part):
			tokens = append(tokens, token{"bar", bracketBarRe.FindStringSubmatch(part)[1]})
		case strings.HasPrefix(part, "[") && strings.HasSuffix(part, "]"):
			tokens = append(tokens, token{"chord", phpTrim(substrInner(part))})
		case barOnlyRe.MatchString(part):
			tokens = append(tokens, token{"bar", part})
		default:
			tokens = append(tokens, token{"text", part})
		}
	}
	return tokens
}

// substrInner は substr($part, 1, -1)。"[" 1 文字だけのときは空文字。
func substrInner(s string) string {
	if len(s) < 2 {
		return ""
	}
	return s[1 : len(s)-1]
}

type item struct {
	isBar  bool
	bar    string
	chords []chordWork
	notes  []string
}

type chordWork struct {
	name   *string
	beats  int
	accent bool
}

// measures はコードと小節線だけの行（イントロ・間奏など）を小節単位にまとめる。該当しなければ ok=false。
// 最後の小節線より後ろの文字は、繰り返し回数（x2）なら note、それ以外は text（歌詞・注記）にする。
func measures(tokens []token, chorus bool) (Block, bool) {
	lastBar := -1
	for i := len(tokens) - 1; i >= 0; i-- {
		if tokens[i].kind == "bar" {
			lastBar = i
			break
		}
	}
	if lastBar < 0 {
		return Block{}, false
	}

	var note, text *string
	tail := tokens[lastBar+1:]

	if len(tail) > 0 && !slices.ContainsFunc(tail, func(t token) bool { return t.kind == "chord" }) {
		var sb strings.Builder
		for _, t := range tail {
			sb.WriteString(t.value)
		}
		trailing := sb.String()

		if repeatNoteRe.MatchString(trailing) {
			note = ptr(phpTrim(trailing))
			tokens = tokens[:lastBar+1]
		} else if !rhythmRe.MatchString(withoutAnnotations(trailing)) {
			text = ptr(mbTrim(trailing))
			tokens = tokens[:lastBar+1]
		}
	}

	var items []item
	var current *item

	for _, t := range tokens {
		switch t.kind {
		case "bar":
			if current != nil {
				items = append(items, *current)
			} else if len(items) > 0 && items[len(items)-1].isBar {
				// 「| |」はコードの無い小節（前のコードのまま）
				items = append(items, item{})
			}
			items = append(items, item{isBar: true, bar: t.value})
			current = nil
			continue
		case "chord":
			if t.value != "" {
				if current == nil {
					current = &item{}
				}
				current.chords = append(current.chords, chordWork{name: ptr(t.value)})
			}
			continue
		}

		rhythm := withoutAnnotations(t.value)
		if !rhythmRe.MatchString(rhythm) {
			return Block{}, false
		}

		var notes []string
		for _, m := range annotationRe.FindAllStringSubmatch(t.value, -1) {
			// PHP の array_filter に合わせて "0" も落とす
			if n := phpTrim(m[1] + m[2]); n != "" && n != "0" {
				notes = append(notes, n)
			}
		}
		beats := len(beatRe.FindAllStringIndex(rhythm, -1))

		if beats == 0 && len(notes) == 0 {
			continue
		}

		if current == nil {
			current = &item{}
		}
		current.notes = append(current.notes, notes...)

		if len(current.chords) == 0 {
			// 小節の頭がコードで始まらない（前のコードが続く）部分
			current.chords = append(current.chords, chordWork{beats: beats})
		} else {
			last := &current.chords[len(current.chords)-1]
			if last.beats == 0 && strings.HasPrefix(mbTrim(rhythm), ">") {
				last.accent = true
			}
			last.beats += beats
		}
	}

	if current != nil {
		items = append(items, *current)
	}

	ms := []Measure{}
	var left *string

	for _, it := range items {
		if it.isBar {
			left = ptr(it.bar)
			continue
		}

		total := 0
		for _, c := range it.chords {
			total += c.beats
		}

		chords := []Chord{}
		named := false
		for _, c := range it.chords {
			// 拍の記号が無い小節は等分。有る小節で記号の付かないコードは 1 つ分とみなす
			var beats *int
			if total != 0 {
				beats = ptr(max(1, c.beats))
			}
			chords = append(chords, Chord{Name: c.name, Beats: beats, Accent: c.accent})
			if c.name != nil && *c.name != "0" {
				named = true
			}
		}

		// 拍の記号だけの小節（|---- ----|）はコードの無い小節と同じ
		if !named {
			chords = []Chord{}
		}

		var mnote *string
		if len(it.notes) > 0 {
			mnote = ptr(strings.Join(it.notes, " "))
		}

		ms = append(ms, Measure{Left: left, Chords: chords, Note: mnote})
		left = nil
	}

	if left != nil && len(ms) > 0 {
		ms[len(ms)-1].Right = left
	}

	return Block{Type: "measures", Chorus: chorus, Measures: ms, Note: note, Text: text}, true
}

func segments(tokens []token) []Segment {
	segs := []Segment{}
	open := -1 // 歌詞を受け付けている最後のセグメント

	for _, t := range tokens {
		switch {
		case t.kind == "bar":
			segs = append(segs, Segment{Bar: t.value})
			open = -1
		case t.kind == "chord":
			var chord *string
			if t.value != "" {
				chord = ptr(t.value)
			}
			segs = append(segs, Segment{Chord: chord})
			open = len(segs) - 1
		case open >= 0:
			segs[open].Lyric += t.value
		default:
			segs = append(segs, Segment{Lyric: t.value})
			open = len(segs) - 1
		}
	}

	return segs
}
