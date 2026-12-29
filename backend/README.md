# Expense Tracker Backend

REST API สำหรับจัดการรายรับรายจ่ายส่วนบุคคล รองรับผู้ใช้งาน หมวดหมู่ ธุรกรรม ถอดเสียง และอ่านสลิปโอนเงินด้วย OCR ผ่าน `ai-service`

## Tech Stack

| เทคโนโลยี | หน้าที่ |
|---|---|
| Go + Fiber v3 | REST API |
| GORM + PostgreSQL | ORM และฐานข้อมูล |
| Atlas | Database migration |
| MinIO | เก็บรูปสลิป |
| JWT | Authentication |

## Getting Started (Docker)

ใช้ไฟล์ `.env.docker` สำหรับกำหนดค่าเมื่อรันผ่าน Docker Compose:

```bash
docker compose --env-file .env.docker up -d --build
```

ตรวจสอบสถานะและ logs:

```bash
docker compose ps
docker compose logs -f backend
```

ทดสอบ Health Check:

```bash
curl http://localhost:8080/health
```

> หากเริ่มต้นด้วย PostgreSQL volume ใหม่ ให้รัน Database Migration ก่อนเรียกใช้งาน API

## Local Development

สำหรับรัน Backend ด้วย Go บนเครื่อง (ต้องใช้ Go 1.26+):

```bash
docker compose up -d postgres minio
set -a; source .env; set +a
atlas migrate apply --env local
go run ./cmd/server
```

## Configuration

ตัวแปรสภาพแวดล้อมที่ใช้ในระบบ (`.env` สำหรับ local และ `.env.docker` สำหรับ Docker):

| Variable | Description |
|---|---|
| `APP_PORT` | Port ของ API Server |
| `DB_HOST` | Host ของ PostgreSQL |
| `DB_PORT` | Port ของ PostgreSQL |
| `DB_USER` | ชื่อผู้ใช้ PostgreSQL |
| `DB_PASSWORD` | รหัสผ่าน PostgreSQL |
| `DB_NAME` | ชื่อฐานข้อมูล |
| `JWT_SECRET` | Secret key สำหรับเซ็น JWT |
| `AI_SERVICE_URL` | URL ของ `ai-service` |
| `MINIO_ENDPOINT` | Endpoint ของ MinIO (เช่น `localhost:9000` หรือ `minio:9000`) |
| `MINIO_ACCESS_KEY` | Access key ของ MinIO |
| `MINIO_SECRET_KEY` | Secret key ของ MinIO |
| `MINIO_BUCKET` | ชื่อ Bucket สำหรับเก็บรูปสลิป |
| `MINIO_USE_SSL` | เปิดใช้งาน TLS กับ MinIO (`true` / `false`) |
| `MINIO_PORT` | Host port ของ MinIO API (Docker Compose) |
| `MINIO_CONSOLE_PORT` | Host port ของ MinIO Console (Docker Compose) |

## API

Base path: `/api/v1` — endpoint ที่มี `y` ต้องส่ง header `Authorization: Bearer <token>`

| Method | Endpoint | Auth | รายละเอียด |
|---|---|---|---|
| GET | `/health` | | Health check |
| POST | `/api/v1/signup` | | สมัครสมาชิก |
| POST | `/api/v1/signin` | | เข้าสู่ระบบ |
| GET | `/api/v1/profile` | y | ดูโปรไฟล์ |
| PUT | `/api/v1/profile` | y | แก้ไขโปรไฟล์ |
| DELETE | `/api/v1/users/:id` | y | ลบผู้ใช้ (เฉพาะ admin) |
| GET | `/api/v1/categories` | y | รายการหมวดหมู่ |
| POST | `/api/v1/categories` | y | สร้างหมวดหมู่ |
| PUT | `/api/v1/categories/:id` | y | แก้ไขหมวดหมู่ |
| DELETE | `/api/v1/categories/:id` | y | ลบหมวดหมู่ |
| POST | `/api/v1/transaction/extract` | y | สกัดข้อมูลธุรกรรมจากข้อความ (ผ่าน AI) |
| POST | `/api/v1/transaction` | y | สร้างรายการธุรกรรม |
| POST | `/api/v1/speech-to-text` | y | ถอดเสียงเป็นข้อความ (multipart, ผ่าน AI) |
| POST | `/api/v1/slip` | y | อัปโหลดและอ่านสลิป (multipart, ผ่าน AI) |
| GET | `/api/v1/slip/:id` | y | ดึงข้อมูลสลิปและลิงก์รูปภาพ |
| GET | `/api/v1/dashboard/summary` | y | สรุปรายรับ-รายจ่าย |
| GET | `/api/v1/dashboard/cashflow` | y | ข้อมูลกระแสเงินสด |

### Flows

**Slip** (`POST /api/v1/slip`)

```text
อัปโหลดรูป (field: file, ≤ 10 MB) -> ตรวจไฟล์ -> เก็บใน MinIO -> OCR (ai-service) -> ตรวจผล
```

**Speech-to-Text** (`POST /api/v1/speech-to-text`)

```text
อัปโหลดเสียง (field: file, ≤ 25 MB, มีนามสกุลไฟล์) -> ตรวจไฟล์ -> ถอดเสียง (ai-service) -> ข้อความ (text)
```

**Transaction Extract** (`POST /api/v1/transaction/extract`)

```text
ส่งข้อความ (text) -> ตรวจข้อมูล -> สกัดรายการ (ai-service) -> ข้อมูลธุรกรรม
```

## Database Migration

Atlas เปรียบเทียบ GORM models กับไฟล์ใน `migrations/` แล้วสร้าง SQL ให้

```bash
set -a; source .env; set +a

atlas migrate diff <name> --env local   # สร้าง migration จากการแก้ models
atlas migrate validate --env local      # ตรวจไฟล์กับ checksum
atlas migrate status --env local        # ดูสถานะ
atlas migrate apply --env local         # apply
```

Windows Migration Workflow (PowerShell)

เปิด PowerShell ที่โฟลเดอร์ Backend แล้วรันตามลำดับ:

# 1. Start PostgreSQL
docker compose up -d postgres

# 2. Load Environment Variables
Get-Content .env | ForEach-Object {
    if ($_ -match '^\s*([^#\s][^=]*)=(.*)$') {
        $name = $matches[1].Trim()
        $value = $matches[2].Trim()
        [Environment]::SetEnvironmentVariable($name, $value, 'Process')
    }
}

# 3. Check Atlas
atlas version

# 4. Validate Migration
atlas migrate validate --env local

# 5. Check Migration Status
atlas migrate status --env local

# 6. Apply Migration
atlas migrate apply --env local

## Development

```bash
go build ./...       # build
go vet ./...         # ตรวจโค้ด
go test ./...        # ทดสอบ
gofmt -l .           # หาไฟล์ที่ยังไม่ได้ format
```
