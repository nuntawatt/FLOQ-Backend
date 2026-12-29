"""Settings loaded from `.env` (real env vars take precedence). All values are required."""

import os
from functools import lru_cache
from pathlib import Path
from typing import Literal

from dotenv import load_dotenv
from pydantic import BaseModel, ConfigDict, Field, ValidationError

ENV_FILE = Path(__file__).resolve().parents[2] / ".env"


class Settings(BaseModel):
    model_config = ConfigDict(frozen=True, extra="forbid")

    app_name: str
    app_env: Literal["development", "production"]
    enable_docs: bool

    ocr_device: str
    ocr_det_model: str
    ocr_rec_model: str

    speech_model_size: str
    speech_device: Literal["cpu", "cuda", "auto"]
    speech_compute_type: str
    speech_language: str
    speech_beam_size: int = Field(ge=1, le=20)

    @property
    def docs_enabled(self) -> bool:
        return self.enable_docs and self.app_env != "production"

    @classmethod
    def from_env(cls) -> "Settings":
        load_dotenv(ENV_FILE, override=False)
        values = {name: os.getenv(name.upper()) for name in cls.model_fields}
        try:
            return cls.model_validate({k: v for k, v in values.items() if v})
        except ValidationError as exc:
            raise RuntimeError(f"Invalid or missing env in {ENV_FILE}:\n{exc}") from None


@lru_cache(maxsize=1)
def get_settings() -> Settings:
    return Settings.from_env()


settings = get_settings()
