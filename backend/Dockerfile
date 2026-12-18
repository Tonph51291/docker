# ---- Stage 1: build ----
FROM golang:1.26-alpine AS build
WORKDIR /src

# Copy go.mod/go.sum trước để Docker cache layer tải dependency
COPY go.mod go.sum ./
RUN go mod download

# Sau đó mới copy source (đổi code không làm tải lại dependency)
COPY . .
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api

# ---- Stage phụ: chạy migration bằng goose (chỉ build khi compose gọi target này) ----
FROM golang:1.26-alpine AS goose-build
RUN CGO_ENABLED=0 go install github.com/pressly/goose/v3/cmd/goose@v3.26.0

FROM alpine:3.20 AS migrate
COPY --from=goose-build /go/bin/goose /usr/local/bin/goose
COPY internal/database/migrations /migrations
ENTRYPOINT ["goose", "-dir", "/migrations"]
CMD ["up"]

# ---- Stage 2: chạy ----
FROM alpine:3.20
# Chạy bằng user thường, không dùng root
RUN adduser -D -u 10001 app
USER app
COPY --from=build /out/api /api
EXPOSE 8080
CMD ["/api"]
