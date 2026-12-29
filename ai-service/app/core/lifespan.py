from contextlib import asynccontextmanager

from fastapi import FastAPI

from app.core.config import settings
from app.services.extraction_service import ExtractionService
from app.services.ocr.engine import OCREngine
from app.services.ocr_service import OCRService
from app.services.speech.engine import SpeechEngine
from app.services.speech_service import SpeechService


@asynccontextmanager
async def lifespan(app: FastAPI):
    ocr = OCREngine(
        device=settings.ocr_device,
        det_model=settings.ocr_det_model,
        rec_model=settings.ocr_rec_model,
    )
    ocr.initialize()
    speech = SpeechEngine(
        model_size=settings.speech_model_size,
        device=settings.speech_device,
        compute_type=settings.speech_compute_type,
        language=settings.speech_language,
        beam_size=settings.speech_beam_size,
    )

    app.state.ocr_service = OCRService(ocr)
    app.state.speech_service = SpeechService(speech)
    app.state.extraction_service = ExtractionService()
    try:
        yield
    finally:
        app.state.ocr_service = None
        app.state.speech_service = None
        app.state.extraction_service = None
