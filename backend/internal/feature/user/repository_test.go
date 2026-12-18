package user

// =============================================================================
// repository_test.go — INTEGRATION TEST cho postgresRepository (DB THẬT)
//
// Khác unit test: test này nói chuyện với Postgres thật nên CHỈ CHẠY khi có
// biến môi trường TEST_DATABASE_URL (nếu không có sẽ tự SKIP).
//
//   TEST_DATABASE_URL=postgres://user:pass@localhost:5432/app_test?sslmode=disable \
//     go test ./internal/feature/user/ -run Postgres -v
//
// DB test phải ĐÃ chạy migration (bảng users tồn tại). Test sẽ XOÁ sạch bảng
// users trước khi chạy => KHÔNG trỏ vào DB có dữ liệu thật.
// =============================================================================

import (
	"context"
	"errors"
	"os"
	"testing"

	"backend/internal/database"
	"backend/internal/database/sqlc"
	"backend/internal/shared/apperr"
)

// newPostgresRepo kết nối DB test, dọn bảng users, trả về repo thật.
func newPostgresRepo(t *testing.T) Repository {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("bỏ qua: chưa đặt TEST_DATABASE_URL")
	}
	ctx := context.Background()
	pool, err := database.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "TRUNCATE users RESTART IDENTITY"); err != nil {
		t.Fatalf("dọn bảng users: %v", err)
	}
	return NewRepository(sqlc.New(pool))
}

// TestPostgresRepository_CreateAndGet: tạo user rồi đọc lại bằng ID và email.
// Kiểm tra: DB tự gán ID, created_at, và email tra được.
func TestPostgresRepository_CreateAndGet(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	created, err := repo.Create(ctx, "a@b.com", "An")
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != 1 || created.CreatedAt.IsZero() {
		t.Errorf("got %+v; want id=1 và created_at có giá trị", created)
	}

	byID, err := repo.GetByID(ctx, created.ID)
	if err != nil || byID.Email != "a@b.com" {
		t.Errorf("GetByID = %+v, %v", byID, err)
	}
	byEmail, err := repo.GetByEmail(ctx, "a@b.com")
	if err != nil || byEmail.ID != created.ID {
		t.Errorf("GetByEmail = %+v, %v", byEmail, err)
	}
}

// TestPostgresRepository_NotFound: không có dòng nào → pgx.ErrNoRows
// phải được đổi thành apperr.ErrNotFound (để handler trả 404).
func TestPostgresRepository_NotFound(t *testing.T) {
	repo := newPostgresRepo(t)

	if _, err := repo.GetByID(context.Background(), 999); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("GetByID err = %v; want ErrNotFound", err)
	}
	if _, err := repo.GetByEmail(context.Background(), "none@x.com"); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("GetByEmail err = %v; want ErrNotFound", err)
	}
}

// TestPostgresRepository_DuplicateEmail: UNIQUE(email) bị vi phạm → lỗi Postgres
// 23505 phải được đổi thành apperr.ErrConflict (để handler trả 409).
func TestPostgresRepository_DuplicateEmail(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()
	if _, err := repo.Create(ctx, "a@b.com", "An"); err != nil {
		t.Fatal(err)
	}

	_, err := repo.Create(ctx, "a@b.com", "An 2")

	if !errors.Is(err, apperr.ErrConflict) {
		t.Errorf("err = %v; want ErrConflict", err)
	}
}

// TestPostgresRepository_List: danh sách rỗng phải là [] (không phải nil),
// và có dữ liệu thì trả đúng thứ tự theo ID.
func TestPostgresRepository_List(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()

	empty, err := repo.List(ctx)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty = %#v, %v; want [] không nil", empty, err)
	}

	repo.Create(ctx, "a@b.com", "An")
	repo.Create(ctx, "c@d.com", "Chi")
	users, _ := repo.List(ctx)
	if len(users) != 2 || users[0].Name != "An" || users[1].Name != "Chi" {
		t.Errorf("got %+v", users)
	}
}

// TestPostgresRepository_Update kiểm tra query UpdateUser dùng COALESCE:
//   - chỉ truyền name  → name đổi, email GIỮ NGUYÊN
//   - id không tồn tại → ErrNotFound
//   - đổi sang email đã có → ErrConflict (UNIQUE vi phạm)
func TestPostgresRepository_Update(t *testing.T) {
	repo := newPostgresRepo(t)
	ctx := context.Background()
	repo.Create(ctx, "a@b.com", "An")
	repo.Create(ctx, "c@d.com", "Chi")

	newName := "Anh"
	u, err := repo.Update(ctx, 1, nil, &newName)
	if err != nil || u.Name != "Anh" || u.Email != "a@b.com" {
		t.Errorf("Update name = %+v, %v; want name=Anh email giữ nguyên", u, err)
	}

	if _, err := repo.Update(ctx, 999, nil, &newName); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("id lạ: err = %v; want ErrNotFound", err)
	}

	dup := "c@d.com"
	if _, err := repo.Update(ctx, 1, &dup, nil); !errors.Is(err, apperr.ErrConflict) {
		t.Errorf("email trùng: err = %v; want ErrConflict", err)
	}
}
