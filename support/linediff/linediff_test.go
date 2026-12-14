package linediff

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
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

func summary(rows []Row) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Type + ":" + r.Line
	}
	return out
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name     string
		old, new string
		want     string
	}{
		{
			"marks changed lines as removed then added",
			"{c:A}\n[C]あい\n[G]うえ\n[F]お", "{c:A}\n[C]あい\n[G7]うえ\n[F]お\n[C]か",
			`[
				{"type":"same","line":"{c:A}"},
				{"type":"same","line":"[C]あい"},
				{"type":"removed","line":"[G]うえ"},
				{"type":"added","line":"[G7]うえ"},
				{"type":"same","line":"[F]お"},
				{"type":"added","line":"[C]か"}
			]`,
		},
		{"both empty", "", "", `[]`},
		{"added to empty", "", "a", `[{"type":"added","line":"a"}]`},
		{"removed to empty", "a", "", `[{"type":"removed","line":"a"}]`},
		{"line endings are normalized", "a\r\nb", "a\nb", `[{"type":"same","line":"a"},{"type":"same","line":"b"}]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertJSON(t, tt.want, Compare(tt.old, tt.new))
		})
	}
}

func TestCompareKeepsCommonLinesInTheMiddle(t *testing.T) {
	got := summary(Compare("a\nb\nc\nd\ne", "x\nb\nd\ny\ne"))
	want := []string{"removed:a", "added:x", "same:b", "removed:c", "same:d", "added:y", "same:e"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCollapseKeepsContextAroundChanges(t *testing.T) {
	var nums []string
	for i := 1; i <= 20; i++ {
		nums = append(nums, strconv.Itoa(i))
	}
	old := strings.Join(nums, "\n")
	rows := Collapse(Compare(old, strings.Replace(old, "\n10\n", "\n10x\n", 1)), 2)

	if len(rows) != 8 {
		t.Fatalf("got %d rows, want 8", len(rows))
	}
	assertJSON(t, `{"type":"skipped","lines":["1","2","3","4","5","6","7"]}`, rows[0])
	want := []string{"same:8", "same:9", "removed:10", "added:10x", "same:11", "same:12"}
	if got := summary(rows[1:7]); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	assertJSON(t, `{"type":"skipped","lines":["13","14","15","16","17","18","19","20"]}`, rows[7])
}

func TestCollapseWithoutChanges(t *testing.T) {
	tests := []struct {
		name string
		diff []Row
		want string
	}{
		{"one skipped block", Compare("a\nb", "a\nb"), `[{"type":"skipped","lines":["a","b"]}]`},
		{"empty diff", []Row{}, `[]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertJSON(t, tt.want, Collapse(tt.diff, 3))
		})
	}
}
