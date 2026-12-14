"""音声ファイルからコード譜のたたき台を作る（試作）。

使い方: python analyze.py <音声ファイル> [--json]

1. 拍と小節の頭   : madmom の RNN + DBN（3/4・4/4 拍子）
2. コード         : --chords chordino（既定）… Chordino（NNLS Chroma の Vamp プラグイン。7th・sus4・分数コードまで出る）
                                              小節の頭のずれを直し、4 拍子は 2 拍単位にまとめて揺れを抑える
                    --chords madmom         … madmom の CNN + CRF（メジャー / マイナーのみ）
                                              ＋ librosa のクロマで 7th・分数コードを補う（試作の簡易判定）
4. キー           : madmom の CNN
5. 拍ごとにコードを量子化して小節にまとめ、サイトの本文形式（| [C] | [G] |）で出す
"""
import argparse
import json
import os
import re
import sys
from pathlib import Path

import librosa
import numpy as np
from madmom.features.chords import CNNChordFeatureProcessor, CRFChordRecognitionProcessor
from madmom.features.downbeats import DBNDownBeatTrackingProcessor, RNNDownBeatProcessor
from madmom.features.key import CNNKeyRecognitionProcessor, key_prediction_to_label

SHARP = ['C', 'C#', 'D', 'D#', 'E', 'F', 'F#', 'G', 'G#', 'A', 'A#', 'B']
FLAT = ['C', 'Db', 'D', 'Eb', 'E', 'F', 'Gb', 'G', 'Ab', 'A', 'Bb', 'B']
FLAT_KEYS = {'F', 'Bb', 'Eb', 'Ab', 'Db', 'Dm', 'Gm', 'Cm', 'Fm', 'Bbm', 'Ebm'}
NOTE = {n: i for i, n in enumerate(SHARP)} | {n: i for i, n in enumerate(FLAT)}

# 7th の判定: クロマと和音テンプレートの相関が「三和音」より大きく下がらなければ 7th とみなす。
# 合成音源で 7th 有り -0.03〜-0.06 / 無し -0.09 以下だったので間を取る。
# maj7 は 7th 無しでも -0.03 まで来る例があったため控えめにする（合成音源での調整値。実音源で要再調整）
SEVENTH_MARGIN = -0.075
MAJ7_MARGIN = -0.02
BASS_RATIO = 1.4  # 低音域で構成音がルートの何倍強ければ分数コードとみなすか

TEMPLATES = {'': [0, 4, 7], '7': [0, 4, 7, 10], 'maj7': [0, 4, 7, 11], 'm': [0, 3, 7], 'm7': [0, 3, 7, 10]}


def detect_beats(path):
    act = RNNDownBeatProcessor()(path)
    beats = DBNDownBeatTrackingProcessor(beats_per_bar=[3, 4], fps=100)(act)
    return beats[:, 0], beats[:, 1].astype(int)


def detect_chords(path):
    segments = CRFChordRecognitionProcessor()(CNNChordFeatureProcessor()(path))
    out = []
    for start, end, label in segments:
        if label == 'N':
            out.append((start, end, None))
        else:
            root, quality = label.split(':')
            out.append((start, end, (NOTE[root], 'm' if quality == 'min' else '')))
    return out


# ビルドした nnls-chroma.dylib / .so を置く場所
os.environ.setdefault('VAMP_PATH', str(Path(__file__).resolve().parent / 'vamp'))

# sus4・7sus4 を足したコード辞書（chord.dict）の置き場所。VAMP_PATH に加えたときだけ Chordino が読む
CHORD_DICT_DIR = str(Path(__file__).resolve().parent)
# 追加辞書でだけ出るコードと、既定の辞書でその所に出ていてよいコードの種類（マイナーは置き換えない）
COLORED = {'sus4': ('', '7'), '7sus4': ('', '7')}

CHORD_LABEL = re.compile(r'^([A-G][#b]?)([^/]*)(?:/([A-G][#b]?))?$')


def run_chordino(y, sr, extended):
    """Chordino のコード列（開始時刻のみ出るので、次の開始を終了とする）。extended なら chord.dict を使う。"""
    import vamp

    base = os.environ['VAMP_PATH']
    if extended:
        os.environ['VAMP_PATH'] = base + os.pathsep + CHORD_DICT_DIR
    try:
        events = vamp.collect(y, sr, 'nnls-chroma:chordino')['list']
    finally:
        os.environ['VAMP_PATH'] = base
    duration = len(y) / sr
    out = []
    for k, ev in enumerate(events):
        start = float(ev['timestamp'])
        end = float(events[k + 1]['timestamp']) if k + 1 < len(events) else duration
        m = CHORD_LABEL.match(ev['label'])
        if not m:
            out.append((start, end, None))
            continue
        root, quality, bass = m.groups()
        out.append((start, end, (NOTE[root], quality, NOTE[bass] if bass else None)))
    return out


def detect_chords_chordino(path):
    """sus4・7sus4 まで出るコード列。

    追加辞書だけで走らせると、メロディの 4 度に引っ張られて Am7 → Esus4 のように
    ルートごと別のコードになる誤りや、区切りのずれで関係ないコードまで変わる（Em7 → G6 等）ことが実曲で多く出た。
    そこで既定の辞書の結果を土台にし、sus4 は元の和音の色付けとみなせる所だけ差し替える（keep_colored_chords）。
    """
    y, sr = librosa.load(path, sr=44100, mono=True)
    return keep_colored_chords(run_chordino(y, sr, extended=False), run_chordino(y, sr, extended=True))


def is_minor(quality):
    return quality.startswith('m') and not quality.startswith('maj')


def keep_colored_chords(plain, extended):
    """plain のコード列のうち、extended で sus4・7sus4 が出た区間だけ差し替える。

    差し替えるのは、plain の同じ区間のコードとルートかベースが同じで（D7 → D7sus4、D/A → Asus4 等）、
    種類が COLORED の組み合わせに合うときだけ。
    マイナーは置き換えない。短 3 度がはっきり聞こえている所で、実曲（譜面に sus4 の無い曲）の
    Dm7 → D7sus4 のような誤りがこれだった。
    """
    accepted = []
    for start, end, chord in extended:
        if chord is None or chord[1] not in COLORED:
            continue
        base = label_at(plain, start, end)
        if base is None or chord[0] not in (base[0], base[2]):
            continue
        if base[1] not in COLORED[chord[1]]:
            continue
        accepted.append((start, end, chord))

    out = []
    for start, end, chord in plain:
        cur = start
        for a_start, a_end, _ in accepted:
            if a_end <= cur or a_start >= end:
                continue
            if a_start > cur:
                out.append((cur, a_start, chord))
            cur = max(cur, a_end)
        if cur < end:
            out.append((cur, end, chord))
    return sorted(out + accepted, key=lambda segment: segment[0])


def detect_key(path):
    label = key_prediction_to_label(CNNKeyRecognitionProcessor()(path))  # 'A minor' など
    root, mode = label.split()
    return root + ('m' if mode == 'minor' else '')


def chroma_features(path):
    y, sr = librosa.load(path, sr=22050, mono=True)
    y_harm = librosa.effects.harmonic(y)
    hop = 512
    chroma = librosa.feature.chroma_cqt(y=y_harm, sr=sr, hop_length=hop)
    # ベース用: C1〜B3 付近だけの CQT をピッチクラスに畳む
    cqt = np.abs(librosa.cqt(y_harm, sr=sr, hop_length=hop, fmin=librosa.note_to_hz('C1'), n_bins=36))
    bass = cqt.reshape(3, 12, -1).sum(axis=0)
    # 2 つの CQT でフレーム数が 1 つずれることがあるので揃える
    n = min(chroma.shape[1], bass.shape[1])
    chroma, bass = chroma[:, :n], bass[:, :n]
    times = librosa.frames_to_time(np.arange(chroma.shape[1]), sr=sr, hop_length=hop)
    return times, chroma, bass


def mean_over(times, feat, start, end):
    mask = (times >= start) & (times < end)
    return feat[:, mask].mean(axis=1) if mask.any() else None


def refine(chord, c, b):
    """メジャー / マイナーに 7th と分数コードを足す。c=クロマ平均, b=ベース平均。"""
    root, quality = chord
    third = 3 if quality == 'm' else 4
    tones = [root, (root + third) % 12, (root + 7) % 12]
    name = quality

    def fit(q):
        v = np.roll(c, -root)
        v = v - v.mean()
        t = np.zeros(12)
        t[TEMPLATES[q]] = 1
        t = t - t.mean()
        return float(v @ t / (np.linalg.norm(v) * np.linalg.norm(t) + 1e-9))

    triad = fit(quality)
    if quality == 'm':
        if fit('m7') - triad > SEVENTH_MARGIN:
            name = 'm7'
    elif fit('7') - triad > SEVENTH_MARGIN and fit('7') >= fit('maj7'):
        name = '7'
    elif fit('maj7') - triad > MAJ7_MARGIN:
        name = 'maj7'

    bass_pc = None
    if b is not None and b.sum() > 0:
        candidates = tones[1:] + ([(root + 10) % 12] if name in ('7', 'm7') else [])
        strongest = max(candidates, key=lambda t: b[t])
        if b[strongest] > BASS_RATIO * b[root]:
            bass_pc = strongest

    return root, name, bass_pc


def fix_relative_key(key, chords):
    """長調と平行短調の取り違えを、最初と最後のコードで補正する（Am の曲を C と出す等）。"""
    if not chords or key.endswith('m'):
        return key
    relative = (NOTE[key] + 9) % 12
    is_tonic = lambda chord: chord[0] == relative and chord[1] in ('m', 'm7')  # noqa: E731
    if is_tonic(chords[0]) and is_tonic(chords[-1]):
        return spell(relative, FLAT[relative] + 'm' in FLAT_KEYS) + 'm'
    return key


def spell(pc, flat):
    return (FLAT if flat else SHARP)[pc % 12]


def chord_name(chord, flat):
    if chord is None:
        return 'N'
    root, quality, bass = chord
    name = spell(root, flat) + quality
    return name + ('/' + spell(bass, flat) if bass is not None else '')


def label_at(segments, start, end):
    """区間と一番長く重なるセグメントのコード。"""
    best, best_len = None, 0
    for s, e, chord in segments:
        overlap = min(end, e) - max(start, s)
        if overlap > best_len:
            best, best_len = chord, overlap
    return best


class NoChordsError(Exception):
    """拍もコードも取れなかった（無音・短すぎる等）。"""


def analyze(path, chords='chordino'):
    beat_times, beat_pos = detect_beats(path)
    if len(beat_times) < 2:
        raise NoChordsError('拍を検出できませんでした。')
    key = detect_key(path)

    period = float(np.median(np.diff(beat_times))) if len(beat_times) > 1 else 0.5
    ends = np.append(beat_times[1:], beat_times[-1] + period)

    if chords == 'chordino':
        segments = detect_chords_chordino(path)
        beats = [label_at(segments, s, e) for s, e in zip(beat_times, ends)]
        beat_pos = fix_bar_phase(beat_pos, beats)
        beats = merge_same_chord_in_bar(beat_pos, half_bar_chords(segments, beat_times, beat_pos, ends))
    else:
        beats = madmom_chords_per_beat(path, beat_times, ends)

    key = fix_relative_key(key, [c for c in beats if c is not None])
    flat = key in FLAT_KEYS

    beat_list = [
        {'time': round(float(t), 3), 'pos': int(p), 'chord': chord_name(c, flat)}
        for t, p, c in zip(beat_times, beat_pos, beats)
    ]

    body = to_chordpro(beat_list)
    if body == '':
        raise NoChordsError('コードを検出できませんでした。')

    return {
        'key': key,
        'bpm': round(60 / period),
        'beats_per_bar': int(max(beat_pos)),
        'beats': beat_list,
        'body': body,
    }


def fix_bar_phase(beat_pos, chords):
    """小節の頭の検出が半小節などずれているのを、コードが変わる拍の位置で直す。

    コードはふつう小節の頭で変わる。ルートが変わる回数が一番多い拍が 1 拍目の 2 倍以上あれば、
    その拍を小節の頭とみなす（実曲でコードの変化が 3 拍目に 100 回・1 拍目に 16 回と出た例があった）。
    """
    per_bar = int(max(beat_pos))
    counts = [0] * (per_bar + 1)
    for k in range(1, len(chords)):
        if chords[k] is not None and (chords[k - 1] is None or chords[k][0] != chords[k - 1][0]):
            counts[int(beat_pos[k])] += 1
    head = max(range(1, per_bar + 1), key=lambda p: counts[p])
    if head == 1 or counts[head] < 2 * max(counts[1], 1):
        return beat_pos
    return np.array([(int(p) - head) % per_bar + 1 for p in beat_pos])


def half_bar_chords(segments, beat_times, beat_pos, ends):
    """4 拍子はコードの変わり目を 1・3 拍目に限り、2 拍ずつ一番長く鳴っているコードにする。

    拍ごとに決めると、経過音やメロディに引っ張られた 1 拍だけのコードが混ざって譜面が揺れるため。
    3 拍子は確かめた音源が無いので拍ごとのまま。
    """
    if int(max(beat_pos)) != 4:
        return [label_at(segments, s, e) for s, e in zip(beat_times, ends)]
    out, i = [], 0
    while i < len(beat_times):
        j = i + 1
        while j < len(beat_times) and beat_pos[j] not in (1, 3):
            j += 1
        out += [label_at(segments, beat_times[i], ends[j - 1])] * (j - i)
        i = j
    return out


def merge_same_chord_in_bar(beat_pos, chords):
    """1 小節の中の同じルート・同じ長短の表記ゆれ（Dm7 と Dm 等）を、小節内で長く鳴っている方にそろえる。

    sus4 は別扱い。Dsus4 → D のように小節内で解決する動きは表記ゆれではないため。
    """
    def family(c):
        if c is None:
            return None
        if 'sus' in c[1]:
            return c[0], 'sus'
        return c[0], 'm' if is_minor(c[1]) else ''

    out, i = list(chords), 0
    while i < len(out):
        j = i + 1
        while j < len(out) and beat_pos[j] != 1:
            j += 1
        bar = out[i:j]
        for f in {family(c) for c in bar if c is not None}:
            members = [c for c in bar if family(c) == f]
            if len(set(members)) > 1:
                longest = max(dict.fromkeys(members), key=members.count)
                out[i:j] = [longest if family(c) == f else c for c in out[i:j]]
        i = j
    return out


def madmom_chords_per_beat(path, beat_times, ends):
    segments = detect_chords(path)
    times, chroma, bass = chroma_features(path)

    # 同じコードが続く区間ごとに 7th・ベースを判定する（1 拍ずつだと揺れるため）
    raw = [label_at(segments, s, e) for s, e in zip(beat_times, ends)]
    beats = [None] * len(raw)
    i = 0
    while i < len(raw):
        j = i
        while j + 1 < len(raw) and raw[j + 1] == raw[i]:
            j += 1
        if raw[i] is not None:
            c = mean_over(times, chroma, beat_times[i], ends[j])
            b = mean_over(times, bass, beat_times[i], ends[j])
            refined = refine(raw[i], c, b) if c is not None else (*raw[i], None)
            beats[i:j + 1] = [refined] * (j - i + 1)
        i = j + 1
    return beats


def split_bars(beats):
    """拍ごとの結果を小節（拍のリスト）にまとめ、先頭・末尾の無音小節を落とす。"""
    bars, current = [], []
    for b in beats:
        if b['pos'] == 1 and current:
            bars.append(current)
            current = []
        current.append(b)
    if current:
        bars.append(current)

    silent = lambda bar: all(b['chord'] == 'N' for b in bar)
    while bars and silent(bars[0]):
        bars.pop(0)
    while bars and silent(bars[-1]):
        bars.pop()

    # Chordino は無音から最初のコードへの切り替わりを 0.5 秒ほど早く出す。
    # 先頭小節の半分以上が無音で、残りが次の小節の頭と同じコードなら検出のずれとみなして落とす
    if len(bars) > 1:
        head = [b['chord'] for b in bars[0]]
        chords = [c for c in head if c != 'N']
        if head.count('N') * 2 >= len(head) and set(chords) == {bars[1][0]['chord']}:
            bars.pop(0)

    return bars


def bar_cell(bar):
    """1 小節ぶんのコード（同じコードの連続はまとめる）を本文の書き方にする。"""
    chords = [b['chord'] for b in bar]
    runs = [c for k, c in enumerate(chords) if k == 0 or chords[k - 1] != c]
    return ' '.join(f'[{"N.C." if c == "N" else c}]' for c in runs)


def measure_lines(bars, bars_per_line=4):
    cells = [bar_cell(bar) for bar in bars]
    return ['| ' + ' | '.join(cells[k:k + bars_per_line]) + ' |' for k in range(0, len(cells), bars_per_line)]


def to_chordpro(beats, bars_per_line=4):
    """拍ごとのコードを小節にまとめ、サイトの本文形式にする。"""
    return '\n'.join(measure_lines(split_bars(beats), bars_per_line))


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('path')
    parser.add_argument('--json', action='store_true')
    parser.add_argument('--chords', choices=['chordino', 'madmom'], default='chordino')
    parser.add_argument('--lyrics', action='store_true', help='歌詞も起こしてコードと合わせる（faster-whisper）')
    args = parser.parse_args()

    result = analyze(args.path, args.chords)
    if args.lyrics:
        from lyrics import transcribe, with_lyrics
        result['lines'] = transcribe(args.path)
        result['body'] = with_lyrics(result['beats'], result['lines'])
    if args.json:
        json.dump(result, sys.stdout, ensure_ascii=False, indent=1)
    else:
        print(f"キー: {result['key']}  BPM: {result['bpm']}  {result['beats_per_bar']}拍子")
        print(result['body'])


if __name__ == '__main__':
    main()
