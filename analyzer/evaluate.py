"""analyze.py の結果を正解（make_test.py の .truth.json）と拍単位で比べる。

使い方: python evaluate.py [--chords=chordino|madmom] [--min-full=0.9] <音声ファイル>...   （同じ名前の .truth.json を探す）

--min-full を付けると、7th まで（full）の一致率がそれを下回る曲があれば終了コード 1 で終わる（CI 用）。

指標（正解の各拍の中央時点での一致率）:
  root   … ルート音だけ
  majmin … メジャー / マイナーまで（7th は落として比べる）
  full   … 7th まで（ベース音は見ない）
  bass   … 分数コードのベース音まで含めて完全一致
"""
import json
import sys
from pathlib import Path

from analyze import NOTE, analyze


def parse(name):
    if name in ('N', 'N.C.'):
        return None
    head, _, bass = name.partition('/')
    root = head[:2] if len(head) > 1 and head[1] in '#b' else head[:1]
    quality = head[len(root):]
    return NOTE[root], quality, NOTE[bass] if bass else NOTE[root]


def majmin(q):
    return 'm' if q.startswith('m') and not q.startswith('maj') else ''


def evaluate(path, chords='chordino'):
    truth = json.loads(Path(path).with_suffix('.truth.json').read_text())
    result = analyze(path, chords)
    beats = result['beats']
    period = 60 / truth['bpm']

    def predicted_at(t):
        chord = 'N'
        for b in beats:
            if b['time'] <= t:
                chord = b['chord']
        return parse(chord)

    score = dict(root=0, majmin=0, full=0, bass=0)
    misses = []
    for tb in truth['beats']:
        want = parse(tb['chord'])
        got = predicted_at(tb['time'] + period / 2)
        if got is None:
            misses.append((tb['time'], tb['chord'], 'N'))
            continue
        score['root'] += got[0] == want[0]
        score['majmin'] += got[0] == want[0] and majmin(got[1]) == majmin(want[1])
        score['full'] += got[:2] == want[:2]
        score['bass'] += got == want
        if got != want:
            misses.append((tb['time'], tb['chord'], [b['chord'] for b in beats if b['time'] <= tb['time'] + period / 2][-1]))

    n = len(truth['beats'])
    return {
        'name': Path(path).stem,
        'key': f"{result['key']} ({'OK' if result['key'] == truth['key'] else 'NG 正解 ' + truth['key']})",
        'bpm': f"{result['bpm']} ({'OK' if abs(result['bpm'] - truth['bpm']) <= 1 else 'NG 正解 ' + str(truth['bpm'])})",
        **{k: f'{v / n:.0%}' for k, v in score.items()},
        'misses': sorted({(t, w, g) for _, w, g in misses for t in [0]})[:8],
        'body': result['body'],
    }


if __name__ == '__main__':
    args = sys.argv[1:]
    chords = 'chordino'
    min_full = None
    while args and args[0].startswith('--'):
        name, _, value = args.pop(0).partition('=')
        if name == '--chords':
            chords = value
        elif name == '--min-full':
            min_full = float(value)
    failed = []
    for p in args:
        r = evaluate(p, chords)
        if min_full is not None and float(r['full'].rstrip('%')) / 100 < min_full:
            failed.append(f"{r['name']} {r['full']}")
        print(f"== {r['name']}  キー {r['key']}  BPM {r['bpm']}")
        print(f"   root {r['root']}  majmin {r['majmin']}  full(7th) {r['full']}  分数込み {r['bass']}")
        if r['misses']:
            print('   誤り(正解→推定):', ', '.join(f'{w}→{g}' for _, w, g in r['misses']))
        print('   ' + r['body'].replace('\n', '\n   '))
    if failed:
        print(f'7th までの一致率が {min_full:.0%} 未満: ' + ', '.join(failed))
        sys.exit(1)
