# Expense Tracker API Frontend Integration

คู่มือสำหรับ Frontend Developer เพื่อเชื่อมต่อและทดสอบ REST API ของ Expense Tracker Backend

## Base URL

Backend API ใช้งานผ่าน Localhost Port 8080

```text
http://localhost:8080
```

กำหนด Base URL สำหรับเรียก API

```javascript
const BASE_URL = "http://localhost:8080";
const API_URL = `${BASE_URL}/api/v1`;
```

## Quick Start

ตรวจสอบว่า Backend กำลังทำงานอยู่

```http
GET http://localhost:8080/health
```

Response:

```json
{
  "status": "ok"
}
```

---

## 1. Authentication

### Sign Up

`POST /api/v1/signup`

เงื่อนไข:
- `username`: ภาษาอังกฤษและตัวเลข 3–20 ตัว
- `password`: อย่างน้อย 8 ตัว
- Password ต้องมีตัวพิมพ์ใหญ่ ตัวพิมพ์เล็ก และตัวเลข
- `confirm_password` ต้องตรงกับ password

```http
POST http://localhost:8080/api/v1/signup
Content-Type: application/json
```

```json
{
  "username": "moragon",
  "email": "moragon@gmail.com",
  "password": "Nn12345678",
  "confirm_password": "Nn12345678"
}
```

### Sign In

`POST /api/v1/signin`

```http
POST http://localhost:8080/api/v1/signin
Content-Type: application/json
```

```json
{
  "email": "moragon@gmail.com",
  "password": "Nn12345678"
}
```

Response:

```json
{
  "message": "signin success",
  "data": {
    "user": {
      "id": "...",
      "name": "testuser01",
      "email": "test@example.com",
      "profile_url": "https://...",
      "role": "user"
    },
    "token": "eyJhbGciOi..."
  }
}
```

---

## 2. User / Profile

### Get Profile

`GET /api/v1/profile`

```http
GET http://localhost:8080/api/v1/profile
Authorization: Bearer <token>
```

### Update Profile

`PUT /api/v1/profile`

เงื่อนไข: name 3–100 ตัว

```json
{
  "name": "Moragon N",
  "profile_url": "https://example.com/avatar.png"
}
```

### Delete User

`DELETE /api/v1/users/:id`

เฉพาะ Admin เท่านั้น

```http
DELETE http://localhost:8080/api/v1/users/<user_id>
Authorization: Bearer <token>
```

---

## 3. Categories

เงื่อนไข:
- `name`: 2–100 ตัว
- `type`: income หรือ expense
- ไม่สามารถลบ Category ที่มี Transaction ใช้งานอยู่ได้ (HTTP 409)

### Get Categories

`GET /api/v1/categories`

### Create Category

`POST /api/v1/categories`

```json
{
  "name": "อาหาร",
  "type": "expense"
}
```

### Update Category

`PUT /api/v1/categories/:id`

```json
{
  "name": "อาหารและเครื่องดื่ม"
}
```

### Delete Category

`DELETE /api/v1/categories/:id`

---

## 4. Transactions

### Extract Transaction

`POST /api/v1/transaction/extract`

ใช้สำหรับสกัดยอดเงิน ประเภทธุรกรรม และวันเวลาจากข้อความผ่าน AI Service

เงื่อนไข: text 1–10,000 ตัว

```json
{
  "text": "จ่ายค่าข้าว 120 บาท"
}
```

Response:

```json
{
  "message": "transaction extraction success",
  "data": {
    "amount": "120.00",
    "transaction_type": "EXPENSE",
    "transaction_datetime": "2026-12-14T14:00:00",
    "description": "จ่ายค่าข้าว 120 บาท"
  }
}
```

### Create Transaction

`POST /api/v1/transaction`

นำ category_id จาก Categories API มาใช้สร้าง Transaction

```json
{
  "category_id": "48bf4346-560e-4e92-87e0-dd9cf1bd2c4e",
  "type": "expense",
  "amount": "120.00",
  "description": "ค่าข้าว",
  "transaction_date": "2026-12-16T00:00:00+07:00"
}
```

Response:

```json
{
  "message": "transaction created successfully",
  "data": {
    "id": "13fc2ffe-1e12-4616-a603-fde1037aa922",
    "created_at": "2026-12-17T09:06:56.720855+07:00",
    "updated_at": "2026-12-17T09:06:56.720855+07:00",
    "user_id": "468b59dc-f74a-46e7-8bb6-89680b395962",
    "category_id": "48bf4346-560e-4e92-87e0-dd9cf1bd2c4e",
    "type": "expense",
    "amount": "120",
    "description": "ค่าข้าว",
    "transaction_date": "2026-12-16T00:00:00+07:00"
  }
}
```

---

## 5. Speech-to-Text

`POST /api/v1/speech-to-text`

ใช้สำหรับอัปโหลดไฟล์เสียงเพื่อแปลงเป็นข้อความผ่าน AI Service

**Supported Formats**

`.mp3`, `.wav`, `.m4a`, `.mp4`, `.mpeg`, `.mpga`, `.webm`, `.ogg`, `.flac`

Maximum File Size: **25 MB**

Request: multipart/form-data

| Field | Type | Required |
|---|---|---|
| file | File | Yes |

Response:

```json
{
  "message": "speech transcribed successfully",
  "data": {
    "text": "จ่ายค่ากาแฟ 60 บาท",
    "language": "th",
    "language_probability": 0.98
  }
}
```

### Frontend Integration (MediaRecorder)

กรณีบันทึกเสียงผ่าน Browser ด้วย MediaRecorder ต้องระบุชื่อไฟล์พร้อมนามสกุลเมื่อเพิ่ม Blob ลง FormData

```javascript
const ext = blob.type.includes("mp4") ? "mp4" : "webm";

const formData = new FormData();
formData.append("file", blob, `voice.${ext}`);

const response = await fetch(
  `${API_URL}/speech-to-text`,
  {
    method: "POST",
    headers: {
      Authorization: `Bearer ${TOKEN}`,
    },
    body: formData,
  }
);
```

ไม่ต้องกำหนด Content-Type เอง เพราะ Browser จะกำหนด Multipart Boundary ให้อัตโนมัติอยู่แล้ว

---

## 6. Slip OCR

ใช้สำหรับอัปโหลดสลิปโอนเงินเพื่ออ่านข้อมูลผ่าน OCR

### Upload Slip

`POST /api/v1/slip`

**Supported Formats**

`.jpg`, `.jpeg`, `.png`, `.webp`

Maximum File Size: **10 MB**

Request: multipart/form-data

| Field | Type | Required |
|---|---|---|
| file | File | Yes |

ตัวอย่าง Frontend:

```javascript
const formData = new FormData();
formData.append("file", file);

const response = await fetch(
  `${API_URL}/slip`,
  {
    method: "POST",
    headers: {
      Authorization: `Bearer ${TOKEN}`,
    },
    body: formData,
  }
);
```

หากส่งไฟล์ .webp แล้วได้รับ 415 Unsupported Media Type ให้ตรวจสอบ MIME Type ของไฟล์ที่ Browser ส่งมานะ

### Get Slip

`GET /api/v1/slip/:id`

ใช้ดึงข้อมูลสลิปและ URL สำหรับแสดงรูปภาพ

```http
GET http://localhost:8080/api/v1/slip/<slip_id>
Authorization: Bearer <token>
```

Response:

```json
{
  "data": {
    "id": "d3450fff-7381-4291-9098-c9dff81de2fc",
    "status": "pending",
    "ocr_status": "completed",
    "image_url": "http://localhost:9000/...",
    "created_at": "2026-12-14T11:59:00Z"
  }
}
```

image_url เป็น Presigned URL ที่มีอายุ 1 ชั่วโมง

**OCR Status**

กรณี OCR ประมวลผลไม่สำเร็จ API อาจยังตอบ HTTP 200 

```json
{
  "ocr_status": "failed",
  "review_required": true
}
```

Frontend ควรตรวจสอบ ocr_status และ review_required ก่อนนำข้อมูลไปแสดงหรือให้ผู้ใช้ยืนยัน

---

## 7. Dashboard

### Summary

`GET /api/v1/dashboard/summary`

สรุปข้อมูลรายรับและรายจ่าย

### Cashflow

`GET /api/v1/dashboard/cashflow`

ข้อมูลกระแสเงินสดสำหรับแสดงผล Dashboard

ทั้งสอง Endpoint ต้องส่ง Authorization Header

---

## 8. API Reference

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| GET | `/health` | No | Health Check |
| POST | `/api/v1/signup` | No | สมัครสมาชิก |
| POST | `/api/v1/signin` | No | เข้าสู่ระบบ |
| GET | `/api/v1/profile` | Yes | ดูโปรไฟล์ |
| PUT | `/api/v1/profile` | Yes | แก้ไขโปรไฟล์ |
| DELETE | `/api/v1/users/:id` | Yes | ลบผู้ใช้ (Admin) |
| GET | `/api/v1/categories` | Yes | รายการหมวดหมู่ |
| POST | `/api/v1/categories` | Yes | สร้างหมวดหมู่ |
| PUT | `/api/v1/categories/:id` | Yes | แก้ไขหมวดหมู่ |
| DELETE | `/api/v1/categories/:id` | Yes | ลบหมวดหมู่ |
| POST | `/api/v1/transaction/extract` | Yes | สกัดข้อมูลธุรกรรม |
| POST | `/api/v1/transaction` | Yes | สร้างธุรกรรม |
| POST | `/api/v1/speech-to-text` | Yes | ถอดเสียง |
| POST | `/api/v1/slip` | Yes | อัปโหลดสลิป |
| GET | `/api/v1/slip/:id` | Yes | ดูข้อมูลสลิป |
| GET | `/api/v1/dashboard/summary` | Yes | สรุปรายรับ-รายจ่าย |
| GET | `/api/v1/dashboard/cashflow` | Yes | กระแสเงินสด |

---

## 9. Error Codes

| HTTP Status | Description | สาเหตุ |
|---|---|---|
| `400` | Bad Request | Request หรือไฟล์ไม่ถูกต้อง |
| `401` | Unauthorized | ไม่มี Token หรือ Token ไม่ถูกต้อง |
| `403` | Forbidden | ไม่มีสิทธิ์เข้าถึง |
| `404` | Not Found | ไม่พบข้อมูล |
| `409` | Conflict | ข้อมูลซ้ำ หรือ Category ถูกใช้งานอยู่ |
| `413` | Payload Too Large | ไฟล์ใหญ่เกินกำหนด |
| `415` | Unsupported Media Type | ประเภทไฟล์ไม่รองรับ |
| `422` | Validation Error | ข้อมูลไม่ผ่าน Validation |
| `502` | Bad Gateway | ai-service ไม่พร้อมใช้งาน |

---

## 10. Frontend Notes

- กำหนด BASE_URL ไว้ที่ API Configuration กลาง ไม่ควรกำหนดซ้ำในแต่ละ Component
- API ที่ต้อง Authentication ให้ส่ง Bearer Token ทุกครั้ง
- สำหรับ FormData ห้ามกำหนด Content-Type: multipart/form-data เอง
- ตรวจสอบ HTTP Status และ Error Response ทุกครั้ง
- สำหรับไฟล์เสียงและสลิป ควรแสดง Loading State ระหว่างประมวลผล
- Slip OCR อาจต้องให้ผู้ใช้ตรวจสอบข้อมูลก่อนยืนยันสร้าง Transaction
- Presigned Image URL มีอายุ 1 ชั่วโมง
