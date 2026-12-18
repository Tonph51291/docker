package user

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func RegisterRoutes(api huma.API, h *Handler) {
	huma.Register(api, huma.Operation{
		OperationID: "list-users",
		Method:      http.MethodGet,
		Path:        "/api/users",
		Summary:     "Danh sách user",
		Tags:        []string{"users"},
	}, h.List)

	huma.Register(api, huma.Operation{
		OperationID:   "create-user",
		Method:        http.MethodPost,
		Path:          "/api/users",
		Summary:       "Tạo user",
		Tags:          []string{"users"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusBadRequest, http.StatusConflict},
	}, h.Create)

	// PUT /api/users/{id} → Handler.Update → Service.UpdateUser → Repo.Update
	// Errors: khai báo để các mã lỗi này xuất hiện trong tài liệu /docs.
	huma.Register(api, huma.Operation{
		OperationID: "update-user",
		Method:      http.MethodPut,
		Path:        "/api/users/{id}",
		Summary:     "Sửa user (từng phần)",
		Tags:        []string{"users"},
		Errors:      []int{http.StatusBadRequest, http.StatusNotFound, http.StatusConflict},
	}, h.Update)

	huma.Register(api, huma.Operation{
		OperationID: "get-user",
		Method:      http.MethodGet,
		Path:        "/api/users/{id}",
		Summary:     "Lấy user theo ID",
		Tags:        []string{"users"},
		Errors:      []int{http.StatusNotFound},
	}, h.Get)
}
