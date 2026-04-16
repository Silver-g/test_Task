package domain

import (
	"errors"
	"forum_service/internal/consts"
	"time"

	"github.com/google/uuid"
)

var (
	ErrValidationPostTitle   = errors.New("invalid post title")
	ErrValidationPostContent = errors.New("invalid post content")
	ErrValidationPostAuthor  = errors.New("invalid post author")
)

type Post struct {
	ID              uuid.UUID
	Title           string
	Content         string
	Author          string
	CommentsEnabled bool
	CreatedAt       time.Time
}

func NewPost(title string, content string, author string, commentsEnabled bool) (Post, error) {
	if !CheckNotEmpty(title) || len(title) > consts.MaxTitleLength {
		return Post{}, ErrValidationPostTitle
	}
	if !CheckNotEmpty(content) {
		return Post{}, ErrValidationPostContent
	}
	if !CheckNotEmpty(author) || len(author) > consts.MaxAuthorLength {
		return Post{}, ErrValidationPostAuthor
	}
	return Post{
		ID:              uuid.New(),
		Title:           title,
		Content:         content,
		Author:          author,
		CommentsEnabled: commentsEnabled,
		CreatedAt:       time.Now(),
	}, nil
}
