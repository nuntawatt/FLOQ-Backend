# Base Image
FROM python:3.12-slim

WORKDIR /app

# Environment Variables
ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PIP_NO_CACHE_DIR=1 \
    PIP_DISABLE_PIP_VERSION_CHECK=1 \
    HOME=/home/appuser

# System Dependencies (OpenCV, PaddleOCR, PaddlePaddle) and Non-root User
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    libgl1 \
    libglib2.0-0 \
    libgomp1 \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --create-home --uid 1000 appuser \
    && mkdir -p /home/appuser/.paddlex \
    && chown -R appuser:appuser /home/appuser

# Install Python Dependencies
COPY requirements.lock .

RUN python -m pip install \
    --require-hashes \
    --only-binary=:all: \
    -r requirements.lock

# Copy Application
COPY --chown=appuser:appuser app/ ./app/

# Runtime Configuration
USER appuser

EXPOSE 8000

CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]
