package user

// =============================================================================
// handler_test.go — TEST CHO TẦNG HANDLER + ROUTE (lớp HTTP)
//
// Luồng thật:   Client → chi/Huma → Handler → Service → Repository → DB
// Luồng ở đây:  Test   → chi/Huma → Handler → Service → memoryRepository (RAM)
//
// Khác service_test.go: ở đây dùng Service THẬT (không giả), chỉ thay DB bằng
// repo trong RAM. Nhờ vậy test đi xuyên suốt route → handler → service.
//
// Mục đích: kiểm tra
//   - ROUTE đúng (routes.go): method + path có tới đúng handler không
//   - Huma VALIDATE input (tag trong handler.go: format:"email", minimum:"1"...)
//   - httperr.From (shared/httperr) đổi lỗi nghiệp vụ → đúng HTTP status
//   - JSON trả về đúng nội dung
//
// Bảng tương ứng route ↔ handler ↔ service:
//   GET  /api/users       → Handler.List   → Service.ListUsers
//   POST /api/users       → Handler.Create → Service.CreateUser
//   GET  /api/users/{id}  → Handler.Get    → Service.GetUser
//
// Lưu ý: lỗi validate của Huma trả 422; lỗi nghiệp vụ từ service trả 400/404/409.
// =============================================================================

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
)

// newTestServer dựng server giống thật nhưng chạy trong RAM (không mở port):
//
//	chi router → Huma API → RegisterRoutes (routes.go) → Handler → Service → memoryRepository
//
// Mỗi lần gọi trả về server MỚI với dữ liệu rỗng, nên các test không ảnh hưởng nhau.
func newTestServer() http.Handler {
	r := chi.NewRouter()
	api := humachi.New(r, huma.DefaultConfig("test", "0.0.0"))
	RegisterRoutes(api, NewHandler(NewService(NewMemoryRepository())))
	return r
}

// call gửi 1 request GIẢ vào server rồi trả về response đã ghi lại.
// Không có mạng: bên trong chỉ là gọi hàm srv.ServeHTTP(...).
// body = "" nghĩa là không có body; nếu có body thì tự gắn Content-Type JSON.
func call(t *testing.T, srv http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

// decode đọc body JSON của response thành kiểu T (ví dụ User hoặc []User).
// Nếu body không phải JSON hợp lệ thì dừng test ngay (Fatalf) và in body ra.
func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("body không phải JSON hợp lệ: %v\nbody=%s", err, rec.Body)
	}
	return v
}

// TestHandler_Create kiểm tra trường hợp THÀNH CÔNG của
// POST /api/users → Handler.Create → Service.CreateUser.
//
// Gửi email viết hoa và tên thừa khoảng trắng, kỳ vọng:
//   - status 201 Created (đặt bằng DefaultStatus trong routes.go)
//   - Service đã chuẩn hoá: email "a@b.com", tên "An"
//   - ID = 1 (user đầu tiên của repo RAM)
func TestHandler_Create(t *testing.T) {
	srv := newTestServer()

	rec := call(t, srv, "POST", "/api/users", `{"email":"A@b.com","name":" An "}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d; want 201; body=%s", rec.Code, rec.Body)
	}
	u := decode[User](t, rec)
	if u.ID != 1 || u.Email != "a@b.com" || u.Name != "An" {
		t.Errorf("got %+v; want id=1 email=a@b.com name=An", u)
	}
}

// TestHandler_Get kiểm tra GET /api/users/{id} → Handler.Get → Service.GetUser.
// Tạo sẵn 1 user (id=1) rồi thử 4 đường dẫn:
//
//	/api/users/1    → 200  tìm thấy
//	/api/users/42   → 404  Service trả ErrNotFound, httperr.From đổi thành 404
//	/api/users/abc  → 422  Huma từ chối vì id không phải số (chưa tới handler)
//	/api/users/0    → 422  Huma từ chối vì vi phạm tag minimum:"1" của GetInput
func TestHandler_Get(t *testing.T) {
	srv := newTestServer()
	call(t, srv, "POST", "/api/users", `{"email":"a@b.com","name":"An"}`) // tạo sẵn user id=1

	tests := []struct {
		name string
		path string
		want int
	}{
		{"tìm thấy", "/api/users/1", http.StatusOK},
		{"không tồn tại", "/api/users/42", http.StatusNotFound},
		{"id không phải số", "/api/users/abc", http.StatusUnprocessableEntity},
		{"id nhỏ hơn 1", "/api/users/0", http.StatusUnprocessableEntity},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := call(t, srv, "GET", tc.path, "")
			if rec.Code != tc.want {
				t.Errorf("status = %d; want %d; body=%s", rec.Code, tc.want, rec.Body)
			}
		})
	}
}

// TestHandler_Create_Errors kiểm tra các input SAI của
// POST /api/users → Handler.Create.
//
// Phần lớn lỗi bị Huma chặn từ vòng validate (tag trong CreateInput,
// handler.go) nên trả 422 và KHÔNG chạm tới Service:
//   - email sai định dạng  (tag format:"email")
//   - tên rỗng             (tag minLength:"1")
//   - thiếu field          (body {})
//
// Riêng JSON hỏng trả 400 vì không parse được body.
// Cột wantText kiểm tra body lỗi có chỉ đúng trường bị sai (vd "body.email").
func TestHandler_Create_Errors(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		want     int    // status mong đợi
		wantText string // chuỗi phải xuất hiện trong body lỗi
	}{
		{"email sai định dạng", `{"email":"x","name":"An"}`, 422, "body.email"},
		{"tên rỗng", `{"email":"a@b.com","name":""}`, 422, "body.name"},
		{"thiếu field", `{}`, 422, "validation failed"},
		{"json hỏng", `{oops`, 400, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := call(t, newTestServer(), "POST", "/api/users", tc.body)

			if rec.Code != tc.want {
				t.Fatalf("status = %d; want %d; body=%s", rec.Code, tc.want, rec.Body)
			}
			if !strings.Contains(rec.Body.String(), tc.wantText) {
				t.Errorf("body thiếu %q: %s", tc.wantText, rec.Body)
			}
		})
	}
}

// TestHandler_Create_DuplicateEmail kiểm tra email trùng khi gọi
// POST /api/users → Handler.Create → Service.CreateUser.
//
// Tạo user lần 1 thành công, lần 2 cùng email: Service phát hiện qua
// repo.GetByEmail và trả ErrConflict → httperr.From đổi thành 409.
// Đây là ví dụ rõ nhất của luồng "lỗi nghiệp vụ → HTTP status".
func TestHandler_Create_DuplicateEmail(t *testing.T) {
	srv := newTestServer()
	body := `{"email":"a@b.com","name":"An"}`
	call(t, srv, "POST", "/api/users", body) // lần 1: thành công

	rec := call(t, srv, "POST", "/api/users", body) // lần 2: trùng

	if rec.Code != http.StatusConflict {
		t.Errorf("status = %d; want 409", rec.Code)
	}
}

// TestHandler_List kiểm tra GET /api/users → Handler.List → Service.ListUsers.
//
// Hai bước:
//  1. Chưa có user nào → body phải là "[]" (mảng rỗng), KHÔNG phải "null"
//     (client dễ lỗi nếu nhận null).
//  2. Tạo 2 user (An, Chi) → danh sách trả về đủ 2 và đúng thứ tự tạo.
func TestHandler_List(t *testing.T) {
	srv := newTestServer()

	// Bước 1: danh sách rỗng
	rec := call(t, srv, "GET", "/api/users", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; want 200", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("body = %s; want []", got)
	}

	// Bước 2: tạo 2 user rồi lấy lại danh sách
	call(t, srv, "POST", "/api/users", `{"email":"a@b.com","name":"An"}`)
	call(t, srv, "POST", "/api/users", `{"email":"c@d.com","name":"Chi"}`)

	users := decode[[]User](t, call(t, srv, "GET", "/api/users", ""))
	if len(users) != 2 || users[0].Name != "An" || users[1].Name != "Chi" {
		t.Errorf("got %+v; want [An, Chi] theo thứ tự tạo", users)
	}
}

// TestHandler_Update kiểm tra PUT /api/users/{id} → Handler.Update → Service.UpdateUser.
// Mỗi case ứng với MỘT tầng validate khác nhau, nhìn cột "chặn bởi" để phân biệt:
//
//	sửa tên thành công       → 200   (qua hết mọi tầng)
//	body {}                  → 422   chặn bởi ② Resolve (thiếu cả email lẫn name)
//	email sai định dạng      → 422   chặn bởi ① tag format:"email"
//	name rỗng                → 422   chặn bởi ① tag minLength:"1"
//	id = 0                   → 422   chặn bởi ① tag minimum:"1" (trên path)
//	user không tồn tại       → 404   chặn bởi ③ Service/Repo (ErrNotFound)
//	email của người khác     → 409   chặn bởi ③ Service (ErrConflict)
//
// Chú ý: ①② chặn TRƯỚC khi Handler chạy; ③ chỉ chạy khi dữ liệu đã đúng hình dạng.
func TestHandler_Update(t *testing.T) {
	// Chuẩn bị: 2 user (id=1 An, id=2 Chi) để có tình huống "email của người khác".
	srv := newTestServer()
	call(t, srv, "POST", "/api/users", `{"email":"a@b.com","name":"An"}`)
	call(t, srv, "POST", "/api/users", `{"email":"c@d.com","name":"Chi"}`)

	tests := []struct {
		name string
		path string
		body string
		want int
	}{
		{"sửa tên thành công", "/api/users/1", `{"name":"Anh"}`, http.StatusOK},
		{"body rỗng (Resolve chặn)", "/api/users/1", `{}`, http.StatusUnprocessableEntity},
		{"email sai (tag chặn)", "/api/users/1", `{"email":"x"}`, http.StatusUnprocessableEntity},
		{"name rỗng (tag chặn)", "/api/users/1", `{"name":""}`, http.StatusUnprocessableEntity},
		{"id = 0 (tag chặn)", "/api/users/0", `{"name":"An"}`, http.StatusUnprocessableEntity},
		{"user không tồn tại (service)", "/api/users/99", `{"name":"An"}`, http.StatusNotFound},
		{"email của người khác (service)", "/api/users/1", `{"email":"c@d.com"}`, http.StatusConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := call(t, srv, "PUT", tc.path, tc.body)
			if rec.Code != tc.want {
				t.Errorf("status = %d; want %d; body=%s", rec.Code, tc.want, rec.Body)
			}
		})
	}
}

// TestHandler_Update_OnlyChangesSentFields kiểm tra "sửa từng phần":
// chỉ gửi name thì email PHẢI giữ nguyên. Đây là tác dụng của con trỏ *string:
// field không gửi → nil → Service/Repo không đụng tới.
func TestHandler_Update_OnlyChangesSentFields(t *testing.T) {
	srv := newTestServer()
	call(t, srv, "POST", "/api/users", `{"email":"a@b.com","name":"An"}`)

	rec := call(t, srv, "PUT", "/api/users/1", `{"name":"Anh"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; want 200; body=%s", rec.Code, rec.Body)
	}
	u := decode[User](t, rec)
	if u.Name != "Anh" || u.Email != "a@b.com" {
		t.Errorf("got %+v; want name=Anh và email giữ nguyên a@b.com", u)
	}
}

// TestHandler_ErrorDetails kiểm tra lỗi từ Service có KÈM CHI TIẾT:
// thông báo rõ ràng ("detail") và field nào sai ("errors[].location").
// Đây là lý do Service dùng apperr.Invalid/Conflict(field, msg) thay vì sentinel trần.
//
//	email trùng      → 409, detail "email đã được sử dụng",  location "body.email"
//	không tìm thấy   → 404, detail "không tìm thấy user"     (không gắn field)
//	tên toàn space   → 400, detail "tên không được để trống", location "body.name"
func TestHandler_ErrorDetails(t *testing.T) {
	srv := newTestServer()
	call(t, srv, "POST", "/api/users", `{"email":"a@b.com","name":"An"}`)

	tests := []struct {
		name         string
		method, path string
		body         string
		wantStatus   int
		wantDetail   string // thông báo chính
		wantLocation string // "" = không có errors[] (lỗi không gắn field)
	}{
		{"email trùng", "POST", "/api/users", `{"email":"a@b.com","name":"X"}`, 409, "email đã được sử dụng", "body.email"},
		{"tên toàn khoảng trắng", "POST", "/api/users", `{"email":"n@b.com","name":"   "}`, 400, "tên không được để trống", "body.name"},
		{"không tìm thấy", "GET", "/api/users/99", "", 404, "không tìm thấy user", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := call(t, srv, tc.method, tc.path, tc.body)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d; want %d; body=%s", rec.Code, tc.wantStatus, rec.Body)
			}
			resp := decode[struct {
				Detail string `json:"detail"`
				Errors []struct {
					Message  string `json:"message"`
					Location string `json:"location"`
				} `json:"errors"`
			}](t, rec)
			if resp.Detail != tc.wantDetail {
				t.Errorf("detail = %q; want %q", resp.Detail, tc.wantDetail)
			}
			switch {
			case tc.wantLocation == "" && len(resp.Errors) != 0:
				t.Errorf("không mong đợi errors[], nhận %+v", resp.Errors)
			case tc.wantLocation != "" && (len(resp.Errors) != 1 || resp.Errors[0].Location != tc.wantLocation):
				t.Errorf("errors = %+v; want location %q", resp.Errors, tc.wantLocation)
			}
		})
	}
}
