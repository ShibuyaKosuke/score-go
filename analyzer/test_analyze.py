"""コードの揺れを抑える処理の確認（音声・モデル不要）。python test_analyze.py"""
import numpy as np

from analyze import fix_bar_phase, half_bar_chords, keep_colored_chords, merge_same_chord_in_bar

C, G, AM, DM, DM7 = (0, ''), (7, ''), (9, 'm'), (2, 'm'), (2, 'm7')
D, DSUS4 = (2, ''), (2, 'sus4')


def test_bar_phase_follows_chord_changes():
    # 検出上は 1 拍目だが、コードは毎小節 3 拍目で変わる → 3 拍目を小節の頭に
    pos = np.array([1, 2, 3, 4] * 4)
    chords = [C, C, G, G, G, G, AM, AM, AM, AM, DM, DM, DM, DM, C, C]
    assert list(fix_bar_phase(pos, chords)) == [3, 4, 1, 2] * 4


def test_bar_phase_kept_when_changes_are_on_beat_one():
    pos = np.array([1, 2, 3, 4] * 3)
    chords = [C] * 4 + [G] * 2 + [AM] * 2 + [DM] * 4
    assert list(fix_bar_phase(pos, chords)) == list(pos)


def test_half_bar_takes_longest_chord():
    # 3 拍目（1.0〜1.5 秒）だけ見ると G が長いが（経過音）、3〜4 拍目では C が長い → C にまとまる
    segments = [(0.0, 1.2, C), (1.2, 1.5, G), (1.5, 2.0, C), (2.0, 4.0, AM)]
    times = np.array([0.0, 0.5, 1.0, 1.5, 2.0, 2.5, 3.0, 3.5])
    pos = np.array([1, 2, 3, 4, 1, 2, 3, 4])
    ends = np.append(times[1:], 4.0)
    assert half_bar_chords(segments, times, pos, ends) == [C, C, C, C, AM, AM, AM, AM]


def test_three_four_is_left_per_beat():
    segments = [(0.0, 0.5, C), (0.5, 1.5, G)]
    times = np.array([0.0, 0.5, 1.0])
    assert half_bar_chords(segments, times, np.array([1, 2, 3]), np.append(times[1:], 1.5)) == [C, G, G]


def test_same_family_in_bar_is_unified():
    pos = np.array([1, 2, 3, 4, 1, 2, 3, 4])
    chords = [DM7, DM7, DM, DM7, DM, DM, G, G]
    # 1 小節目は Dm7 にそろう。2 小節目は Dm だけなので変えない（小節をまたいではそろえない）
    assert merge_same_chord_in_bar(pos, chords) == [DM7, DM7, DM7, DM7, DM, DM, G, G]


def test_sus4_resolving_in_bar_is_kept():
    # Dsus4 → D は小節内で解決する動きなので残す（表記ゆれとしてそろえない）
    pos = np.array([1, 2, 3, 4])
    chords = [DSUS4, DSUS4, D, D]
    assert merge_same_chord_in_bar(pos, chords) == [DSUS4, DSUS4, D, D]


def test_colored_chord_replaces_same_root_only():
    # 既定の辞書: D → Dm7 → Am7 → D/A → E7、追加辞書: Dsus4 → D7sus4 → Esus4 → Asus4 → E7sus4
    d, dm7, am7, d_a, e7 = (2, '', None), (2, 'm7', None), (9, 'm7', None), (2, '', 9), (4, '7', None)
    plain = [(0.0, 2.0, d), (2.0, 4.0, dm7), (4.0, 6.0, am7), (6.0, 8.0, d_a), (8.0, 9.0, e7)]
    extended = [(0.0, 1.0, (2, 'sus4', None)), (1.0, 2.5, d), (2.5, 4.0, (2, '7sus4', None)),
                (4.0, 6.0, (4, 'sus4', None)), (6.0, 8.0, (9, 'sus4', None)), (8.0, 9.0, (4, '7sus4', None))]
    assert keep_colored_chords(plain, extended) == [
        (0.0, 1.0, (2, 'sus4', None)),  # ルートが同じ → 採る（区間は追加辞書の方）
        (1.0, 2.0, d),                  # 残りは既定の辞書のまま
        (2.0, 4.0, dm7),                # マイナーを sus にはしない
        (4.0, 6.0, am7),                # ルートが違う（Am7 → Esus4）→ 採らない
        (6.0, 8.0, (9, 'sus4', None)),  # ベースと同じ（D/A → Asus4）→ 採る
        (8.0, 9.0, (4, '7sus4', None)), # E7 → E7sus4 → 採る
    ]


if __name__ == '__main__':
    for name, fn in list(globals().items()):
        if name.startswith('test_'):
            fn()
            print('ok', name)
