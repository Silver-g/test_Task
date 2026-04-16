package inmemory

import (
	"context"
	"fmt"
	"forum_service/internal/domain"
	"sort"
	"sync"

	"github.com/google/uuid"
)

type MemoryPostRepo struct {
	posts map[uuid.UUID]*domain.Post
	mu    sync.RWMutex
}

func NewMemoryPostRepo() *MemoryPostRepo {
	return &MemoryPostRepo{
		posts: make(map[uuid.UUID]*domain.Post),
	}
}
func (m *MemoryPostRepo) CreatePost(ctx context.Context, post *domain.Post) (*domain.Post, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.posts[post.ID] = post
	return post, nil
}
func (m *MemoryPostRepo) GetAllPosts(ctx context.Context, limit, offset int) ([]*domain.Post, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	posts := make([]*domain.Post, 0, len(m.posts))
	for _, p := range m.posts {
		posts = append(posts, p)
	}
	sort.Slice(posts, func(i, j int) bool {
		return posts[i].CreatedAt.After(posts[j].CreatedAt)
	})
	if offset >= len(posts) {
		return []*domain.Post{}, nil
	}
	end := offset + limit
	if end > len(posts) {
		end = len(posts)
	}
	return posts[offset:end], nil
}
func (m *MemoryPostRepo) GetPostByID(ctx context.Context, id uuid.UUID) (*domain.Post, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	post, ok := m.posts[id]
	if !ok {
		return nil, fmt.Errorf("post with id %s not found", id)
	}
	return post, nil
}
func (m *MemoryPostRepo) UpdatePost(ctx context.Context, post *domain.Post) (*domain.Post, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.posts[post.ID]
	if !ok {
		return nil, fmt.Errorf("post with id %s not found", post.ID)
	}
	m.posts[post.ID] = post
	return post, nil
}
