
-----

# 🛡️ Go Auth Service

ระบบจัดการการลงทะเบียนและเข้าสู่ระบบ (Authentication Service) ประสิทธิภาพสูง พัฒนาด้วยภาษา **Go** พร้อมสถาปัตยกรรมที่รองรับการขยายตัว

## 🏗️ สถาปัตยกรรม (Architecture)

โปรเจกต์นี้ใช้การแบ่ง Layer เพื่อแยกความรับผิดชอบของโค้ด (Separation of Concerns):

  * **Handler Layer**: จัดการ HTTP Request/Response (Gin Framework)
  * **Service Layer**: บรรจุ Business Logic การตรวจสอบเงื่อนไข และการจัดการ Token
  * **Repository/Database Layer**: สื่อสารกับ PostgreSQL ผ่าน GORM
  * **Pkg (Utility)**: ฟังก์ชันเสริมสำหรับการ Hash รหัสผ่านและสร้าง JWT

-----

## 🛠️ เทคโนโลยีที่ใช้ (Tech Stack)

| ส่วนประกอบ | เทคโนโลยี | รายละเอียด |
| :--- | :--- | :--- |
| **Language** | Go 1.25+ | ภาษาหลักที่ใช้พัฒนา |
| **API Framework** | [Gin](https://github.com/gin-gonic/gin) | HTTP Web Framework ที่รวดเร็ว |
| **Database** | PostgreSQL 15 | ระบบจัดการฐานข้อมูลหลัก |
| **ORM** | [GORM](https://gorm.io/) | เครื่องมือจัดการ Database Schema และ Query |
| **Security** | bcrypt | สำหรับการทำ Password Hashing |
| **Auth** | JWT | มาตรฐาน Token-based Authentication |

-----

## 📁 โครงสร้างโปรเจกต์ (Project Structure)

```text
go-auth-service/
├── cmd/
│   └── server/          # จุดเริ่มต้นของแอปพลิเคชัน (main.go)
├── internal/            # โค้ดภายในที่ไม่ต้องการให้แพ็คเกจอื่นนำไปใช้
│   ├── config/          # การจัดการ Configuration และ Environment
│   ├── database/        # การเชื่อมต่อ PostgreSQL
│   ├── handler/         # HTTP Handlers (Controller)
│   ├── middleware/      # JWT Validation & CORS
│   ├── models/          # GORM Structs (User, RefreshToken)
│   └── service/         # Business Logic Layer
├── pkg/                 # Utilities ที่แชร์ไปใช้ที่อื่นได้
│   ├── hash/            # Bcrypt hashing logic
│   └── token/           # JWT generation logic
├── docker-compose.yml   # สำหรับรันแอปและฐานข้อมูล
└── .env.example         # ไฟล์ตัวอย่างการตั้งค่า
```

-----

## 🚀 เริ่มต้นใช้งาน (Getting Started)

### 1\. การเตรียมตัว (Prerequisites)

  * ติดตั้ง **Go 1.25.0** ขึ้นไป
  * ติดตั้ง **Docker & Docker Compose** (แนะนำ)

### 2\. การติดตั้งและรันด้วย Docker

วิธีที่เร็วที่สุดในการรันระบบพร้อมฐานข้อมูล:

```bash
# Clone โปรเจกต์
git clone <repo-url>
cd go-auth-service

# คัดลองไฟล์ตั้งค่า
cp .env.example .env

# รันระบบด้วย Docker Compose
docker-compose up -d
```

*API จะพร้อมใช้งานที่: `http://localhost:8080`*

### 3\. การรันบน Local (Manual)

หากต้องการรันเองโดยไม่ใช้ Docker:

1.  สร้างฐานข้อมูลใน PostgreSQL ชื่อ `authdb`
2.  ตั้งค่า Environment Variables ใน `.env`
3.  รันคำสั่ง:

<!-- end list -->

```bash
go mod download
go run cmd/server/main.go
```

-----

## 📤 รายละเอียด API (API Endpoints)

### 1\. ลงทะเบียน (Register)

`POST /register` - สร้างบัญชีผู้ใช้ใหม่

**Request Body:**

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

### 2\. เข้าสู่ระบบ (Login)

`POST /login` - ตรวจสอบสิทธิ์และรับ Token

**Response (200 OK):**

```json
{
  "user_id": 1,
  "access_token": "eyJhbGci...",
  "refresh_token": "a1b2c3d4..."
}
```

> **Note:** Access Token (15 นาที) | Refresh Token (7 วัน)

### 3\. ออกจากระบบ (Logout)

`POST /logout` - ยกเลิกการใช้งาน Refresh Token

-----

## 🔐 มาตรฐานความปลอดภัย

  * **Password Security:** ใช้ `bcrypt` ในการ Hash รหัสผ่านก่อนลง Database
  * **Token Management:** เก็บ Refresh Token ลงฐานข้อมูลเพื่อให้สามารถทำ **Revoke (ยกเลิกสิทธิ์)** ได้ทันทีเมื่อมีการ Logout
  * **Environment Safety:** เก็บข้อมูลสำคัญ (Secret Key) ไว้ในไฟล์ `.env` เท่านั้น

-----

## 🔄 ขั้นตอนการทำงาน (Workflows)

1.  **Register:** รับ Password → Hash (Bcrypt) → บันทึกลง PostgreSQL
2.  **Login:** ตรวจสอบรหัสผ่าน → สร้าง Access Token (JWT) → สร้าง Refresh Token (UUID/Random) → บันทึก Refresh Token → ส่งกลับให้ Client
3.  **Logout:** รับ Refresh Token จาก Client → ลบข้อมูล Token นั้นออกจากฐานข้อมูล

-----

## ⚠️ การพัฒนาในอนาคต (Roadmap)

  * [ ] ระบบขอ Access Token ใหม่ด้วย Refresh Token (Refresh Endpoint)
  * [ ] ระบบยืนยันตัวตนผ่าน Email
  * [ ] การจำกัดจำนวนครั้งในการเรียกใช้ API (Rate Limiting)
  * [ ] การจัดการบทบาทผู้ใช้ (RBAC)

-----

**License:** [MIT](https://www.google.com/search?q=LICENSE)