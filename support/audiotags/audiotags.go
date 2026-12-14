// Package audiotags は音声ファイルのタグから曲名・アーティスト名を読む（アップロード直後の重複確認用）。
// 解析サーバーを待たずに読む。タグが無ければファイル名を曲名にする。
package audiotags

import (
	"os"
	"regexp"
	"strings"

	"github.com/dhowden/tag"
)

type Tags struct {
	Title  string  `json:"title"`
	Artist *string `json:"artist"`
}

var trackNumberRe = regexp.MustCompile(`^\p{Nd}{1,3}[\t\n\v\f\r\p{Z}._-]+`)

// Read はタグを読む。タグが読めない（音声でない・タグが無い）ときはエラーにせずファイル名から曲名を作る。
// エラーはファイル自体を開けないときだけ返す。
func Read(path, originalName string) (Tags, error) {
	f, err := os.Open(path)
	if err != nil {
		return Tags{}, err
	}
	defer f.Close()

	var title, artist string
	if m, err := tag.ReadFrom(f); err == nil {
		title = phpTrim(m.Title())
		artist = phpTrim(m.Artist())
		if artist == "" {
			artist = phpTrim(m.AlbumArtist())
		}
	}

	tags := Tags{Title: title}
	if title == "" {
		tags.Title = TitleFromFileName(originalName)
	}
	if artist != "" {
		tags.Artist = &artist
	}
	return tags, nil
}

// TitleFromFileName は「10 いとしのエリー.m4a」のような先頭のトラック番号と拡張子を除く。
func TitleFromFileName(name string) string {
	base := phpTrim(fileName(name))
	title := phpTrim(trackNumberRe.ReplaceAllString(base, ""))
	if title == "" {
		return base
	}
	return title
}

// fileName は PHP の pathinfo($name, PATHINFO_FILENAME)。
func fileName(name string) string {
	name = strings.TrimRight(name, "/")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	if i := strings.LastIndex(name, "."); i >= 0 {
		name = name[:i]
	}
	return name
}

func phpTrim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0b") }
