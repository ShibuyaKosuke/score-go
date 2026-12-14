"""精度確認用の合成音源（正解コード付き）を作る。

使い方: python make_test.py <出力ディレクトリ> [--hard]
各曲について <name>.wav と <name>.truth.json（拍ごとの正解コード）を書き出す。
--hard は実音源に近づけた版（和音外の音を含むメロディ・+25 セントのチューニングずれ・残響・ノイズ）を
<name>_hard.* として出す。
"""
import json
import sys
from pathlib import Path

import numpy as np
import soundfile as sf

SR = 22050
NOTE = {'C': 0, 'C#': 1, 'Db': 1, 'D': 2, 'D#': 3, 'Eb': 3, 'E': 4, 'F': 5, 'F#': 6, 'Gb': 6,
        'G': 7, 'G#': 8, 'Ab': 8, 'A': 9, 'A#': 10, 'Bb': 10, 'B': 11}
QUALITY = {'': [0, 4, 7], 'm': [0, 3, 7], '7': [0, 4, 7, 10], 'm7': [0, 3, 7, 10],
           'maj7': [0, 4, 7, 11], 'sus4': [0, 5, 7], '7sus4': [0, 5, 7, 10], 'dim': [0, 3, 6]}

# 1 小節 = 拍のリスト。"C" は 1 小節ずっと、"C G" は 2 拍ずつ
SONGS = {
    'ouhdou_c_120': dict(bpm=120, key='C', style='strum', bars=['F', 'G', 'Em', 'Am'] * 4),
    'ballad_g_72': dict(bpm=72, key='G', style='arpeggio', bars=['G', 'D/F#', 'Em', 'Bm', 'C', 'G', 'Am', 'D'] * 2),
    'minor_am_140': dict(bpm=140, key='Am', style='strum', bars=['Am', 'F', 'C', 'G', 'Am', 'F', 'G', 'Am'] * 2),
    'jazz_iiv_c_100': dict(bpm=100, key='C', style='comp', bars=['Dm7 G7', 'Cmaj7', 'Am7 D7', 'Dm7 G7', 'Em7 A7', 'Dm7 G7', 'Cmaj7', 'Cmaj7'] * 2),
    'fast_changes_e_128': dict(bpm=128, key='E', style='strum', bars=['E B', 'C#m A', 'E B', 'A B'] * 4),
    'sus_d_96': dict(bpm=96, key='D', style='strum', bars=['D', 'Dsus4 D', 'G', 'A7sus4 A7', 'Bm', 'G', 'Asus4 A', 'D'] * 2),
}


def parse(chord):
    name, _, bass = chord.partition('/')
    root = name[:2] if len(name) > 1 and name[1] in '#b' else name[:1]
    quality = name[len(root):]
    return NOTE[root], quality, NOTE[bass] if bass else None


TUNING = 1.0  # --hard で +25 セント


def midi_hz(m):
    return 440.0 * TUNING * 2 ** ((m - 69) / 12)


def tone(freq, dur, amp=0.2, decay=3.0, harmonics=(1, 0.5, 0.33, 0.25, 0.15)):
    t = np.arange(int(dur * SR)) / SR
    wave = sum(a * np.sin(2 * np.pi * freq * (i + 1) * t) for i, a in enumerate(harmonics))
    env = np.exp(-decay * t) * np.minimum(1, t * 200)
    return amp * wave * env


def drum(kind, dur=0.3):
    t = np.arange(int(dur * SR)) / SR
    rng = np.random.default_rng(len(kind))
    if kind == 'kick':
        f = 110 * np.exp(-t * 30) + 45
        return 0.9 * np.sin(2 * np.pi * np.cumsum(f) / SR) * np.exp(-t * 12)
    if kind == 'snare':
        return 0.35 * rng.standard_normal(len(t)) * np.exp(-t * 25)
    return 0.1 * rng.standard_normal(len(t)) * np.exp(-t * 80)


def add(buf, sig, at):
    i = int(at * SR)
    j = min(len(buf), i + len(sig))
    buf[i:j] += sig[:j - i]


SCALE = {'': [0, 2, 4, 5, 7, 9, 11], 'm': [0, 2, 3, 5, 7, 8, 10]}


def melody(buf, beats, lead, beat, key, detune):
    """8 分音符のメロディ。強拍は和音構成音、弱拍はスケールの経過音（和音外の音も混ざる）。"""
    rng = np.random.default_rng(7)
    tonic = NOTE[key.rstrip('m')]
    scale = [tonic + d for d in SCALE['m' if key.endswith('m') else '']]
    for i, c in enumerate(beats):
        root, quality, _ = parse(c)
        chord_tones = [(root + p) % 12 for p in QUALITY[quality]]
        for half in range(2):
            pc = rng.choice(chord_tones) if half == 0 else rng.choice(scale) % 12
            m = 72 + (pc - 72) % 12
            add(buf, tone(midi_hz(m) * detune, beat / 2 * 1.1, 0.16, decay=2.5,
                          harmonics=(1, 0.6, 0.4, 0.3, 0.2, 0.1)), lead + i * beat + half * beat / 2)


def roughen(buf):
    rng = np.random.default_rng(3)
    t = np.arange(int(1.2 * SR)) / SR
    ir = rng.standard_normal(len(t)) * np.exp(-t * 4) * 0.08
    ir[0] = 1
    wet = np.convolve(buf, ir)[:len(buf)]
    wet /= np.max(np.abs(wet))
    return wet + 0.03 * rng.standard_normal(len(wet))


def render(song, hard=False):
    beat = 60 / song['bpm']
    beats = []
    for bar in song['bars']:
        chords = bar.split()
        per = 4 // len(chords)
        for c in chords:
            beats += [c] * per

    # 前後に 1 小節ずつの無音とカウント（ハイハットのみ）を入れる
    lead = 4 * beat
    total = lead + len(beats) * beat + 2
    buf = np.zeros(int(total * SR))

    for i in range(4):
        add(buf, drum('hat'), i * beat)

    for i, c in enumerate(beats):
        at = lead + i * beat
        root, quality, bass = parse(c)
        pcs = QUALITY[quality]
        chord_midis = [60 + ((root + p) % 12) for p in pcs]
        chord_midis = [m if m >= 57 else m + 12 for m in chord_midis]
        bass_midi = 36 + ((bass if bass is not None else root) % 12)

        new_chord = i == 0 or beats[i - 1] != c
        if song['style'] == 'strum':
            for k, m in enumerate(chord_midis):
                add(buf, tone(midi_hz(m), beat * 1.2, 0.12), at + k * 0.012)
        elif song['style'] == 'arpeggio':
            for k in range(2):
                m = chord_midis[(i * 2 + k) % len(chord_midis)]
                add(buf, tone(midi_hz(m + 12), beat, 0.16, decay=2), at + k * beat / 2)
            if new_chord:
                for m in chord_midis:
                    add(buf, tone(midi_hz(m), beat * 4, 0.07, decay=0.8), at)
        else:  # comp: 2・4 拍目で和音を刻む
            if i % 2 == 1 or new_chord:
                for m in chord_midis:
                    add(buf, tone(midi_hz(m), beat * 0.9, 0.12, decay=4), at)

        if i % 2 == 0 or new_chord:
            add(buf, tone(midi_hz(bass_midi), beat * 1.8, 0.35, decay=1.5, harmonics=(1, 0.4, 0.1)), at)

        add(buf, drum('kick' if i % 2 == 0 else 'snare'), at)
        add(buf, drum('hat'), at)
        add(buf, drum('hat'), at + beat / 2)

    if hard:
        melody(buf, beats, lead, beat, song['key'], 1.0)
        buf = roughen(buf)

    buf /= np.max(np.abs(buf)) * 1.1
    return buf, beats, lead, beat


def main(out, hard=False):
    global TUNING
    out = Path(out)
    out.mkdir(parents=True, exist_ok=True)
    if hard:
        TUNING = 2 ** (25 / 1200)
    for name, song in SONGS.items():
        buf, beats, lead, beat = render(song, hard)
        name = name + ('_hard' if hard else '')
        sf.write(out / f'{name}.wav', buf, SR)
        truth = {
            'bpm': song['bpm'], 'key': song['key'], 'bars': song['bars'],
            'beats': [{'time': round(lead + i * beat, 3), 'chord': c} for i, c in enumerate(beats)],
        }
        (out / f'{name}.truth.json').write_text(json.dumps(truth, ensure_ascii=False, indent=1))
        print(name, f'{len(buf) / SR:.1f}s')


if __name__ == '__main__':
    args = [a for a in sys.argv[1:] if a != '--hard']
    main(args[0] if args else 'samples', '--hard' in sys.argv)
