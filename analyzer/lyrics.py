"""歌詞の書き起こし（faster-whisper）と、拍ごとのコードとの突き合わせ。

伴奏つきの歌は VAD（発話区間の検出）が無音扱いにしてしまうので使わない。
代わりに、幻覚（無音部分に出るでたらめな文）らしいセグメントを数値で落とす。
"""
import os
import re

from analyze import measure_lines, split_bars

MODEL = os.environ.get('WHISPER_MODEL', 'medium')
_model = None

# Whisper が無音や伴奏だけの所によく出す決まり文句
HALLUCINATIONS = ('ご視聴ありがとうございました', 'チャンネル登録', '音楽', '字幕', '作詞', '作曲', '編曲')

# 1 行がこの文字数を超えたら、空白（フレーズの切れ目）で次の行に送る
LINE_CHARS = 12


def model():
    global _model
    if _model is None:
        from faster_whisper import WhisperModel
        _model = WhisperModel(MODEL, device='cpu', compute_type='int8')
    return _model


def plausible(seg):
    """幻覚らしいセグメントを落とす。しきい値は実曲と合成音源（歌なし）で確かめた値。"""
    text = seg.text.strip()
    duration = seg.end - seg.start
    if duration < 0.5 or not re.search(r'[^\d\s\W]', text) or any(h in text for h in HALLUCINATIONS):
        return False
    # 同じ語の繰り返しループ・短時間に文字が詰まったものは幻覚
    if seg.compression_ratio > 2.4 or len(text) / duration > 15:
        return False
    # 歌詞は語ごとの確からしさが平均 0.75 以上、幻覚は 0.6 未満だった
    words = seg.words or []
    confidence = sum(w.probability for w in words) / len(words) if words else 0
    return seg.no_speech_prob < 0.7 and confidence >= 0.5


def transcribe(path, language='ja'):
    """歌詞を行ごとに返す。各行は語（start, end, text）のリスト。"""
    segments, _ = model().transcribe(
        path, language=language, word_timestamps=True, vad_filter=False, condition_on_previous_text=False,
    )

    lines = []
    for seg in segments:
        if not plausible(seg):
            continue
        current = []
        for w in seg.words or []:
            text = re.sub(r'[\[\]{}|]', '', w.word)
            if not text.strip():
                continue
            if current and text.startswith(' ') and len(''.join(x['text'] for x in current)) >= LINE_CHARS:
                lines.append(current)
                current = []
            current.append({'start': round(w.start, 3), 'end': round(w.end, 3), 'text': text})
        if current:
            lines.append(current)
    return lines


def beat_index(beats, t):
    """時刻 t に鳴っている拍の位置（拍の検出の揺れを 0.05 秒見込む）。最初の拍より前なら None。"""
    idx = None
    for i, b in enumerate(beats):
        if b['time'] > t + 0.05:
            break
        idx = i
    return idx


def lyric_line(beats, words):
    """語の頭に、そこまでに来た小節線（|）と変わったコード（[C]）を時刻順に差し込む。"""
    out, last = [], None

    def marks(chosen):
        nonlocal last
        m = ''
        for b in chosen:
            # 語を 1 小節以上伸ばしても小節線は 1 本にする（|| だと複縦線と読まれる）
            if b['pos'] == 1 and not m.endswith('|'):
                m += '|'
            if b['chord'] != 'N' and b['chord'] != last:
                m += f"[{b['chord']}]"
                last = b['chord']
        return m

    for i, w in enumerate(words):
        if i == 0:
            # 行頭は、最初の語が乗っている拍だけを見る（小節の頭なら | から始まる）
            idx = beat_index(beats, w['start'])
            chosen = [] if idx is None else [beats[idx]]
        else:
            prev = words[i - 1]['start']
            chosen = [b for b in beats if prev + 0.05 < b['time'] <= w['start'] + 0.05]
        text = w['text'].lstrip() if i == 0 else w['text']
        # フレーズの切れ目の空白は小節線・コードの前に出す
        space = ' ' if text.startswith(' ') else ''
        out.append(space + marks(chosen) + text.lstrip())

    # 最後の語を伸ばしている間に来た小節の頭
    tail = [b for b in beats if words[-1]['start'] + 0.05 < b['time'] <= words[-1]['end'] and b['pos'] == 1]
    return ''.join(out).rstrip() + '|' * min(len(tail), 1)


def with_lyrics(beats, lines):
    """歌のある所は歌詞にコードを乗せた行、歌の無い小節は小節線の行にして本文を作る。"""
    if not lines:
        return '\n'.join(measure_lines(split_bars(beats)))

    period = beats[1]['time'] - beats[0]['time'] if len(beats) > 1 else 0.5
    spans = [(ws[0]['start'], ws[-1]['end']) for ws in lines]

    events = []
    for bar in split_bars(beats):
        start, end = bar[0]['time'], bar[-1]['time'] + period
        # 歌と少しでも重なる小節は歌詞の行に任せる
        if not any(s < end - 0.1 and e > start + 0.1 for s, e in spans):
            events.append((start, 'bar', bar))
    events += [(ws[0]['start'], 'line', ws) for ws in lines]
    events.sort(key=lambda e: e[0])

    out, bars = [], []

    def flush():
        if bars:
            if out and out[-1] != '':
                out.append('')
            out.extend(measure_lines(bars))
            out.append('')
            bars.clear()

    for _, kind, item in events:
        if kind == 'bar':
            bars.append(item)
        else:
            flush()
            out.append(lyric_line(beats, item))
    flush()
    return '\n'.join(out).strip()
