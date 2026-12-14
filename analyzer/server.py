"""解析 API（Laravel のキュージョブから呼ばれる）。

POST /analyze  multipart の file を受け取り、キー・BPM・拍子・本文と
               タグの曲名・アーティスト名（無ければ null）を JSON で返す。
               本文は歌のある所を「歌詞にコードを乗せた行」、歌の無い小節を小節表記にする（lyrics=false で小節表記のみ）
GET  /health

受け取った音声は解析用の一時ファイルにだけ書き、応答前に必ず消す。
解析は重いので同時に 1 件ずつ処理する。
"""
import json
import subprocess
import tempfile
import threading
from pathlib import Path

from fastapi import FastAPI, Form, HTTPException, UploadFile

from analyze import NoChordsError, analyze
from lyrics import transcribe, with_lyrics

app = FastAPI()
lock = threading.Lock()


def read_tags(path):
    """音声のタグから曲名・アーティスト名を読む。読めなければ None。"""
    probe = subprocess.run(
        ['ffprobe', '-v', 'error', '-show_entries', 'format_tags', '-of', 'json', str(path)],
        capture_output=True, text=True,
    )
    try:
        tags = json.loads(probe.stdout).get('format', {}).get('tags', {})
    except json.JSONDecodeError:
        tags = {}
    # タグ名の大文字小文字は形式によって違う（mp3 は TITLE のこともある）
    tags = {k.lower(): v.strip() for k, v in tags.items() if isinstance(v, str)}
    return {
        'title': tags.get('title') or None,
        'artist': tags.get('artist') or tags.get('album_artist') or None,
    }


@app.get('/health')
def health():
    return {'ok': True}


@app.post('/analyze')
def analyze_upload(file: UploadFile, lyrics: bool = Form(True)):
    with tempfile.TemporaryDirectory() as tmp:
        src = Path(tmp) / 'upload'
        wav = Path(tmp) / 'audio.wav'
        with src.open('wb') as f:
            while chunk := file.file.read(1024 * 1024):
                f.write(chunk)

        # m4a 等も読めるよう、先に ffmpeg で 44.1kHz モノラルの WAV にそろえる
        converted = subprocess.run(
            ['ffmpeg', '-loglevel', 'error', '-y', '-i', str(src), '-ac', '1', '-ar', '44100', '-t', '900', str(wav)],
            capture_output=True, text=True,
        )
        if converted.returncode != 0:
            raise HTTPException(422, '音声ファイルとして読み込めませんでした。')

        tags = read_tags(src)

        with lock:
            try:
                result = analyze(str(wav))
            except NoChordsError as e:
                raise HTTPException(422, f'{e}無音や短すぎる音声では解析できません。')

            lines = transcribe(str(wav)) if lyrics else []
            result['body'] = with_lyrics(result['beats'], lines)

    return {k: result[k] for k in ('key', 'bpm', 'beats_per_bar', 'body')} | tags | {'has_lyrics': bool(lines)}
