# สถาปัตยกรรม Travel Together API

## เป้าหมายของเอกสารนี้

เอกสารนี้อธิบายว่า service ถูกจัดโครงสร้างอย่างไร ความรับผิดชอบของแต่ละส่วนอยู่ตรงไหน และมี boundary อะไรที่ควรรักษาไว้เมื่อมีการพัฒนาต่อ

backend ปัจจุบันเป็น Go service แบบ modular สำหรับระบบ Travel Together โดยใช้ Gin เป็น HTTP framework, GORM เป็น ORM, PostgreSQL เป็นฐานข้อมูลหลัก, Redis แบบ optional สำหรับ cache และ Prometheus สำหรับ metrics

## ภาพรวมการทำงานของระบบ

1. process เริ่มต้นที่ `cmd/server/main.go`
2. โหลด configuration จาก environment ผ่าน `internal/config`
3. `cmd/migrate` รัน SQL migrations ก่อนที่ API จะเริ่มทำงาน
4. `internal/bootstrap/app.go` ทำหน้าที่ประกอบ logger, database, repository, service, handler, middleware, routes, cache และ observability
5. Gin router รับ request แล้วส่งผ่าน middleware ตามลำดับที่กำหนด
6. handler ของแต่ละ feature ทำ validation และ map request ไปเป็น service input
7. service ทำ business logic และเรียก repository
8. repository อ่านและเขียนข้อมูลผ่าน GORM โดยใช้ domain entity กลาง
9. shared response และ app error ช่วยแปลงผลลัพธ์ภายในให้เป็น HTTP response ที่คงรูปแบบสม่ำเสมอ

## กฎของการแบ่ง layer

dependency direction ปัจจุบันคือ:

- `handler` ขึ้นกับ `service`
- `service` ขึ้นกับ `repository`, `domain`, `shared`
- `repository` ขึ้นกับ `domain` และ GORM
- `bootstrap` เป็นจุดเดียวที่ควรสร้าง concrete implementation และประกอบ dependency เข้าด้วยกัน

สิ่งที่ควรรักษาไว้:

- อย่าใส่ business rule ลงใน handler
- อย่าใส่ HTTP-specific logic ลงใน service
- อย่าให้ repository รู้เรื่อง Gin หรือ transport payload
- shared concern ควรอยู่ใน `internal/shared`

## โครงสร้างปัจจุบันของโปรเจกต์

```text
cmd/server
  จุดเริ่มต้นของโปรเซสและ graceful shutdown

internal/bootstrap
  dependency injection และ route registration

internal/config
  runtime configuration และ default values

internal/database
  postgres connection, health check, SQL migration runner และ GORM migration helper สำหรับ test

internal/domain
  entity กลางที่ใช้ร่วมกัน

internal/modules/auth
  register, login, refresh, logout

internal/modules/profile
  อ่าน/แก้ไข profile และอัปโหลด avatar

internal/modules/trip
  trip creation, membership, itinerary

internal/modules/expense
  expenses, balances, settlements

internal/modules/chat
  trip messages

internal/repository
  repository implementation บน GORM

internal/shared
  auth, cache, middleware, pagination, responses, app errors

migrations
  SQL schema สำหรับ PostgreSQL deployment

test
  integration tests
```

## Composition Root

จุดประกอบระบบอยู่ที่ `internal/bootstrap/app.go`

หน้าที่หลัก:

- สร้าง logger
- เปิดการเชื่อมต่อ PostgreSQL
- เลือก cache implementation ระหว่าง Redis หรือ no-op
- สร้าง repository
- สร้าง service
- สร้าง handler
- register middleware
- register public และ protected routes
- expose `/healthz`, `/metrics`, `/uploads`

ถ้าจะเพิ่ม feature ใหม่ flow ที่ควรทำคือ:

1. เพิ่ม domain model ถ้าจำเป็นจริง
2. เพิ่ม repository interface และ implementation
3. เพิ่ม service
4. เพิ่ม handler
5. wire เข้า `internal/bootstrap/app.go`

## Domain Model

entity หลักอยู่ที่ `internal/domain/models.go`

entity ปัจจุบัน:

- `User`
- `RefreshToken`
- `Trip`
- `TripMember`
- `ItineraryItem`
- `Expense`
- `ExpenseSplit`
- `Settlement`
- `ChatMessage`

constant สำคัญที่มีอยู่แล้ว:

- trip visibility: `public`, `private`
- trip role: `owner`, `member`
- split mode: `equal`, `custom`
- settlement status: `completed`
- chat message type: `text`

แนวทาง:

- domain struct ควร reusable และเป็นกลางต่อ transport
- validation ที่เป็นเรื่องของ request payload ควรอยู่ใน handler/service ไม่ใช่ใน domain model โดยตรง

## ภาพรวมแต่ละโมดูล

### Auth Module

ตำแหน่ง: `internal/modules/auth`

ความรับผิดชอบ:

- สมัครสมาชิก
- login ด้วย email/password
- ออก access token และ refresh token
- rotate refresh token
- revoke refresh token ตอน logout

รายละเอียดสำคัญ:

- password hash ด้วย bcrypt
- refresh token ถูกเก็บเป็น hash ไม่เก็บ plain text
- token generation รวมศูนย์ที่ `internal/shared/authn`
- refresh token persistence เก็บ user agent และ IP metadata ไว้ด้วย

### Profile Module

ตำแหน่ง: `internal/modules/profile`

ความรับผิดชอบ:

- อ่าน profile ของ user ปัจจุบัน
- แก้ไข profile
- อัปโหลด avatar ไปเก็บใน local filesystem

รายละเอียดสำคัญ:

- avatar ถูกเสิร์ฟผ่าน `/uploads`
- implementation ปัจจุบันเก็บไฟล์บน disk
- profile read รองรับ cache

หมายเหตุเชิงระบบ:

- local filesystem เหมาะกับ development และ deployment ง่ายๆ แต่ถ้าจะ scale หลาย instance ควรย้ายไป object storage

### Trip Module

ตำแหน่ง: `internal/modules/trip`

ความรับผิดชอบ:

- create trip
- list trips พร้อม pagination และ filtering
- get trip detail
- join trip
- leave trip
- list members
- add, list, update, delete itinerary item

business rule สำคัญ:

- owner จะถูกเพิ่มเป็นสมาชิกอัตโนมัติเมื่อสร้าง trip
- private trip ต้องมี invite code ที่ถูกต้องจึงจะ join ได้
- owner ยังไม่สามารถ leave trip ได้จนกว่าจะมี feature transfer ownership
- itinerary ทุก action ต้องเป็นสมาชิกของ trip
- end time ของ itinerary ต้องไม่ก่อน start time

### Expense Module

ตำแหน่ง: `internal/modules/expense`

ความรับผิดชอบ:

- create expense
- list expenses
- calculate balances
- suggest settlements
- record settlements
- list settlements

business rule สำคัญ:

- มีเฉพาะสมาชิก trip เท่านั้นที่ดูและสร้าง expense ได้
- split แบบ `equal` จะกระจาย remainder ให้อัตโนมัติ
- split แบบ `custom` ต้องรวมยอดตรงกับ expense total เป๊ะ
- balances คำนวณจาก expenses, splits และ completed settlements

logic การคำนวณ balance ปัจจุบัน:

- payer ได้เครดิตเต็มจำนวน
- participant แต่ละคนถูกหักตาม share ของตัวเอง
- completed settlement จะ offset balance
- suggested settlement สร้างแบบ greedy โดย match creditor กับ debtor

### Chat Module

ตำแหน่ง: `internal/modules/chat`

ความรับผิดชอบ:

- create trip-scoped text message
- list messages พร้อม pagination

business rule สำคัญ:

- เฉพาะสมาชิก trip เท่านั้นที่อ่านและส่งข้อความได้
- implementation ปัจจุบันเป็น REST-based ยังไม่ใช่ WebSocket

## Shared Components

### App Error

ตำแหน่ง: `internal/shared/apperror`

หน้าที่:

- ให้ typed application error ที่มี HTTP status และ stable error code
- ลดความซ้ำซ้อนใน handler

### Response Helpers

ตำแหน่ง: `internal/shared/response`

หน้าที่:

- ทำให้ JSON response ของ success, metadata และ error มีรูปแบบสม่ำเสมอ

### Pagination

ตำแหน่ง: `internal/shared/pagination`

หน้าที่:

- parse `page` และ `limit`
- clamp ค่าที่ผิดปกติ
- สร้าง pagination metadata กลาง

### JWT

ตำแหน่ง: `internal/shared/authn`

หน้าที่:

- generate access/refresh token pair
- parse และ validate claims
- hash refresh token ก่อน persist ลงฐานข้อมูล

### Cache

ตำแหน่ง: `internal/shared/cache`

หน้าที่:

- นิยาม cache abstraction กลาง
- ให้ feature code ใช้ cache โดยไม่ผูกติดกับ Redis client โดยตรง
- มี `NoopCache` สำหรับ local/test

### Middleware

ตำแหน่ง: `internal/shared/middleware`

middleware ที่มีตอนนี้:

- request ID
- structured request logging
- centralized error handling
- auth middleware ด้วย access token
- rate limiting ตาม client IP
- Prometheus HTTP metrics

ลำดับ middleware ปัจจุบันใน bootstrap คือ:

1. recovery
2. request ID
3. logging
4. error handler
5. rate limit
6. metrics
7. auth สำหรับ protected group ใต้ `/api/v1`

ถ้าจะเปลี่ยนลำดับ ต้องเช็กผลกระทบกับ logging, status reporting และ error handling ด้วย

## Persistence Strategy

ปัจจุบันมี 2 รูปแบบที่ทำงานคู่กัน:

- `internal/database/migrate.go` ใช้สำหรับ test-oriented GORM setup และ in-memory validation แบบง่าย
- `internal/database/sql_migrations.go` ร่วมกับ `cmd/migrate` เป็น production migration path
- `migrations/001_initial_schema.sql` เป็น explicit SQL schema สำหรับ deployment และการสื่อสารกับทีม infra

แนวทาง:

- ถ้ามี schema change ต้องอัปเดตทั้ง domain model และ migration strategy ให้สอดคล้องกัน
- API process ไม่ควร mutate schema ตอน startup

## Configuration Model

ตำแหน่ง: `internal/config/config.go`

config ปัจจุบันรองรับ:

- app identity และ environment
- listen port และ base URL
- PostgreSQL connection settings
- JWT secrets และ TTLs
- rate limit settings
- upload path
- Redis settings
- Prometheus toggle
- log level
- graceful shutdown timeout
- trusted proxies

แนวทาง:

- ถ้าจะเพิ่ม config ใหม่ ให้เพิ่มที่ `internal/config/config.go` และ `.env.example`
- อย่า hardcode environment-specific value ใน feature module

## Routing Model

public routes:

- `/api/v1/auth/*`
- `/healthz`
- `/metrics` ถ้าเปิดใช้งาน
- `/uploads/*`

protected routes:

- profile
- trip
- expense
- chat

แนวทาง:

- route ที่ต้องใช้ authenticated user ควรอยู่ใน protected group ที่ bootstrap
- ใช้ accessor จาก shared auth middleware แทนการ parse token ซ้ำใน handler

## Testing Strategy

test ปัจจุบันแบ่งเป็น:

- unit test: `internal/modules/expense/service_test.go`
- integration test: `test/api_integration_test.go`

สิ่งที่ cover แล้ว:

- split logic validation
- settlement suggestion logic
- happy path แบบ end-to-end ครอบคลุม auth, profile, trip, itinerary, expense, balances และ chat

พื้นที่ที่ควรเพิ่ม test ต่อ:

- edge case ของ refresh/logout
- failure case ของ private trip invite code
- avatar upload validation
- settlement permission และ invalid amount
- pagination และ filtering behavior

## Operational Notes

### Logging

- ใช้ `log/slog`
- runtime output เป็น JSON
- request log มี request ID, method, path, status, client IP และ duration

### Metrics

- metrics เปิดที่ `/metrics`
- มี request count และ latency instrumentation ที่ middleware level

### Rate Limiting

- limiter ปัจจุบันเป็น in-memory และ key ตาม client IP
- ใช้งานได้ดีใน single instance แต่ยังไม่เหมาะกับ distributed deployment
- ถ้าจะ scale หลาย instance ควรย้ายไป Redis หรือ gateway level

### Caching

cache ที่ใช้ตอนนี้กับ:

- profile reads
- trip details
- balance calculations

ถ้ามี write path ใหม่ ต้องระวัง invalidate cache key ที่เกี่ยวข้องด้วย

### File Uploads

- avatar ถูกเก็บใต้ upload directory ที่ config กำหนด
- reverse proxy และ container deployment ต้อง expose path นี้ให้สอดคล้องกัน

## กติกาเวลาขยายระบบ

เมื่อจะเพิ่ม feature ใหม่:

1. ตัดสินใจก่อนว่าจะอยู่ใน module เดิมหรือควรแยก module ใหม่
2. เพิ่มหรือขยาย domain model เท่าที่จำเป็นจริง
3. เพิ่ม repository method สำหรับ persistence concern
4. ใส่ business rule ใน service
5. ให้ handler จัดการเฉพาะ transport validation และ response mapping
6. register feature ที่ `internal/bootstrap/app.go`
7. เพิ่ม unit test สำหรับ business logic และ integration test สำหรับ HTTP flow
8. อัปเดต `README.md` และ onboarding docs ถ้า workflow หรือ contract เปลี่ยน

## Tradeoff ที่มีอยู่ตอนนี้

1. local avatar storage เรียบง่าย แต่ไม่เหมาะกับ multi-instance deployment
2. in-memory rate limiting ไม่รองรับ cluster
3. runtime auto-migrate สะดวกใน development แต่ยังควรถูกแทนหรือเสริมด้วย formal migrations ใน deployment pipeline
4. chat ยังเป็น REST-only ไม่มี realtime delivery
5. balance calculation ทำ on-demand ถ้าข้อมูลโตมากอาจต้อง optimize เพิ่ม

## คำสั่งตรวจสอบมาตรฐานหลังแก้ backend

```bash
go mod tidy
gofmt -w $(find . -name '*.go' -not -path './build/*')
go test ./...
```