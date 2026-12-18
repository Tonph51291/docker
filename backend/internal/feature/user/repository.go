package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"backend/internal/database/sqlc"
	"backend/internal/shared/apperr"
)

// pgUniqueViolation là mã lỗi của Postgres khi vi phạm UNIQUE (vd trùng email).
const pgUniqueViolation = "23505"

// postgresRepository là Repository thật, gọi code do sqlc sinh ra.
// Nhiệm vụ: chạy query + đổi kiểu sqlc.User → User + đổi lỗi DB → lỗi apperr.
type postgresRepository struct{ q *sqlc.Queries }

// NewRepository nhận *sqlc.Queries (tạo bằng sqlc.New(pool)).
func NewRepository(q *sqlc.Queries) Repository { return &postgresRepository{q: q} }

func (r *postgresRepository) GetByID(ctx context.Context, id int64) (User, error) {
	row, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		return User{}, mapErr(err)
	}
	return toUser(row), nil
}

func (r *postgresRepository) GetByEmail(ctx context.Context, email string) (User, error) {
	row, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		return User{}, mapErr(err)
	}
	return toUser(row), nil
}

func (r *postgresRepository) List(ctx context.Context) ([]User, error) {
	rows, err := r.q.ListUsers(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	users := make([]User, 0, len(rows))
	for _, row := range rows {
		users = append(users, toUser(row))
	}
	return users, nil
}

func (r *postgresRepository) Create(ctx context.Context, email, name string) (User, error) {
	row, err := r.q.CreateUser(ctx, sqlc.CreateUserParams{Email: email, Name: name})
	if err != nil {
		return User{}, mapErr(err)
	}
	return toUser(row), nil
}

// toUser đổi struct do sqlc sinh ra thành struct của domain.
func toUser(r sqlc.User) User {
	return User{ID: r.ID, Email: r.Email, Name: r.Name, CreatedAt: r.CreatedAt}
}

// mapErr đổi lỗi của pgx/Postgres thành lỗi nghiệp vụ để Service/Handler hiểu.
func mapErr(err error) error {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return apperr.NotFound("không tìm thấy user")
	case errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation:
		return apperr.Conflict("email", "email đã được sử dụng")
	default:
		return fmt.Errorf("database: %w", err)
	}
}

// Update gọi query UpdateUser (sql/users.sql). Field nil → DB giữ nguyên nhờ COALESCE.
// Không có dòng nào khớp id → pgx.ErrNoRows → mapErr đổi thành ErrNotFound.
func (r *postgresRepository) Update(ctx context.Context, id int64, email, name *string) (User, error) {
	row, err := r.q.UpdateUser(ctx, sqlc.UpdateUserParams{ID: id, Email: email, Name: name})
	if err != nil {
		return User{}, mapErr(err)
	}
	return toUser(row), nil
}
