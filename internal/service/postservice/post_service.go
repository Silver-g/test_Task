package postservice

import (
	"context"
	"errors"
	"forum_service/internal/domain"
	"forum_service/internal/storage"

	"github.com/google/uuid"
)

var (
	ErrCommentDisable = errors.New("comments are disabled for this post")
	ErrPostNotFound   = errors.New("post not found")
	ErrToggleComments = errors.New("only author can toggle comments enable")
)

type PostService interface {
	CreatePost(ctx context.Context, post *domain.Post) (*domain.Post, error)
	GetAllPosts(ctx context.Context, limit int, offset int) ([]*domain.Post, error)
	GetPostByID(ctx context.Context, id uuid.UUID) (*domain.Post, error)
	EnableComments(ctx context.Context, postId uuid.UUID, author string, enabled bool) (*domain.Post, error)
}
type postService struct {
	postRepo storage.PostRepository
}

func NewPostService(postRepo storage.PostRepository) PostService {
	return &postService{postRepo: postRepo}
}

func (s *postService) CreatePost(ctx context.Context, post *domain.Post) (*domain.Post, error) {
	newPost, err := s.postRepo.CreatePost(ctx, post)
	if err != nil {
		return nil, err
	}
	return newPost, nil
}

func (s *postService) GetAllPosts(ctx context.Context, limit, offset int) ([]*domain.Post, error) {
	postsList, err := s.postRepo.GetAllPosts(ctx, limit, offset)
	if err != nil {
		return nil, ErrPostNotFound
	}
	return postsList, nil
}

func (s *postService) GetPostByID(ctx context.Context, id uuid.UUID) (*domain.Post, error) {
	post, err := s.postRepo.GetPostByID(ctx, id)
	if err != nil {
		return nil, ErrPostNotFound
	}
	return post, nil
}

func (s *postService) EnableComments(ctx context.Context, postId uuid.UUID, author string, enabled bool) (*domain.Post, error) {
	post, err := s.postRepo.GetPostByID(ctx, postId)
	if err != nil {
		return nil, ErrPostNotFound
	}
	if post.Author != author {
		return nil, ErrToggleComments
	}
	post.CommentsEnabled = enabled
	updatePost, err := s.postRepo.UpdatePost(ctx, post)
	if err != nil {
		return nil, err
	}
	return updatePost, nil
}
