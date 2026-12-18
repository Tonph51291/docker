// Package httperr đổi lỗi nghiệp vụ (apperr) thành lỗi HTTP của Huma.
// Dùng chung cho MỌI feature: handler chỉ cần `return nil, httperr.From(err)`.
package httperr

import (
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"backend/internal/shared/apperr"
)

// From đổi err thành lỗi HTTP.
//
// Hai phần của response lỗi:
//  1. "detail": thông báo chính — lấy từ err.Error() (vd "email đã được sử dụng")
//  2. "errors": danh sách chi tiết theo field — chỉ có khi lỗi gắn với 1 field
//     (apperr.Error có Field), cùng cấu trúc với lỗi validate của Huma, nên
//     frontend xử lý lỗi tag và lỗi service BẰNG CÙNG MỘT CÁCH.
//
// Status chọn theo LOẠI lỗi (errors.Is), nên lỗi bọc nhiều lớp (fmt.Errorf("%w"))
// vẫn được nhận ra. Lỗi không thuộc loại nào → 500 và KHÔNG lộ chi tiết nội bộ.
func From(err error) error {
	// Nếu là lỗi chi tiết có field → đính kèm "errors" để client biết field nào sai.
	var details []error
	var ae *apperr.Error
	if errors.As(err, &ae) && ae.Field != "" {
		details = append(details, &huma.ErrorDetail{
			Message:  ae.Msg,
			Location: "body." + ae.Field,
		})
	}

	switch {
	case errors.Is(err, apperr.ErrNotFound):
		return huma.NewError(http.StatusNotFound, err.Error(), details...)
	case errors.Is(err, apperr.ErrInvalid):
		return huma.NewError(http.StatusBadRequest, err.Error(), details...)
	case errors.Is(err, apperr.ErrConflict):
		return huma.NewError(http.StatusConflict, err.Error(), details...)
	case errors.Is(err, apperr.ErrUnauthorized):
		return huma.NewError(http.StatusUnauthorized, err.Error(), details...)
	case errors.Is(err, apperr.ErrForbidden):
		return huma.NewError(http.StatusForbidden, err.Error(), details...)
	default:
		return huma.Error500InternalServerError("internal error")
	}
}
