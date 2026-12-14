"""歌詞とコードの突き合わせの確認（モデル不要）。

python test_lyrics.py                  突き合わせのロジックだけ
python test_lyrics.py samples/*.wav    歌の無い音源から歌詞が出ない（幻覚を落とせている）ことも確かめる
"""
import sys

from lyrics import with_lyrics


def beats(chords, bpm=120, beats_per_bar=4):
    """1 拍ずつのコード列から analyze() の beats と同じ形を作る。"""
    period = 60 / bpm
    return [{'time': round(i * period, 3), 'pos': i % beats_per_bar + 1, 'chord': c} for i, c in enumerate(chords)]


def words(*items):
    return [{'start': s, 'end': s + 0.4, 'text': t} for s, t in items]


def test_instrumental_only():
    b = beats(['C'] * 4 + ['G'] * 4)
    assert with_lyrics(b, []) == '| [C] | [G] |'


def test_chords_are_placed_on_words_and_intro_is_measures():
    # 0〜2 秒: 前奏 1 小節（C）、2 秒から歌（F → G は 3 秒で変わる）
    b = beats(['C'] * 4 + ['F'] * 2 + ['G'] * 2 + ['C'] * 4)
    lines = [words((2.0, 'あ'), (2.5, 'い'), (3.0, 'う'), (3.5, ' え'))]
    body = with_lyrics(b, lines)
    assert body == '| [C] |\n\n|[F]あい[G]う え\n\n| [C] |', body


def test_changes_between_words_are_kept_in_order():
    b = beats(['C', 'C', 'Am', 'F', 'G', 'G', 'G', 'G'])
    lines = [words((0.0, 'あ'), (2.0, 'い'))]
    assert with_lyrics(b, lines) == '|[C]あ[Am][F]|[G]い'


def test_no_chord_is_skipped_on_lyrics():
    b = beats(['N', 'N', 'D', 'D'])
    lines = [words((0.0, 'あ'), (1.0, 'い'))]
    assert with_lyrics(b, lines) == '|あ[D]い'


def test_each_line_starts_with_its_chord():
    b = beats(['C'] * 8)
    lines = [words((0.0, 'あ')), words((2.0, 'い'))]
    assert with_lyrics(b, lines) == '|[C]あ\n|[C]い'


def test_word_held_over_a_bar_gets_single_bar_line():
    b = beats(['C'] * 12)
    lines = [words((0.0, 'あ'), (5.0, 'い'))]
    assert with_lyrics(b, lines) == '|[C]あ|い'


def test_bar_lines_between_words_and_pickup():
    # 弱起: 4 拍目（1.5 秒）から歌い、次の小節の頭（2 秒）をまたぐ。最後の語は 4 秒の小節頭まで伸ばす
    b = beats(['C'] * 4 + ['G'] * 4 + ['C'] * 4)
    lines = [[
        {'start': 1.5, 'end': 1.9, 'text': 'あ'},
        {'start': 2.0, 'end': 2.4, 'text': 'い'},
        {'start': 3.0, 'end': 4.5, 'text': ' う'},
    ]]
    # 最初の小節は歌と重なるので小節表記の行にはしない
    assert with_lyrics(b, lines) == '[C]あ|[G]い う|'


if __name__ == '__main__':
    for name, fn in list(globals().items()):
        if name.startswith('test_'):
            fn()
            print('ok', name)

    if len(sys.argv) > 1:
        from lyrics import transcribe
        for path in sys.argv[1:]:
            lines = transcribe(path)
            assert lines == [], f'{path}: 歌の無い音源から歌詞が出た {lines}'
            print('ok no lyrics', path)
