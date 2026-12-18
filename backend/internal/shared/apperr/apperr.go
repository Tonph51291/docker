package apperr

import "errors"

// Lỗi "loại" (sentinel). Dùng để PHÂN LOẠI: errors.Is(err, apperr.ErrNotFound).
// Bản thân chúng chỉ có thông báo chung chung.
var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrConflict     = errors.New("conflict")
	ErrInvalid      = errors.New("invalid input")
)

// Error là lỗi CHI TIẾT: vừa có loại (Kind), vừa có thông báo cụ thể (Msg)
// và field bị sai (Field, có thể để trống).
//
// Điểm hay: Unwrap trả về Kind, nên errors.Is(err, ErrInvalid) VẪN đúng.
// => code cũ phân loại lỗi bằng sentinel không phải sửa gì.
type Error struct {
	Kind  error  // loại lỗi, vd ErrInvalid → Handler biết đổi thành 400
	Field string // tên field gây lỗi, vd "email" (trống nếu lỗi không gắn field)
	Msg   string // thông báo cho người dùng đọc
}

func (e *Error) Error() string { return e.Msg }
func (e *Error) Unwrap() error { return e.Kind }

// Các hàm tạo lỗi — Service chỉ cần gọi cho gọn.

// Invalid: dữ liệu sai. field = tên field sai ("" nếu không gắn field).
func Invalid(field, msg string) error { return &Error{Kind: ErrInvalid, Field: field, Msg: msg} }

// Conflict: xung đột, vd email đã tồn tại.
func Conflict(field, msg string) error { return &Error{Kind: ErrConflict, Field: field, Msg: msg} }

// NotFound: không tìm thấy đối tượng.
func NotFound(msg string) error { return &Error{Kind: ErrNotFound, Msg: msg} }
