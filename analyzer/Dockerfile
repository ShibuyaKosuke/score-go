# 音声からコードを解析する API。Chordino (GPL-2.0) をソースからビルドして同梱する。
FROM python:3.12-slim-bookworm AS chordino
RUN apt-get update && apt-get install -y --no-install-recommends \
        build-essential git ca-certificates vamp-plugin-sdk libboost-dev \
    && rm -rf /var/lib/apt/lists/*
RUN git clone --depth 1 https://github.com/c4dm/nnls-chroma.git /src \
    && make -C /src -f Makefile.linux VAMP_SDK_DIR=/usr/include \
        LDFLAGS="-shared -Wl,-soname=nnls-chroma.so -lvamp-sdk -Wl,--version-script=vamp-plugin.map" \
    && mkdir -p /vamp && cp /src/nnls-chroma.so /src/nnls-chroma.cat /src/nnls-chroma.n3 /vamp/

FROM python:3.12-slim-bookworm
RUN apt-get update && apt-get install -y --no-install-recommends \
        build-essential git ffmpeg libvamp-sdk2v5 \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir setuptools wheel cython "numpy<2.1" \
    && pip install --no-cache-dir --no-build-isolation -r requirements.txt fastapi uvicorn python-multipart
COPY --from=chordino /vamp /usr/local/lib/vamp
ENV VAMP_PATH=/usr/local/lib/vamp
# 歌詞の書き起こしモデル（Whisper medium, MIT）。実行時にダウンロードしないようイメージに入れておく
ENV HF_HOME=/models WHISPER_MODEL=medium
RUN python -c "from faster_whisper import WhisperModel; WhisperModel('medium', device='cpu', compute_type='int8')"
# chord.dict は sus4・7sus4 を足したコード辞書。analyze.py が必要なときだけ VAMP_PATH に加えて読ませる
COPY analyze.py lyrics.py server.py chord.dict ./
EXPOSE 8000
CMD ["uvicorn", "server:app", "--host", "0.0.0.0", "--port", "8000"]
