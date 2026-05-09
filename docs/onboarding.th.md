# คู่มือเริ่มต้นสำหรับนักพัฒนา Travel Together API

## เป้าหมาย

เอกสารนี้สำหรับคนที่เพิ่งเปิด repository แล้วต้องการ run, เข้าใจ, debug และพัฒนาต่อ backend อย่างปลอดภัย

ถ้ามีเวลาแค่ 15 นาที ให้อ่านตามลำดับนี้:

1. `README.md`
2. `docs/architecture.th.md` หรือ `docs/architecture.md`
3. `internal/bootstrap/app.go`
4. module ที่กำลังจะเข้าไปแก้

## สิ่งที่ต้องมีล่วงหน้า

- Go 1.25+
- Docker และ Docker Compose
- PostgreSQL ถ้าจะรันแบบไม่ใช้ Docker
- Redis ถ้าต้องการทดสอบพฤติกรรม cache แบบจริง

## ขั้นตอน setup ครั้งแรก

1. คัดลอก env file

```bash
cp .env.example .env
```

2. ดาวน์โหลด dependency

```bash
go mod download
go run ./cmd/migrate
```

3. สตาร์ตระบบ

ทางเลือก A: รันทุกอย่างด้วย Docker

```bash
docker compose up --build
```

ทางเลือก B: รัน infra แยก แล้วรัน API บนเครื่อง

```bash
docker compose up db redis prometheus
```

จากนั้นเปิดอีก terminal แล้วรัน:

```bash
go run ./cmd/server
```

## สิ่งต่างๆ เริ่มทำงานจากตรงไหน

- API entrypoint: `cmd/server/main.go`
- production migration entrypoint: `cmd/migrate/main.go`
- dependency wiring: `internal/bootstrap/app.go`
- PostgreSQL schema: `migrations/001_initial_schema.sql`
- GORM automigrate: `internal/database/migrate.go`
- integration test: `test/api_integration_test.go`

## URL พื้นฐานที่ใช้บ่อย

- API: `http://localhost:8080`
- Nginx: `http://localhost`
- Prometheus: `http://localhost:9090`
- Health: `http://localhost:8080/healthz`
- Metrics: `http://localhost:8080/metrics`

## ทัวร์ repo แบบเร็ว

### `cmd/server`

มี logic สำหรับ startup ของ process และ graceful shutdown

### `internal/bootstrap`

เป็นไฟล์ที่ควรอ่านถ้าต้องการเข้าใจระบบเร็วที่สุด เพราะจะเห็น:

- dependency ที่ระบบใช้
- middleware ที่รันอยู่
- route ไหนเป็น public หรือ protected
- repository และ service implementation ที่ถูกต่อใช้งานจริง

### `internal/modules`

เป็นพื้นที่หลักของ business logic โดยแยกตาม feature

ใช้ rule นี้เวลาไล่โค้ด:

- ถ้าจะแก้ request/response behavior ให้เริ่มที่ handler
- ถ้าจะแก้ business rule ให้เริ่มที่ service
- ถ้าจะแก้ query หรือ persistence ให้เริ่มที่ repository

### `internal/shared`

ควรมองหาของใช้ร่วมที่นี่ก่อนจะสร้าง utility ใหม่กระจัดกระจาย

จะเจอเรื่อง:

- auth และ JWT
- cache integration
- middleware
- pagination helpers
- response shape
- app-level errors

## ลำดับการอ่านตามงานที่ต้องแก้

ถ้าจะแก้ auth:

1. `internal/modules/auth/handler.go`
2. `internal/modules/auth/service.go`
3. `internal/shared/authn/jwt.go`
4. `internal/repository/user_repository.go`

ถ้าจะแก้ trip หรือ itinerary:

1. `internal/modules/trip/handler.go`
2. `internal/modules/trip/service.go`
3. `internal/repository/trip_repository.go`
4. `internal/domain/models.go`

ถ้าจะแก้ expense หรือ balances:

1. `internal/modules/expense/handler.go`
2. `internal/modules/expense/service.go`
3. `internal/repository/expense_repository.go`
4. `internal/modules/expense/service_test.go`

ถ้าจะแก้ profile หรือ upload:

1. `internal/modules/profile/handler.go`
2. `internal/modules/profile/service.go`
3. `internal/repository/user_repository.go`

ถ้าจะแก้ chat:

1. `internal/modules/chat/handler.go`
2. `internal/modules/chat/service.go`
3. `internal/repository/chat_repository.go`

## Workflow มาตรฐานเวลาจะแก้ระบบ

1. ระบุให้ชัดว่า behavior นี้อยู่ใน module ไหน
2. ถ้าเป็น business logic ให้เริ่มจาก service
3. ถ้า data access ต้องเปลี่ยน ค่อยขยาย repository
4. ถ้า request/response เปลี่ยน ค่อยแก้ handler validation และ mapping
5. เพิ่มหรือแก้ test
6. รัน formatting และ tests
7. อัปเดต docs ถ้า API contract หรือ developer workflow เปลี่ยน

## คำสั่ง validation ที่ควรรันก่อนส่งงาน

```bash
go mod tidy
gofmt -w $(find . -name '*.go' -not -path './build/*')
go test ./...
```

## Middleware ที่ระบบใช้ตอนนี้

- recovery
- request ID generation
- structured logging
- centralized error handling
- in-memory rate limiting
- Prometheus metrics
- JWT auth บน protected routes

เวลา debug อย่าเพิ่งสมมติว่า handler ผิด ให้เช็ก middleware interaction ก่อนเสมอ

## Environment Variables ที่ใช้บ่อย

- `APP_PORT`
- `BASE_URL`
- `DB_HOST`
- `DB_PORT`
- `DB_USER`
- `DB_PASSWORD`
- `DB_NAME`
- `ACCESS_TOKEN_SECRET`
- `REFRESH_TOKEN_SECRET`
- `UPLOAD_DIR`
- `REDIS_ADDR`
- `PROMETHEUS_ENABLED`
- `LOG_LEVEL`

ถ้าจะเพิ่ม env ใหม่:

1. เพิ่มใน `internal/config/config.go`
2. เพิ่มใน `.env.example`
3. ถ้ากระทบ local setup หรือ deployment ให้เขียนเพิ่มใน `README.md`

## วิธีเพิ่ม endpoint ใหม่

checklist แบบสั้น:

1. เพิ่ม request binding และ response mapping ใน handler ของ module
2. เพิ่มหรือขยาย service method
3. เพิ่ม repository methods ถ้ามี persistence change
4. register route ใน `internal/bootstrap/app.go`
5. เพิ่ม tests
6. อัปเดต `README.md` ถ้า endpoint นี้เป็น public-facing

## วิธีเพิ่ม module ใหม่

ถ้า feature ใหญ่พอที่จะมี module แยก:

1. สร้าง `internal/modules/<feature>/handler.go`
2. สร้าง `internal/modules/<feature>/service.go`
3. เพิ่ม repository methods หรือ repository file ใหม่ใต้ `internal/repository`
4. เพิ่ม domain model เมื่อข้อมูลนั้นเป็น concept ที่ใช้ร่วมจริง
5. wire repository, service และ handler ใน `internal/bootstrap/app.go`
6. เพิ่มทั้ง unit test และ integration test ถ้ามี HTTP endpoint

## วิธี debug ปัญหาที่เจอบ่อย

### API สตาร์ตไม่ขึ้น

เช็ก:

- ค่าใน `.env`
- การเชื่อมต่อ PostgreSQL
- port ถูกใช้งานอยู่หรือไม่
- log จาก startup path ใน `cmd/server/main.go`

### Auth ขึ้น unauthorized ตลอด

เช็ก:

- รูปแบบ header `Authorization: Bearer <token>`
- ค่า access token secret และ refresh token secret
- route นั้นอยู่ใน protected group หรือไม่
- logic การ parse token ใน `internal/shared/authn/jwt.go`

### Balance ดูไม่ถูกต้อง

เช็ก:

- member list ของ trip
- split mode ว่าเป็น equal หรือ custom
- expense split rows ที่ถูก persist จริง
- completed settlements ที่ถูก apply ไปแล้ว
- unit test ใน `internal/modules/expense/service_test.go`

### Trip cache ดู stale

เช็ก write path ที่เกี่ยวข้อง เช่น:

- trip join
- trip leave
- itinerary create/update/delete

ถ้าเพิ่ม write path ใหม่ ต้อง invalidate cache key ที่เกี่ยวข้องด้วย

### Avatar upload ใช้ได้บน local แต่พังบน container

เช็ก:

- `UPLOAD_DIR`
- Docker volume mapping ของ uploads
- Nginx proxy หรือ static path exposure
- file permission ใน container

## สิ่งที่ควรรักษาไว้

1. Handler ต้องบางและ transport-focused
2. Service ต้องเป็นเจ้าของ business rules
3. Repository ต้องทำ persistence เท่านั้น
4. Refresh token ต้องถูก hash ก่อนเก็บ
5. Protected routes ต้องพึ่ง shared auth middleware
6. README, env template และ runtime behavior ต้องสอดคล้องกัน

## จุดที่ควรพัฒนาต่อ

1. ย้าย avatar storage ไป object storage
2. เปลี่ยน in-memory rate limiting เป็น Redis-backed หรือไปทำที่ gateway
3. เพิ่ม ownership transfer ของ trip
4. ใช้ formal DB migration tooling แทนการพึ่ง auto-migrate อย่างเดียว
5. เพิ่ม realtime chat ผ่าน WebSocket หรือ pub/sub
6. เพิ่ม test ฝั่ง failure case และ permission boundary

## Checklist ก่อนส่งต่อให้คนถัดไป

1. รัน `go run ./cmd/migrate` เมื่อกำลัง bootstrap local database ใหม่หรือมี schema change
2. ตรวจให้แน่ใจว่า `go test ./...` ผ่าน
3. อัปเดต `README.md` ถ้า public setup หรือ API usage เปลี่ยน
4. อัปเดต `docs/architecture.md` และ `docs/architecture.th.md` ถ้า architectural boundary เปลี่ยน
5. อัปเดต onboarding guide ถ้า developer workflow เปลี่ยน
6. ระบุ env vars ใหม่, migrations ใหม่ หรือ operational dependency ใหม่ไว้ใน PR หรือ release note