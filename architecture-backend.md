# Kiến trúc Backend (Go + chi + SQLC + PostgreSQL)

## Tổng quan

Go API, port `8080`. Frontend gọi qua proxy `/api` trong dev.
Backend theo **Package by Feature** (nhóm theo tính năng, không theo layer), dùng `chi` + `sqlc` + `PostgreSQL`.

## Cấu trúc

```
backend/
├── cmd/api/main.go              # entry: config, connect DB, migration, DI, start server
├── internal/
│   ├── config/config.go         # đọc config từ biến môi trường (JWT secret/TTL)
│   ├── database/
│   │   ├── postgres.go          # Connect
│   │   ├── schema/              # SQL định nghĩa bảng (CHUẨN cho sqlc & AI) — tách theo nhóm chức năng
│   │   ├── migrations/          # migration goose timestamp (YYYYMMDDHHMMSS_name.sql)
│   │   └── sqlc/                # code sinh bởi sqlc (KHÔNG sửa tay)
│   ├── middleware/              # logger, recover, Authenticate, RequirePermission
│   ├── server/                  # router.go (Huma routes) + server.go (DI, http.Server)
│   ├── feature/                 # mỗi feature 1 package
│   │   ├── user/                # handler, service, repository, routes
│   │   ├── role/                # quản lý role + permission keywords
│   │   └── auth/                # register, login, refresh, logout (JWT)
│   ├── security/                # JWT TokenManager, RBAC permission keywords
│   └── shared/                  # dùng chung: errors (apperr)
├── sql/                         # SQL query cho sqlc (-- name: ...)
├── scripts/                     # sqlc.sh, migrate.sh
├── sqlc.yaml
├── .env / .env.example
└── go.mod
```

## Luồng request

```
HTTP Request → Huma (code-first OpenAPI) → Handler → Service → Repository → SQLC Query → PostgreSQL
```

- **API**: Huma v2 (`humachi` adapter) — input/output là Go struct, validation qua struct tag, tự sinh OpenAPI spec tại `/openapi.json`, docs tại `/docs`. KHÔNG dùng swaggo annotation.
- **Auth**: JWT access (ngắn) + refresh (7 ngày, hash lưu trong `refresh_tokens`). Access token mang `uid`, `roles`, `perms` nên RBAC không cần query DB mỗi request.
- **RBAC**: role có cột `permissions TEXT[]` chứa keyword quyền (module hoặc endpoint). Role `admin` (system) không xóa được, luôn bypass mọi check. Endpoint bảo vệ bằng `middleware.Authenticate` + `middleware.RequirePermission`.

Ví dụ `GET /api/users/1`:
`UserHandler.Get → UserService.GetUser → UserRepository.GetByID → sqlc.GetUserByID → Postgres`

## Dependency Injection

Trong `cmd/api/main.go`:
```
pool → sqlc.New(pool) → user.NewRepository → user.NewService → user.NewHandler
                        → role.NewRepository → role.NewService → role.NewHandler
                        → security.NewTokenManager (JWT)
                        → auth.NewRepository → auth.NewService → auth.NewHandler
router := server.NewRouter(userHandler, roleHandler, authHandler, tm)
```

## Quy ước thêm mới

- **Migration dùng [goose](https://github.com/pressly/goose) (CLI):** file trong `internal/database/migrations/` đặt tên theo timestamp `YYYYMMDDHHMMSS_name.sql` với annotation `-- +goose Up` / `-- +goose Down`. Tạo mới bằng `scripts/migrate.sh create <name> sql`, áp dụng bằng `scripts/migrate.sh up`. App không tự migrate lúc start.
- **Thêm bảng mới:** **BẮT BUỘC** cập nhật **cả hai nơi**: `internal/database/schema/` (sqlc đọc schema từ đây — file tách theo nhóm chức năng: `users.sql`, `roles.sql`, `auth.sql`...) **và** migration goose trong `internal/database/migrations/`. Cả hai phải đồng bộ; thiếu `schema/` thì code sinh sai/thiếu bảng.
- **Thêm query:** thêm vào `sql/*.sql` với annotation `-- name: Xxx :one|:many|:exec`, rồi chạy `scripts/sqlc.sh` để sinh code.
- **Thêm endpoint:** định nghĩa Input/Output struct + gọi `huma.Register` trong `routes.go` (package feature); bảo vệ bằng middleware Huma `Authenticate` + `RequirePermission(<keyword>)`.
- **Thêm feature:** tạo package trong `internal/feature/<name>/` gồm `handler.go`, `service.go`, `repository.go`, `routes.go`; wire trong `internal/server/server.go`.
- **Không sửa tay** code trong `internal/database/sqlc/` — luôn regenerate.
- Cập nhật `go.mod` nếu thêm dependency.
