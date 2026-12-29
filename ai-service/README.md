# AI Service

AI Service สำหรับระบบ Expense Tracker พัฒนาด้วย FastAPI โดยให้บริการประมวลผลข้อมูลด้วย AI ได้แก่

- **Slip OCR** — อ่านและดึงข้อมูลธุรกรรมจากรูปภาพใบเสร็จด้วย PaddleOCR
- **Speech-to-Text** — แปลงเสียงพูดเป็นข้อความ
- **Transaction Extraction** — วิเคราะห์และดึงข้อมูลจำนวนเงิน ประเภทธุรกรรม และวันที่จากข้อความภาษาไทย

## Requirements

สิ่งที่ต้องติดตั้งก่อนเริ่มใช้งาน:

- Docker Desktop
- Git

ไม่จำเป็นต้องติดตั้ง Python ในเครื่อง ถ้าเลือกใช้งานผ่าน Docker

## Getting Started

### 1. เริ่มต้นใช้งาน Service

รันคำสั่ง:

```bash
docker compose up -d --build
```

### 2. ตรวจสอบการทำงานของ Service

ตรวจสอบสถานะ Container:

```bash
docker compose ps
```

ตรวจสอบ Logs ของ Application:

```bash
docker compose logs -f ai-service
```

เปิด Swagger UI เพื่อทดสอบ API:

http://localhost:8000/docs

ทดสอบ Health Check:

```bash
curl http://localhost:8000/health
```

## Development Without Docker (Optional)

สำหรับนักพัฒนาที่ต้องการรัน Service โดยไม่ใช้ Docker สามารถติดตั้งและรันผ่าน Python ในเครื่องได้

### macOS / Linux

```bash
python3.12 -m venv .venv
source .venv/bin/activate
python -m pip install -r requirements.txt
uvicorn app.main:app --reload
```

### Windows (PowerShell)

```powershell
py -3.12 -m venv .venv
.venv\Scripts\Activate.ps1
python -m pip install -r requirements.txt
uvicorn app.main:app --reload
```

หาก PowerShell ไม่อนุญาตให้รัน Activation Script สามารถใช้คำสั่งตามนี้

```powershell
.venv\Scripts\activate.bat
```

## API Endpoints

รายการ API ที่ให้บริการ:

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | ตรวจสอบสถานะการทำงานของ Service |
| POST | `/api/v1/slip` | อ่านและดึงข้อมูลจากรูปภาพใบเสร็จ (JPG, PNG, WEBP ขนาดไม่เกิน 10 MB) |
| POST | `/api/v1/speech-to-text` | แปลงไฟล์เสียงเป็นข้อความ (ขนาดไม่เกิน 25 MB) |
| POST | `/api/v1/transaction` | วิเคราะห์และดึงจำนวนเงิน ประเภทธุรกรรม และวันที่จากข้อความ |

## Configuration

ตัวแปรทั้งหมดกำหนดในไฟล์ `.env` (ไม่มีค่า default ในโค้ด ถ้าขาดหรือค่าไม่ถูกต้อง Service จะไม่ start):

| Environment Variable | Description |
|---|---|
| `APP_NAME` | ชื่อ Application |
| `APP_ENV` | `development` / `production` (production ปิด `/docs`) |
| `ENABLE_DOCS` | เปิด/ปิด Swagger UI |
| `PORT` | Port ฝั่ง host สำหรับ Docker Compose |
| `OCR_DEVICE` | อุปกรณ์ที่ใช้ประมวลผล OCR |
| `OCR_DET_MODEL` | PaddleOCR text detection model |
| `OCR_REC_MODEL` | PaddleOCR text recognition model |
| `SPEECH_MODEL_SIZE` | ขนาดของ Speech Recognition Model |
| `SPEECH_DEVICE` | `cpu` / `cuda` / `auto` |
| `SPEECH_COMPUTE_TYPE` | รูปแบบการคำนวณของ Speech Model |
| `SPEECH_LANGUAGE` | ภาษาที่ใช้ถอดเสียง |
| `SPEECH_BEAM_SIZE` | Beam size ของ Whisper (1–20) |

## Testing

ทดสอบระบบใน Local Environment:

```bash
pytest
```

หรือทดสอบภายใน Docker Container:

```bash
docker compose exec ai-service pytest
```