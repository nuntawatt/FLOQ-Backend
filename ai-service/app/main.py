from fastapi import FastAPI

from app.api.v1.slips import router as slips_router
from app.api.v1.speech import router as speech_router
from app.api.v1.transactions import router as transactions_router
from app.core.config import settings
from app.core.lifespan import lifespan

API_PREFIX = "/api/v1"
docs = settings.docs_enabled

app = FastAPI(
    title=settings.app_name,
    description="OCR and speech services for expense tracking.",
    version="1.0.0",
    lifespan=lifespan,
    docs_url="/docs" if docs else None,
    redoc_url="/redoc" if docs else None,
    openapi_url="/openapi.json" if docs else None,
)

for router in (slips_router, speech_router, transactions_router):
    app.include_router(router, prefix=API_PREFIX)


@app.get("/health")
async def health() -> dict[str, str]:
    return {"status": "ok"}
