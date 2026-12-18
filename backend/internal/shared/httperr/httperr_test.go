package httperr

import (
	"errors"
	"fmt"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"backend/internal/shared/apperr"
)

// TestFrom kiểm tra việc đổi lỗi nghiệp vụ → status HTTP.
// Test ở đây là DUY NHẤT cho phần đổi lỗi, nên các feature không cần test lại.
//
// Chú ý case "lỗi bị bọc": Service/Repo có thể bọc lỗi bằng fmt.Errorf("%w"),
// From vẫn phải nhận ra loại lỗi thật bên trong.
func TestFrom(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"not found (sentinel)", apperr.ErrNotFound, 404},
		{"not found (chi tiết)", apperr.NotFound("không tìm thấy user"), 404},
		{"invalid", apperr.Invalid("email", "sai"), 400},
		{"conflict", apperr.Conflict("email", "trùng"), 409},
		{"unauthorized", apperr.ErrUnauthorized, 401},
		{"forbidden", apperr.ErrForbidden, 403},
		{"lỗi bị bọc", fmt.Errorf("tạo user: %w", apperr.Conflict("email", "trùng")), 409},
		{"lỗi lạ → 500", errors.New("connection refused to 10.0.0.5"), 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := From(tc.err)
			se, ok := got.(huma.StatusError)
			if !ok {
				t.Fatalf("kết quả %T không phải huma.StatusError", got)
			}
			if se.GetStatus() != tc.want {
				t.Errorf("status = %d; want %d", se.GetStatus(), tc.want)
			}
		})
	}
}

// TestFrom_FieldDetail: lỗi có Field phải kèm errors[] chỉ đúng "body.<field>";
// lỗi không có Field thì không có errors[].
func TestFrom_FieldDetail(t *testing.T) {
	withField := From(apperr.Conflict("email", "email đã được sử dụng")).(*huma.ErrorModel)
	if len(withField.Errors) != 1 {
		t.Fatalf("len(errors) = %d; want 1", len(withField.Errors))
	}
	d := withField.Errors[0]
	if d.Location != "body.email" || d.Message != "email đã được sử dụng" {
		t.Errorf("detail = %+v", d)
	}

	noField := From(apperr.NotFound("không tìm thấy user")).(*huma.ErrorModel)
	if len(noField.Errors) != 0 {
		t.Errorf("không mong đợi errors[], nhận %v", noField.Errors)
	}
}

// TestFrom_HidesInternalError: lỗi lạ (DB sập...) không được lộ nội dung ra client.
func TestFrom_HidesInternalError(t *testing.T) {
	got := From(errors.New("password=secret host=10.0.0.5"))
	if msg := got.Error(); msg != "internal error" {
		t.Errorf("message = %q; want %q (không lộ chi tiết nội bộ)", msg, "internal error")
	}
}
