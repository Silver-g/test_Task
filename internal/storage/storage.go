package storage

import (
	"context"
	"forum_service/internal/domain"

	"github.com/google/uuid"
)

type PostRepository interface {
	GetAllPosts(ctx context.Context, limit int, offset int) ([]*domain.Post, error)
	CreatePost(ctx context.Context, post *domain.Post) (*domain.Post, error)
	GetPostByID(ctx context.Context, id uuid.UUID) (*domain.Post, error)
	UpdatePost(ctx context.Context, post *domain.Post) (*domain.Post, error)
}

type CommentRepository interface {
	CreateComment(ctx context.Context, comment *domain.Comment) (*domain.Comment, error)
	GetCommentsByPostID(ctx context.Context, postId uuid.UUID, limit int, offset int) ([]*domain.Comment, error)
	GetReplies(ctx context.Context, commentId uuid.UUID, limit int, offset int) ([]*domain.Comment, error)
	GetCommentByID(ctx context.Context, id uuid.UUID) (*domain.Comment, error)
}
