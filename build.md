รันได้ 2 แบบ

แบบเร็วสุดด้วย Docker:

cd /Users/tinnakorn/Documents/yod_project/go-auth-service
docker compose down -v
docker compose up --build

แล้วใช้งานได้ที่:

API: http://localhost:8080
Nginx: http://localhost
Prometheus: http://localhost:9090
ถ้าจะรัน API บนเครื่อง แต่ใช้ DB/Redis จาก Docker:

cd /Users/tinnakorn/Documents/yod_project/go-auth-service
cp .env.example .env
docker compose up db redis prometheus
go run ./cmd/server

ถ้ายังไม่มี .env ให้เช็กก่อนว่ามีค่าอย่างน้อยพวกนี้:

DB_HOST
DB_PORT
DB_USER
DB_PASSWORD
DB_NAME
ACCESS_TOKEN_SECRET
REFRESH_TOKEN_SECRET



Local:

cd /Users/tinnakorn/Documents/yod_project/go-auth-service
cp .env.example .env
go mod download
go run ./cmd/migrate
go run ./cmd/server