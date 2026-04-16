package domain

import (
	"errors"
	"forum_service/internal/consts"
	"time"

	"github.com/google/uuid"
)

var (
	ErrValidationCommentAuthor  = errors.New("invalid comment author")
	ErrValidationCommentContent = errors.New("invalid comment content")
)

type Comment struct {
	ID        uuid.UUID
	PostID    uuid.UUID
	ParentID  *uuid.UUID
	Author    string
	Content   string
	CreatedAt time.Time
}

// TOODOO тесты
func NewComment(postId uuid.UUID, parentId *uuid.UUID, author string, content string) (Comment, error) {
	if !CheckNotEmpty(author) || len(author) > consts.MaxAuthorLength {
		return Comment{}, ErrValidationCommentAuthor
	}
	if !CheckNotEmpty(content) || len([]rune(content)) > consts.MaxContentLength {
		return Comment{}, ErrValidationCommentContent
	}
	return Comment{
		ID:        uuid.New(),
		PostID:    postId,
		ParentID:  parentId,
		Author:    author,
		Content:   content,
		CreatedAt: time.Now(),
	}, nil
}
