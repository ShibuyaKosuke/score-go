package audiotags

import (
	"encoding/json"
	"testing"
)

func TestRead(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		originalName string
		want         string
	}{
		{"reads title and artist from mp3 tags", "testdata/tagged.mp3", "x.mp3", `{"title":"いとしのエリー","artist":"サザンオールスターズ"}`},
		{"reads title and artist from m4a tags", "testdata/tagged.m4a", "y.m4a", `{"title":"WOMAN","artist":"アン・ルイス"}`},
		{"falls back to file name without track number", "audiotags_test.go", "03 夏をあきらめて.m4a", `{"title":"夏をあきらめて","artist":null}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags, err := Read(tt.path, tt.originalName)
			if err != nil {
				t.Fatal(err)
			}
			got, _ := json.Marshal(tags)
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestReadMissingFile(t *testing.T) {
	if _, err := Read("testdata/missing.mp3", "x.mp3"); err == nil {
		t.Error("expected an error for a missing file")
	}
}

func TestTitleFromFileName(t *testing.T) {
	tests := []struct{ name, want string }{
		{"1. WOMAN.mp3", "WOMAN"},
		{"1999.mp3", "1999"},
		{"12 .mp3", "12"},
		{"03 夏をあきらめて.m4a", "夏をあきらめて"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TitleFromFileName(tt.name); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
