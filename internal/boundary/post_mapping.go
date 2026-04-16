package boundary

import (
	"forum_service/internal/domain"
	"time"
)

func MapPostToBoundary(p *domain.Post) *Post {
	return &Post{
		ID:              p.ID.String(),
		Title:           p.Title,
		Content:         p.Content,
		Author:          p.Author,
		CommentsEnabled: p.CommentsEnabled,
		CreatedAt:       p.CreatedAt.Format(time.RFC3339),
	}
}
func MapPostToDomain(input CreatePostInput) (domain.Post, error) {
	newPost, err := domain.NewPost(input.Title, input.Content, input.Author, input.CommentsEnabled)
	if err != nil {
		return domain.Post{}, err
	}
	return newPost, nil
}

func MapCommentsToBoundary(comments []*domain.Comment) []*Comment {
	result := make([]*Comment, len(comments))
	for i, c := range comments {
		result[i] = MapCommentToBoundary(c)
	}
	return result
}

func MapPostsToBoundary(posts []*domain.Post) []*Post {
	result := make([]*Post, len(posts))
	for i, p := range posts {
		result[i] = MapPostToBoundary(p)
	}
	return result
}
func DefaultPagination(limit, offset *int, defaultLimit int) (int, int) {
	l := defaultLimit
	o := 0
	if limit != nil {
		l = *limit
	}
	if offset != nil {
		o = *offset
	}
	return l, o
}
