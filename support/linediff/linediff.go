// Package linediff は 2 つの本文を行単位で比べる（最長共通部分列）。版どうしの差分表示に使う。
package linediff

import (
	"encoding/json"
	"strings"
)

const (
	Same    = "same"
	Added   = "added"
	Removed = "removed"
	// Skipped は変更から離れていて畳んだ行のまとまり。
	Skipped = "skipped"
)

// Row は差分の 1 行。Skipped のときだけ Lines を持ち、JSON は {type, lines}、それ以外は {type, line}。
type Row struct {
	Type  string
	Line  string
	Lines []string
}

func (r Row) MarshalJSON() ([]byte, error) {
	if r.Type == Skipped {
		lines := r.Lines
		if lines == nil {
			lines = []string{}
		}
		return json.Marshal(struct {
			Type  string   `json:"type"`
			Lines []string `json:"lines"`
		}{r.Type, lines})
	}
	return json.Marshal(struct {
		Type string `json:"type"`
		Line string `json:"line"`
	}{r.Type, r.Line})
}

func Compare(old, new string) []Row {
	a := lines(old)
	b := lines(new)

	// 編集はたいてい一部だけなので、共通の先頭・末尾を除いてから表を作る
	head := 0
	for head < len(a) && head < len(b) && a[head] == b[head] {
		head++
	}

	tail := 0
	for tail < len(a)-head && tail < len(b)-head && a[len(a)-1-tail] == b[len(b)-1-tail] {
		tail++
	}

	result := make([]Row, 0, len(a)+len(b))
	for _, line := range a[:head] {
		result = append(result, Row{Type: Same, Line: line})
	}
	suffix := b[len(b)-tail:]
	a = a[head : len(a)-tail]
	b = b[head : len(b)-tail]
	n, m := len(a), len(b)

	// lcs[i][j] = a[i:] と b[j:] の共通部分列の長さ
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}

	// 書き換えた行は「消した行 → 足した行」の順に並べる
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && a[i] == b[j]:
			result = append(result, Row{Type: Same, Line: a[i]})
			i++
			j++
		case i < n && (j == m || lcs[i+1][j] >= lcs[i][j+1]):
			result = append(result, Row{Type: Removed, Line: a[i]})
			i++
		default:
			result = append(result, Row{Type: Added, Line: b[j]})
			j++
		}
	}

	for _, line := range suffix {
		result = append(result, Row{Type: Same, Line: line})
	}
	return result
}

// Collapse は変更した行の前後 context 行だけを残し、それより離れた変わらない行は 1 つのまとまりに畳む。
// PHP 版の既定値は 3。
func Collapse(diff []Row, context int) []Row {
	var changed []int
	for i, row := range diff {
		if row.Type != Same {
			changed = append(changed, i)
		}
	}

	result := []Row{}
	var skipped []string

	for index, row := range diff {
		near := false
		for _, c := range changed {
			if abs(c-index) <= context {
				near = true
				break
			}
		}

		if near {
			if len(skipped) > 0 {
				result = append(result, Row{Type: Skipped, Lines: skipped})
				skipped = nil
			}
			result = append(result, row)
		} else {
			skipped = append(skipped, row.Line)
		}
	}

	if len(skipped) > 0 {
		result = append(result, Row{Type: Skipped, Lines: skipped})
	}
	return result
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func lines(text string) []string {
	text = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text)
	if text == "" {
		return []string{}
	}
	return strings.Split(text, "\n")
}
