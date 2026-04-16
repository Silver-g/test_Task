package inmemory

import (
	"context"
	"testing"
	"time"

	"forum_service/internal/domain"

	"github.com/google/uuid"
)

func makeComment(postID uuid.UUID, parentID *uuid.UUID) *domain.Comment {
	return &domain.Comment{
		ID:        uuid.New(),
		PostID:    postID,
		ParentID:  parentID,
		Author:    "Author",
		Content:   "Content",
		CreatedAt: time.Now(),
	}
}

func TestMemoryCommentRepo_CreateComment(t *testing.T) {
	repo := NewMemoryCommentRepo()
	ctx := context.Background()

	postID := uuid.New()
	comment := makeComment(postID, nil)

	result, err := repo.CreateComment(ctx, comment)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != comment.ID {
		t.Errorf("expected ID %s, got %s", comment.ID, result.ID)
	}
}

func TestMemoryCommentRepo_GetCommentByID_Found(t *testing.T) {
	repo := NewMemoryCommentRepo()
	ctx := context.Background()

	comment := makeComment(uuid.New(), nil)
	_, _ = repo.CreateComment(ctx, comment)

	result, err := repo.GetCommentByID(ctx, comment.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != comment.ID {
		t.Errorf("expected ID %s, got %s", comment.ID, result.ID)
	}
}

func TestMemoryCommentRepo_GetCommentByID_NotFound(t *testing.T) {
	repo := NewMemoryCommentRepo()
	ctx := context.Background()

	_, err := repo.GetCommentByID(ctx, uuid.New())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestMemoryCommentRepo_GetCommentsByPostID_OnlyRoots(t *testing.T) {
	repo := NewMemoryCommentRepo()
	ctx := context.Background()

	postID := uuid.New()

	// корневой коммент
	root := makeComment(postID, nil)
	_, _ = repo.CreateComment(ctx, root)

	// ответ на корневой
	reply := makeComment(postID, &root.ID)
	_, _ = repo.CreateComment(ctx, reply)

	comments, err := repo.GetCommentsByPostID(ctx, postID, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// только корневой должен вернуться
	if len(comments) != 1 {
		t.Errorf("expected 1 root comment, got %d", len(comments))
	}
	if comments[0].ID != root.ID {
		t.Errorf("expected root comment ID %s, got %s", root.ID, comments[0].ID)
	}
}

func TestMemoryCommentRepo_GetCommentsByPostID_Pagination(t *testing.T) {
	repo := NewMemoryCommentRepo()
	ctx := context.Background()

	postID := uuid.New()
	for i := 0; i < 5; i++ {
		c := makeComment(postID, nil)
		c.CreatedAt = time.Now().Add(time.Duration(i) * time.Second)
		_, _ = repo.CreateComment(ctx, c)
	}

	comments, _ := repo.GetCommentsByPostID(ctx, postID, 2, 0)
	if len(comments) != 2 {
		t.Errorf("expected 2 comments, got %d", len(comments))
	}

	comments, _ = repo.GetCommentsByPostID(ctx, postID, 10, 100)
	if len(comments) != 0 {
		t.Errorf("expected 0 comments, got %d", len(comments))
	}
}

func TestMemoryCommentRepo_GetReplies(t *testing.T) {
	repo := NewMemoryCommentRepo()
	ctx := context.Background()

	postID := uuid.New()
	parent := makeComment(postID, nil)
	_, _ = repo.CreateComment(ctx, parent)

	// два ответа на parent
	reply1 := makeComment(postID, &parent.ID)
	_, _ = repo.CreateComment(ctx, reply1)
	reply2 := makeComment(postID, &parent.ID)
	_, _ = repo.CreateComment(ctx, reply2)

	// коммент к другому родителю — не должен попасть
	other := makeComment(postID, nil)
	_, _ = repo.CreateComment(ctx, other)

	replies, err := repo.GetReplies(ctx, parent.ID, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(replies) != 2 {
		t.Errorf("expected 2 replies, got %d", len(replies))
	}
}

func TestMemoryCommentRepo_GetReplies_Empty(t *testing.T) {
	repo := NewMemoryCommentRepo()
	ctx := context.Background()

	replies, err := repo.GetReplies(ctx, uuid.New(), 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(replies) != 0 {
		t.Errorf("expected 0 replies, got %d", len(replies))
	}
}
