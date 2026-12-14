"""解析結果を既存のコード譜（時刻なし）と比べる。

使い方: python compare_chart.py <analyze.py --json の出力> <コード譜テキスト>

コード譜は [C] 形式のコードが並んだテキスト（ChordWiki の本文など）。
時刻が無いので、同じコードの連続をまとめた「進行の並び」同士を編集距離で整列させ、
正解側のコードがいくつ一致したか（再現率）と、解析側のうち正しかった割合（適合率）を出す。カポ等で調が違う場合に備えて 12 通りの移調を試す。

  root   … ルート音
  majmin … メジャー / マイナー（7th・9th・sus 等は三和音に丸める）
  full   … 表記まで一致（M7/maj7 等の表記ゆれ・ベース音は無視）
"""
import json
import re
import sys

NOTE = {'C': 0, 'C#': 1, 'Db': 1, 'D': 2, 'D#': 3, 'Eb': 3, 'E': 4, 'F': 5, 'F#': 6, 'Gb': 6,
        'G': 7, 'G#': 8, 'Ab': 8, 'A': 9, 'A#': 10, 'Bb': 10, 'B': 11}
CHORD = re.compile(r'^([A-G][#b]?)([^/]*)(?:/([A-G][#b]?))?$')
ALIASES = [(r'^(M7|△7|Maj7)$', 'maj7'), (r'^(min|-)$', 'm'), (r'^(m7-5|m7\(b5\))$', 'm7b5')]


def parse(name):
    m = CHORD.match(name.strip())
    if not m:
        return None
    root, quality, _ = m.groups()
    for pat, to in ALIASES:
        if re.match(pat, quality):
            quality = to
    return NOTE[root], quality


def majmin(q):
    return 'm' if re.match(r'^m(?!aj)', q) else ''


def collapse(chords):
    return [c for k, c in enumerate(chords) if k == 0 or chords[k - 1] != c]


def align(ref, hyp, same):
    """編集距離の整列で、ref の要素のうち hyp と対応して一致したものの数。"""
    n, m = len(ref), len(hyp)
    dp = [[0] * (m + 1) for _ in range(n + 1)]
    for i in range(1, n + 1):
        for j in range(1, m + 1):
            dp[i][j] = max(dp[i - 1][j], dp[i][j - 1], dp[i - 1][j - 1] + (1 if same(ref[i - 1], hyp[j - 1]) else 0))
    return dp[n][m]


def main(result_path, chart_path):
    result = json.load(open(result_path))
    text = open(chart_path).read()
    ref = collapse([c for c in (parse(x) for x in re.findall(r'\[([^\]]+)\]', text)) if c])
    hyp = collapse([c for c in (parse(b['chord']) for b in result['beats']) if c])

    rules = {
        'root': lambda a, b: a[0] == b[0],
        'majmin': lambda a, b: a[0] == b[0] and majmin(a[1]) == majmin(b[1]),
        'full': lambda a, b: a == b,
    }
    best = max(range(12), key=lambda s: align(ref, [((r + s) % 12, q) for r, q in hyp], rules['root']))
    shifted = [((r + best) % 12, q) for r, q in hyp]

    print(f"解析: キー {result['key']}  BPM {result['bpm']}  {result['beats_per_bar']}拍子  コード変化 {len(hyp)} 回")
    print(f"譜面: コード変化 {len(ref)} 回" + (f"（解析結果を {best} 半音ずらすと最も合う）" if best else ''))
    print('          譜面のうち当たり  解析のうち正しい')
    for name, rule in rules.items():
        hit = align(ref, shifted, rule)
        print(f"  {name:6s}  {hit / len(ref):>14.0%}  {hit / len(hyp):>14.0%}")


if __name__ == '__main__':
    main(*sys.argv[1:3])
