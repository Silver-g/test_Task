package boundary

import (
	"errors"
	"forum_service/internal/domain"
	"time"

	"github.com/google/uuid"
)

var (
	ErrFailedParseID = errors.New("failed parse id")
)

func MapCommentToDomain(input CreateCommentInput) (domain.Comment, error) {
	postId, err := uuid.Parse(input.PostID)
	if err != nil {
		return domain.Comment{}, ErrFailedParseID
	}
	var parentId *uuid.UUID
	if input.ParentID != nil {
		id, err := uuid.Parse(*input.ParentID)
		if err != nil {
			return domain.Comment{}, ErrFailedParseID
		}
		parentId = &id
	}
	newComment, err := domain.NewComment(postId, parentId, input.Author, input.Content)
	if err != nil {
		return domain.Comment{}, err
	}
	return newComment, nil
}
func MapCommentToBoundary(c *domain.Comment) *Comment {
	commentResp := &Comment{
		ID:        c.ID.String(),
		PostID:    c.PostID.String(),
		Author:    c.Author,
		Content:   c.Content,
		CreatedAt: c.CreatedAt.Format(time.RFC3339),
	}
	if c.ParentID != nil {
		strid := c.ParentID.String()
		commentResp.ParentID = &strid
	}
	return commentResp
}
