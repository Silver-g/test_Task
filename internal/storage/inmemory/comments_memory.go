package inmemory

import (
	"context"
	"fmt"
	"forum_service/internal/domain"
	"sort"
	"sync"

	"github.com/google/uuid"
)

type MemoryCommentRepo struct {
	comments       map[uuid.UUID]*domain.Comment
	commentsByPost map[uuid.UUID][]uuid.UUID
	mu             sync.RWMutex
}

func NewMemoryCommentRepo() *MemoryCommentRepo {
	return &MemoryCommentRepo{
		comments:       make(map[uuid.UUID]*domain.Comment),
		commentsByPost: make(map[uuid.UUID][]uuid.UUID),
	}
}

func (m *MemoryCommentRepo) CreateComment(ctx context.Context, comment *domain.Comment) (*domain.Comment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.comments[comment.ID] = comment
	m.commentsByPost[comment.PostID] = append(m.commentsByPost[comment.PostID], comment.ID)
	return comment, nil
}

func (m *MemoryCommentRepo) GetCommentsByPostID(ctx context.Context, postId uuid.UUID, limit, offset int) ([]*domain.Comment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	commentslist := m.commentsByPost[postId]

	roots := []*domain.Comment{}
	for _, id := range commentslist {
		comment := m.comments[id]
		if comment.ParentID == nil {
			roots = append(roots, comment)
		}
	}

	sort.Slice(roots, func(i, j int) bool {
		return roots[i].CreatedAt.Before(roots[j].CreatedAt)
	})

	if offset >= len(roots) {
		return []*domain.Comment{}, nil
	}
	end := offset + limit
	if end > len(roots) {
		end = len(roots)
	}
	return roots[offset:end], nil
}

func (m *MemoryCommentRepo) GetReplies(ctx context.Context, commentId uuid.UUID, limit, offset int) ([]*domain.Comment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	replies := []*domain.Comment{}
	for _, comment := range m.comments {
		if comment.ParentID != nil && *comment.ParentID == commentId {
			replies = append(replies, comment)
		}
	}
	sort.Slice(replies, func(i, j int) bool {
		return replies[i].CreatedAt.Before(replies[j].CreatedAt)
	})
	if offset >= len(replies) {
		return []*domain.Comment{}, nil
	}
	end := offset + limit
	if end > len(replies) {
		end = len(replies)
	}
	return replies[offset:end], nil
}
func (m *MemoryCommentRepo) GetCommentByID(ctx context.Context, id uuid.UUID) (*domain.Comment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	comment, ok := m.comments[id]
	if !ok {
		return nil, fmt.Errorf("comment with id %s not found", id)
	}
	return comment, nil
}
