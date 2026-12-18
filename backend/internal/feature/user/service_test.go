package user

// =============================================================================
// service_test.go — UNIT TEST CHO TẦNG SERVICE (logic nghiệp vụ)
//
// Luồng thật:   Handler → Service → Repository → DB
// Luồng ở đây:  Test    → Service → fakeRepo      (repo giả, không có DB)
//
// Mục đích: kiểm tra Service xử lý đúng:
//   - validate input (id, email, tên)
//   - chuẩn hoá dữ liệu (email → chữ thường, cắt khoảng trắng)
//   - ánh xạ kết quả của repo thành lỗi nghiệp vụ (ErrNotFound, ErrConflict...)
//
// Các hàm Service được test nằm trong service.go:
//   GetUser, ListUsers, CreateUser
// =============================================================================

import (
	"context"
	"errors"
	"testing"

	"backend/internal/shared/apperr"
)

// fakeRepo là repository GIẢ, thỏa interface Repository (khai báo ở service.go).
// Mỗi test tự gán hàm getByID / getByEmail để quyết định repo "trả về gì",
// nhờ đó giả lập được mọi tình huống (có user, không có user, lỗi DB...).
// Field `created` ghi lại các user đã được Create để test kiểm tra sau.
type fakeRepo struct {
	getByID    func(id int64) (User, error)
	getByEmail func(email string) (User, error)
	created    []User
	updated    bool // ghi nhận Update có được gọi không
}

// GetByID: trả về kết quả do test cấu hình qua field getByID.
// Service.GetUser gọi hàm này.
func (f *fakeRepo) GetByID(_ context.Context, id int64) (User, error) {
	return f.getByID(id)
}

// GetByEmail: nếu test không cấu hình thì mặc định "chưa có email này"
// (ErrNotFound) — tức là email hợp lệ để tạo mới.
// Service.CreateUser gọi hàm này để kiểm tra email trùng.
func (f *fakeRepo) GetByEmail(_ context.Context, e string) (User, error) {
	if f.getByEmail == nil {
		return User{}, apperr.ErrNotFound
	}
	return f.getByEmail(e)
}

// List: trả về những user đã tạo qua Create.
// Service.ListUsers gọi hàm này.
func (f *fakeRepo) List(context.Context) ([]User, error) { return f.created, nil }

// Create: giả lập lưu DB — gán ID tự tăng rồi ghi vào f.created.
// Service.CreateUser gọi hàm này sau khi validate xong.
func (f *fakeRepo) Create(_ context.Context, email, name string) (User, error) {
	u := User{ID: int64(len(f.created) + 1), Email: email, Name: name}
	f.created = append(f.created, u)
	return u, nil
}

// Update: giả lập sửa — trả về User mang giá trị mới, và đánh dấu đã được gọi.
// Service.UpdateUser gọi hàm này sau khi qua hết các bước kiểm tra.
func (f *fakeRepo) Update(_ context.Context, id int64, email, name *string) (User, error) {
	f.updated = true
	u := User{ID: id}
	if email != nil {
		u.Email = *email
	}
	if name != nil {
		u.Name = *name
	}
	return u, nil
}

// TestGetUser kiểm tra Service.GetUser (service.go).
// Route liên quan: GET /api/users/{id} → Handler.Get → Service.GetUser.
//
// 3 tình huống:
//  1. repo tìm thấy         → trả user đúng ID
//  2. repo báo ErrNotFound  → service trả nguyên lỗi (handler sẽ đổi thành 404)
//  3. id <= 0               → service từ chối NGAY, không hỏi repo (ErrInvalid)
func TestGetUser(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		repoErr error // lỗi mà repo giả sẽ trả về
		wantErr error // lỗi mà service phải trả ra
	}{
		{"tìm thấy", 1, nil, nil},
		{"không tồn tại", 99, apperr.ErrNotFound, apperr.ErrNotFound},
		{"id không hợp lệ", 0, nil, apperr.ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Repo giả: luôn trả User{ID: id} kèm lỗi theo cấu hình của case.
			svc := NewService(&fakeRepo{getByID: func(id int64) (User, error) {
				return User{ID: id}, tc.repoErr
			}})

			u, err := svc.GetUser(context.Background(), tc.id)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v; want %v", err, tc.wantErr)
			}
			if err == nil && u.ID != tc.id {
				t.Errorf("ID = %d; want %d", u.ID, tc.id)
			}
		})
	}
}

// TestListUsers kiểm tra Service.ListUsers (service.go).
// Route liên quan: GET /api/users → Handler.List → Service.ListUsers.
//
// Service chỉ chuyển tiếp danh sách từ repo, nên test xác nhận:
// repo có 2 user thì service trả đúng 2 user.
func TestListUsers(t *testing.T) {
	repo := &fakeRepo{created: []User{{ID: 1, Name: "An"}, {ID: 2, Name: "Chi"}}}

	users, err := NewService(repo).ListUsers(context.Background())

	if err != nil {
		t.Fatalf("err = %v; want nil", err)
	}
	if len(users) != 2 {
		t.Errorf("len = %d; want 2", len(users))
	}
}

// TestCreateUser kiểm tra Service.CreateUser (service.go).
// Route liên quan: POST /api/users → Handler.Create → Service.CreateUser.
//
// Đây là hàm có nhiều logic nhất, 4 tình huống:
//  1. hợp lệ        → email được chuẩn hoá "  Bob@Mail.COM " → "bob@mail.com"
//  2. email sai     → thiếu '@'      → ErrInvalid (handler đổi thành 400)
//  3. thiếu tên     → tên toàn space → ErrInvalid
//  4. email trùng   → repo báo đã có → ErrConflict (handler đổi thành 409)
//
// Với các case lỗi, test còn kiểm tra repo.Create KHÔNG bị gọi
// (không được lưu dữ liệu sai vào DB).
func TestCreateUser(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		userName  string
		existing  bool   // true = repo giả báo "email này đã tồn tại"
		wantErr   error  // lỗi service phải trả (nil = thành công)
		wantEmail string // email mong đợi sau khi chuẩn hoá
	}{
		{"hợp lệ, chuẩn hoá email", "  Bob@Mail.COM ", "Bob", false, nil, "bob@mail.com"},
		{"email sai", "bob", "Bob", false, apperr.ErrInvalid, ""},
		{"thiếu tên", "bob@mail.com", "  ", false, apperr.ErrInvalid, ""},
		{"email trùng", "bob@mail.com", "Bob", true, apperr.ErrConflict, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{}
			if tc.existing {
				// Giả lập: GetByEmail tìm thấy user → email đã bị dùng.
				repo.getByEmail = func(string) (User, error) { return User{ID: 1}, nil }
			}

			u, err := NewService(repo).CreateUser(context.Background(), tc.email, tc.userName)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v; want %v", err, tc.wantErr)
			}
			if err == nil && u.Email != tc.wantEmail {
				t.Errorf("email = %q; want %q", u.Email, tc.wantEmail)
			}
			if err != nil && len(repo.created) != 0 {
				t.Error("không được gọi Create khi có lỗi")
			}
		})
	}
}

// strPtr tạo con trỏ tới string — cho gọn khi viết bảng test
// (field tuỳ chọn của UpdateUser là *string, nil = "không sửa").
func strPtr(s string) *string { return &s }

// TestUpdateUser kiểm tra Service.UpdateUser (③ TẦNG SERVICE của luồng sửa).
// Route liên quan: PUT /api/users/{id} → Handler.Update → Service.UpdateUser.
//
// Service lo các luật mà tag/Resolve của Huma không làm được:
//  1. sửa tên                  → thành công, tên được cắt khoảng trắng
//  2. sửa email                → thành công, email được chuẩn hoá chữ thường
//  3. đổi sang email của NGƯỜI KHÁC → ErrConflict (handler đổi thành 409)
//  4. gửi lại email của CHÍNH MÌNH  → thành công (không coi là trùng)
//  5. không có gì để sửa       → ErrInvalid
//  6. email sai / tên toàn space / id <= 0 → ErrInvalid
//
// Với mọi case lỗi, test còn kiểm tra repo.Update KHÔNG được gọi.
func TestUpdateUser(t *testing.T) {
	const myID = 1
	tests := []struct {
		name      string
		id        int64
		email     *string
		userName  *string
		otherUser bool // true = repo giả báo email này đã thuộc về user KHÁC (id=2)
		sameUser  bool // true = repo giả báo email này thuộc về CHÍNH user đang sửa
		wantErr   error
		wantEmail string // "" = không kiểm tra email
	}{
		{"sửa tên", myID, nil, strPtr("  Bình "), false, false, nil, ""},
		{"sửa email, chuẩn hoá", myID, strPtr(" New@Mail.COM "), nil, false, false, nil, "new@mail.com"},
		{"email của người khác", myID, strPtr("a@b.com"), nil, true, false, apperr.ErrConflict, ""},
		{"gửi lại email của chính mình", myID, strPtr("a@b.com"), nil, false, true, nil, ""},
		{"không có gì để sửa", myID, nil, nil, false, false, apperr.ErrInvalid, ""},
		{"email sai", myID, strPtr("khong-co-a-cong"), nil, false, false, apperr.ErrInvalid, ""},
		{"tên toàn khoảng trắng", myID, nil, strPtr("   "), false, false, apperr.ErrInvalid, ""},
		{"id không hợp lệ", 0, nil, strPtr("An"), false, false, apperr.ErrInvalid, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{}
			switch {
			case tc.otherUser:
				repo.getByEmail = func(string) (User, error) { return User{ID: 2}, nil }
			case tc.sameUser:
				repo.getByEmail = func(string) (User, error) { return User{ID: myID}, nil }
			}

			u, err := NewService(repo).UpdateUser(context.Background(), tc.id, tc.email, tc.userName)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v; want %v", err, tc.wantErr)
			}
			if err != nil && repo.updated {
				t.Error("không được gọi repo.Update khi có lỗi")
			}
			// Kiểm tra dữ liệu đã được chuẩn hoá trước khi xuống repo.
			if err == nil && tc.userName != nil && u.Name != "Bình" {
				t.Errorf("name = %q; want %q", u.Name, "Bình")
			}
			if err == nil && tc.wantEmail != "" && u.Email != tc.wantEmail {
				t.Errorf("email = %q; want %q", u.Email, tc.wantEmail)
			}
		})
	}
}
