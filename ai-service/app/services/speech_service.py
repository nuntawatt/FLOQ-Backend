from pathlib import Path

from app.services.speech.engine import SpeechEngine, SpeechResult


class SpeechService:
    """Coordinates audio transcription."""

    def __init__(self, engine: SpeechEngine) -> None:
        self.engine = engine

    def transcribe(self, audio_path: str | Path) -> SpeechResult:
        return self.engine.transcribe(audio_path)
