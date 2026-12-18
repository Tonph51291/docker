package user

import (
	"context"
	"strings"

	"backend/internal/shared/apperr"
)

// Repository do Service định nghĩa (phía người dùng) để dễ mock khi test.
type Repository interface {
	GetByID(ctx context.Context, id int64) (User, error)
	GetByEmail(ctx context.Context, email string) (User, error)
	List(ctx context.Context) ([]User, error)
	Create(ctx context.Context, email, name string) (User, error)
	// Update sửa từng phần: con trỏ nil = giữ nguyên giá trị cũ.
	Update(ctx context.Context, id int64, email, name *string) (User, error)
}

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) GetUser(ctx context.Context, id int64) (User, error) {
	if id <= 0 {
		return User{}, apperr.Invalid("id", "id phải lớn hơn 0")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListUsers(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}

func (s *Service) CreateUser(ctx context.Context, email, name string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	name = strings.TrimSpace(name)
	// Tách từng luật ra để mỗi lỗi chỉ ĐÚNG field sai, kèm thông báo riêng.
	if !strings.Contains(email, "@") {
		return User{}, apperr.Invalid("email", "email phải chứa ký tự @")
	}
	if name == "" {
		return User{}, apperr.Invalid("name", "tên không được để trống")
	}
	if _, err := s.repo.GetByEmail(ctx, email); err == nil {
		return User{}, apperr.Conflict("email", "email đã được sử dụng")
	}
	return s.repo.Create(ctx, email, name)
}

// UpdateUser sửa một phần thông tin user. Con trỏ nil nghĩa là "không sửa field đó".
//
// ③ TẦNG SERVICE — các luật mà tag/Resolve KHÔNG làm được vì cần dữ liệu từ DB:
//   - email mới có bị người KHÁC dùng chưa  → ErrConflict (handler đổi thành 409)
//   - user cần sửa có tồn tại không         → ErrNotFound (do repo trả, handler đổi thành 404)
func (s *Service) UpdateUser(ctx context.Context, id int64, email, name *string) (User, error) {
	if id <= 0 {
		return User{}, apperr.Invalid("id", "id phải lớn hơn 0")
	}

	// Chuẩn hoá giống CreateUser: email chữ thường, bỏ khoảng trắng thừa.
	if email != nil {
		e := strings.ToLower(strings.TrimSpace(*email))
		if !strings.Contains(e, "@") {
			return User{}, apperr.Invalid("email", "email phải chứa ký tự @")
		}
		email = &e
	}
	if name != nil {
		n := strings.TrimSpace(*name)
		if n == "" {
			return User{}, apperr.Invalid("name", "tên không được để trống")
		}
		name = &n
	}
	if email == nil && name == nil {
		return User{}, apperr.Invalid("", "cần gửi ít nhất một trong hai field: email, name")
	}

	// Chỉ cần hỏi DB khi đổi email. Trùng với CHÍNH user này thì không sao
	// (vd gửi lại email cũ), chỉ báo conflict khi email thuộc về người khác.
	if email != nil {
		if other, err := s.repo.GetByEmail(ctx, *email); err == nil && other.ID != id {
			return User{}, apperr.Conflict("email", "email đã được sử dụng")
		}
	}
	return s.repo.Update(ctx, id, email, name)
}
