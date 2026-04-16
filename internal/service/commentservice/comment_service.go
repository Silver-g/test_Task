package commentservice

import (
	"context"
	"errors"
	"forum_service/internal/domain"
	"forum_service/internal/storage"

	"github.com/google/uuid"
)

var (
	ErrCommentDisable  = errors.New("comments are disabled for this post")
	ErrPostNotFound    = errors.New("post not found")
	ErrCommentNotFound = errors.New("comment not found")
)

type CommentService interface {
	CreateComment(ctx context.Context, comment *domain.Comment) (*domain.Comment, error)
	GetCommentsByPostID(ctx context.Context, postId uuid.UUID, limit, offset int) ([]*domain.Comment, error)
	GetReplies(ctx context.Context, commentId uuid.UUID, limit, offset int) ([]*domain.Comment, error)
}

type commentService struct {
	commentRepo storage.CommentRepository
	postRepo    storage.PostRepository
}

func NewCommentService(commentRepo storage.CommentRepository, postRepo storage.PostRepository) CommentService {
	return &commentService{
		commentRepo: commentRepo,
		postRepo:    postRepo,
	}
}

func (s *commentService) CreateComment(ctx context.Context, comment *domain.Comment) (*domain.Comment, error) {
	post, err := s.postRepo.GetPostByID(ctx, comment.PostID)
	if err != nil {
		return nil, ErrPostNotFound
	}
	if !post.CommentsEnabled {
		return nil, ErrCommentDisable
	}
	if comment.ParentID != nil {
		_, err := s.commentRepo.GetCommentByID(ctx, *comment.ParentID)
		if err != nil {
			return nil, ErrCommentNotFound
		}
	}
	newComment, err := s.commentRepo.CreateComment(ctx, comment)
	if err != nil {
		return nil, err
	}
	return newComment, nil
}

func (s *commentService) GetCommentsByPostID(ctx context.Context, postId uuid.UUID, limit, offset int) ([]*domain.Comment, error) {
	comments, err := s.commentRepo.GetCommentsByPostID(ctx, postId, limit, offset)
	if err != nil {
		return nil, err
	}
	return comments, nil
}
func (s *commentService) GetReplies(ctx context.Context, commentId uuid.UUID, limit, offset int) ([]*domain.Comment, error) {
	repliesList, err := s.commentRepo.GetReplies(ctx, commentId, limit, offset)
	if err != nil {
		return nil, err
	}
	return repliesList, nil
}
