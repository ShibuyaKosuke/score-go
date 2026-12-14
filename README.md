# Score（Laravel for Go 版）— コード譜共有サイト

ギター・ピアノ向けのコード譜を投稿・閲覧するサイト「Songbook on Stage」を、PHP 版（`~/PhpStormProjects/score`、Laravel 12 + Livewire）から
[Laravel for Go](https://go.laravel.com)（v0.3.0）+ Inertia（React 19 / TypeScript / Tailwind v4）へ作り直したもの。
データベースのスキーマ（テーブル・カラム・通知の形）は PHP 版と同じにしてあり、本番データをそのまま移せる。

## 機能（PHP 版と同じ）

- 曲の検索（曲名・アーティスト名・読み、スペース区切り AND）、人気ランキング、アーティスト一覧
- 曲ページ: 移調（±半音）、カポ変更と「簡単」カポ提案、ギターのコードダイアグラム、自動スクロール、文字サイズ
  （表示設定は本人ごとに保存。印刷はできない＝JASRAC の「印刷不可」の配信区分のため）
- 投稿・編集（他の人も編集可・同時編集の衝突検知）・削除と公開切り替え（本人のみ）、下書き、ライブプレビュー、
  「コード行＋歌詞行」形式の貼り付け変換、編集履歴・差分・前の版に戻す
- 音声（mp3・m4a など）からコード進行・キー・BPM・歌詞を自動解析して非公開の下書きを作る（ベータ。`/songs/from-audio`、`analyzer/`）。
  同じ曲がすでにあれば先に確認、失敗時の再解析、終わるとナビの🔔に通知（Reverb でその場に届く）
- お気に入り、セットリスト（並べ替え・曲ページから追加・前後の曲へ移動）、マイページ、閲覧数（セッション単位で 1 回）
- Google ログイン（メール確認済みのアカウントのみ新規登録。既存メールへの自動連携はしない）
- 管理画面（`/admin`、閲覧のみ。管理者は `db:seed users` でだけ付く）
- 検索エンジン避け（`X-Robots-Tag` と `robots.txt`）

本文の書式は PHP 版の README（ChordPro のサブセット＋ChordWiki 互換）と同じ。パーサは `support/chordpro` に Go で移植し、
PHP 版と同じ JSON を返す。移調・押さえ方の計算は PHP 版の `chords.js` をそのまま使っている（`resources/js/lib/chords.js`）。

## 構成

| 場所 | 中身 |
| --- | --- |
| `routes/` | ルート（`songs.go` が曲まわり、`web.go` が認証・設定、`channels.go` が配信チャンネル） |
| `handlers/` | リソースごとのハンドラ（Inertia のページを返す） |
| `actions/` | 版の記録・セットリストの並べ替え・音声解析の開始と下書き作成など、複数の画面やジョブから使う処理 |
| `models/` | モデルと認可（`UpdateSong` など）。`User` を JSON にすると id と name だけ（他人に見えるため）。本人用は `Me` |
| `jobs/analyze_audio.go` | 音声を解析サーバーに送り、結果を保存して下書きを作るジョブ |
| `support/` | `chordpro`（本文の解析）、`linediff`（履歴の行差分）、`audiotags`（音声のタグ読み取り） |
| `resources/js/pages/` | 画面（React）。曲ページのビューアは `songs/Show.tsx` |
| `analyzer/` | 音声解析 API（Python / FastAPI。PHP 版と同じもの） |

## 開発

Go 1.27 / Node 22 / Docker が要る。

```sh
docker compose up -d            # MySQL(3320)・Mailpit(8035)・analyzer(8093。初回ビルドは数分、約 5GB)
cp .env.example .env            # 初回のみ。APP_KEY は `go run . key:generate`
go run . migrate
go run . db:seed users          # 管理者 kosukeshibuya@gmail.com（初期パスワードは作成時に一度だけ表示）
npm install
npm run dev                     # Go サーバー(8020)・キューワーカー・Vite(5176) を一度に起動（変更で自動再起動）
```

http://localhost:8020

テスト:

```sh
go test ./...                   # 機能テスト（tests/feature。ローカルの MySQL を使う）と support のテスト
npm test                        # 移調・押さえ方の JS テスト（vp test）
npx tsc --noEmit                # 型チェック
```

## PHP 版との違い

- 画面は Livewire/Volt/Flux から Inertia + React へ。`wire:poll` は Inertia の `usePoll`、Livewire の Echo 購読は
  live prop（共有 props の `notifications` が `users.{id}` チャンネルの `NotificationCreated` で読み直される）に置き換えた。
- 音声の重複確認は、PHP 版では一時ファイルをサーバーに残して待っていたが、こちらはブラウザに残し、選ばれた分だけ送り直す。
- 1 日の解析回数は RateLimiter ではなく、直近 24 時間の解析の記録の件数で数える（記録はちょうど 1 日で消えるため同じ意味）。
- 通知は Laravel for Go に database 通知が無いので、PHP 版と同じ形の `notifications` テーブルへ直接書く（移行したデータも読める）。
- パスワード再設定・メール確認のメールはフレームワーク既定の英語のまま（日本語化は未対応）。

## 本番

PHP 版は `deploy/`（さくら VPS・songbookonstage.com）で稼働中。こちらへの切り替えは別途判断する（未実施）。
Go 版はバイナリ 1 つ（`npm run build && GOOS=linux GOARCH=amd64 go build -o app .`）と `public/`・`storage/` を置き、
サーバー本体・`./app queue:work`（解析があるので `--timeout` は 10 分超）・`./app reverb:start` を常駐させ、cron で `./app schedule:run` を回す。
