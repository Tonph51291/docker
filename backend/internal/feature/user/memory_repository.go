package user

import (
	"context"
	"sync"
	"time"

	"backend/internal/shared/apperr"
)

// memoryRepository lưu trong RAM, CHỈ dùng cho test (handler_test.go) để không cần DB.
// Bản chạy thật là postgresRepository trong repository.go.
type memoryRepository struct {
	mu     sync.RWMutex
	nextID int64
	users  map[int64]User
}

func NewMemoryRepository() Repository {
	return &memoryRepository{nextID: 1, users: map[int64]User{}}
}

func (r *memoryRepository) GetByID(_ context.Context, id int64) (User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.users[id]
	if !ok {
		return User{}, apperr.NotFound("không tìm thấy user")
	}
	return u, nil
}

func (r *memoryRepository) GetByEmail(_ context.Context, email string) (User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return User{}, apperr.ErrNotFound
}

func (r *memoryRepository) List(_ context.Context) ([]User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]User, 0, len(r.users))
	for id := int64(1); id < r.nextID; id++ {
		if u, ok := r.users[id]; ok {
			out = append(out, u)
		}
	}
	return out, nil
}

func (r *memoryRepository) Create(_ context.Context, email, name string) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u := User{ID: r.nextID, Email: email, Name: name, CreatedAt: time.Now()}
	r.users[u.ID] = u
	r.nextID++
	return u, nil
}

func (r *memoryRepository) Update(_ context.Context, id int64, email, name *string) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[id]
	if !ok {
		return User{}, apperr.NotFound("không tìm thấy user")
	}
	if email != nil {
		u.Email = *email
	}
	if name != nil {
		u.Name = *name
	}
	r.users[id] = u
	return u, nil
}
