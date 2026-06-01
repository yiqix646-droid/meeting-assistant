"""
FunASR HTTP 转写服务 — 供 Go 后端通过 REST API 调用本地 AutoModel。
"""
import os
from contextlib import asynccontextmanager
from typing import Any

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field

MODEL_NAME = os.getenv(
    "FUNASR_MODEL",
    "iic/speech_paraformer-large-vad-punc_asr_nat-zh-cn-16k-common-vocab8404-pytorch",
)
DEFAULT_BATCH_SIZE_S = int(os.getenv("FUNASR_BATCH_SIZE_S", "300"))

model = None


@asynccontextmanager
async def lifespan(_app: FastAPI):
    global model
    from funasr import AutoModel

    print(f"Loading FunASR model: {MODEL_NAME}")
    model = AutoModel(model=MODEL_NAME)
    print("FunASR model loaded.")
    yield
    model = None


app = FastAPI(title="FunASR Transcription Service", lifespan=lifespan)


class TranscribeRequest(BaseModel):
    audio_path: str = Field(..., description="本地音频文件绝对路径（16kHz wav 推荐）")
    batch_size_s: int = Field(default=DEFAULT_BATCH_SIZE_S, ge=1, le=3600)


class Segment(BaseModel):
    id: int
    start: float
    end: float
    text: str


class TranscribeResponse(BaseModel):
    text: str
    segments: list[Segment]
    language: str = "zh"


@app.get("/health")
def health():
    return {"status": "ok", "model_loaded": model is not None}


def _parse_segments(item: dict[str, Any]) -> list[Segment]:
    segments: list[Segment] = []

    sentence_info = item.get("sentence_info")
    if isinstance(sentence_info, list) and sentence_info:
        for idx, sent in enumerate(sentence_info):
            if not isinstance(sent, dict):
                continue
            text = sent.get("text") or sent.get("sentence") or ""
            start_ms = sent.get("start", sent.get("begin_time", 0))
            end_ms = sent.get("end", sent.get("end_time", 0))
            try:
                start = float(start_ms) / 1000.0
                end = float(end_ms) / 1000.0
            except (TypeError, ValueError):
                start, end = 0.0, 0.0
            segments.append(Segment(id=idx, start=start, end=end, text=str(text)))
        return segments

    timestamp = item.get("timestamp")
    text = item.get("text", "")
    if timestamp and text:
        try:
            import json

            stamps = json.loads(timestamp) if isinstance(timestamp, str) else timestamp
            if isinstance(stamps, list) and stamps:
                runes = list(text)
                seg_count = len(stamps)
                chars_per = max(1, len(runes) // seg_count)
                for idx, stamp in enumerate(stamps):
                    if not isinstance(stamp, (list, tuple)) or len(stamp) < 2:
                        continue
                    start_idx = idx * chars_per
                    end_idx = len(runes) if idx == seg_count - 1 else start_idx + chars_per
                    seg_text = "".join(runes[start_idx:end_idx])
                    segments.append(
                        Segment(
                            id=idx,
                            start=float(stamp[0]) / 1000.0,
                            end=float(stamp[1]) / 1000.0,
                            text=seg_text,
                        )
                    )
                return segments
        except Exception:
            pass

    if text:
        segments.append(Segment(id=0, start=0.0, end=0.0, text=text))
    return segments


@app.post("/transcribe", response_model=TranscribeResponse)
def transcribe(req: TranscribeRequest):
    if model is None:
        raise HTTPException(status_code=503, detail="model not loaded")

    audio_path = os.path.abspath(req.audio_path)
    if not os.path.isfile(audio_path):
        raise HTTPException(status_code=400, detail=f"audio file not found: {audio_path}")

    try:
        result = model.generate(input=[audio_path], batch_size_s=req.batch_size_s)
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"transcription failed: {e}") from e

    if not result:
        raise HTTPException(status_code=500, detail="empty result from model")

    item = result[0] if isinstance(result, list) else result
    if not isinstance(item, dict):
        raise HTTPException(status_code=500, detail="unexpected result format")

    text = item.get("text", "")
    if not text:
        raise HTTPException(status_code=500, detail="no text in transcription result")

    return TranscribeResponse(
        text=text,
        segments=_parse_segments(item),
        language="zh",
    )


if __name__ == "__main__":
    import uvicorn

    host = os.getenv("FUNASR_SERVICE_HOST", "127.0.0.1")
    port = int(os.getenv("FUNASR_SERVICE_PORT", "8001"))
    uvicorn.run("main:app", host=host, port=port, reload=False)
