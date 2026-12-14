// Package rules は日本語のメッセージを付けた検証ルール。フレームワーク既定の英語メッセージを出さないため...
package rules

import (
	"fmt"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func Required(label string) validation.Rule {
	return rule.Required.Message(label + "を入力してください。")
}

func Max(n int, label string) validation.Rule {
	return rule.Max(n).Message(fmt.Sprintf("%sは%d文字以内で入力してください。", label, n))
}

func Between(lo, hi int, label string) validation.Rule {
	return rule.Between(lo, hi).Message(fmt.Sprintf("%sは%dから%dの間で指定してください。", label, lo, hi))
}

func In(label string, values ...string) validation.Rule {
	return rule.In(values...).Message(label + "の値が正しくありません。")
}
