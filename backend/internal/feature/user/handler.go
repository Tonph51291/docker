package user

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"backend/internal/shared/httperr"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// ---- Input / Output (Huma tự validate theo tag và sinh OpenAPI) ----

type GetInput struct {
	ID int64 `path:"id" minimum:"1" doc:"ID của user"`
}

type CreateInput struct {
	Body struct {
		Email string `json:"email" format:"email" doc:"Email đăng nhập"`
		Name  string `json:"name" minLength:"1" maxLength:"100" doc:"Tên hiển thị"`
	}
}

// UpdateInput gồm 2 nguồn dữ liệu: ID lấy từ URL, Body lấy từ JSON.
type UpdateInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"ID của user cần sửa"`
	Body UpdateBody
}

// UpdateBody mô tả JSON của PUT /api/users/{id}.
//
// ① TẦNG TAG — luật cho TỪNG field, Huma tự kiểm tra, sai trả 422:
//   - Dùng con trỏ (*string) + omitempty để field là TUỲ CHỌN:
//     không gửi → nil → "không sửa"; có gửi → phải đúng luật của tag.
//   - format:"email"            : phải đúng dạng email
//   - minLength / maxLength     : giới hạn độ dài tên
type UpdateBody struct {
	Email *string `json:"email,omitempty" format:"email" doc:"Email mới (bỏ trống = giữ nguyên)"`
	Name  *string `json:"name,omitempty" minLength:"1" maxLength:"100" doc:"Tên mới (bỏ trống = giữ nguyên)"`
}

// Resolve — ② TẦNG RESOLVE: luật liên quan NHIỀU field, tag không làm được.
// Huma tự gọi hàm này sau khi các tag đều đúng, và TRƯỚC khi gọi Handler.
// Luật ở đây: phải gửi ít nhất 1 trong 2 field, nếu không thì PUT vô nghĩa.
// Trả lỗi dạng ErrorDetail để client biết lỗi nằm ở đâu (trường location).
func (b *UpdateBody) Resolve(_ huma.Context, prefix *huma.PathBuffer) []error {
	if b.Email == nil && b.Name == nil {
		return []error{&huma.ErrorDetail{
			Location: prefix.String(),
			Message:  "cần gửi ít nhất một trong hai field: email, name",
		}}
	}
	return nil
}

type UserOutput struct{ Body User }

type ListOutput struct{ Body []User }

// ---- Handlers ----

func (h *Handler) Get(ctx context.Context, in *GetInput) (*UserOutput, error) {
	u, err := h.svc.GetUser(ctx, in.ID)
	if err != nil {
		return nil, httperr.From(err)
	}
	return &UserOutput{Body: u}, nil
}

func (h *Handler) List(ctx context.Context, _ *struct{}) (*ListOutput, error) {
	users, err := h.svc.ListUsers(ctx)
	if err != nil {
		return nil, httperr.From(err)
	}
	return &ListOutput{Body: users}, nil
}

func (h *Handler) Create(ctx context.Context, in *CreateInput) (*UserOutput, error) {
	u, err := h.svc.CreateUser(ctx, in.Body.Email, in.Body.Name)
	if err != nil {
		return nil, httperr.From(err)
	}
	return &UserOutput{Body: u}, nil
}

// Update xử lý PUT /api/users/{id}.
// Handler vẫn MỎNG: không tự validate gì, chỉ gọi Service rồi đổi lỗi.
// (Tag và Resolve ở trên đã chạy xong TRƯỚC khi hàm này được gọi.)
func (h *Handler) Update(ctx context.Context, in *UpdateInput) (*UserOutput, error) {
	u, err := h.svc.UpdateUser(ctx, in.ID, in.Body.Email, in.Body.Name)
	if err != nil {
		return nil, httperr.From(err) // ③ lỗi của Service → 400/404/409
	}
	return &UserOutput{Body: u}, nil
}
