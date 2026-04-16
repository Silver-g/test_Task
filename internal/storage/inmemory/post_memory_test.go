package inmemory

import (
	"context"
	"testing"
	"time"

	"forum_service/internal/domain"

	"github.com/google/uuid"
)

// helper — создание поста для тестов
func makePost(title string) *domain.Post {
	return &domain.Post{
		ID:              uuid.New(),
		Title:           title,
		Content:         "Content",
		Author:          "Author",
		CommentsEnabled: true,
		CreatedAt:       time.Now(),
	}
}

func TestMemoryPostRepo_CreatePost(t *testing.T) {
	repo := NewMemoryPostRepo()
	ctx := context.Background()

	post := makePost("Test")
	result, err := repo.CreatePost(ctx, post)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != post.ID {
		t.Errorf("expected ID %s, got %s", post.ID, result.ID)
	}
	if result.Title != "Test" {
		t.Errorf("expected title 'Test', got %s", result.Title)
	}
}

func TestMemoryPostRepo_GetPostByID_Found(t *testing.T) {
	repo := NewMemoryPostRepo()
	ctx := context.Background()
	post := makePost("Test")
	_, _ = repo.CreatePost(ctx, post)

	result, err := repo.GetPostByID(ctx, post.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != post.ID {
		t.Errorf("expected ID %s, got %s", post.ID, result.ID)
	}
}

func TestMemoryPostRepo_GetPostByID_NotFound(t *testing.T) {
	repo := NewMemoryPostRepo()
	ctx := context.Background()
	_, err := repo.GetPostByID(ctx, uuid.New())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestMemoryPostRepo_UpdatePost(t *testing.T) {
	repo := NewMemoryPostRepo()
	ctx := context.Background()

	post := makePost("Old Title")
	_, _ = repo.CreatePost(ctx, post)
	post.Title = "New Title"
	post.CommentsEnabled = false
	result, err := repo.UpdatePost(ctx, post)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Title != "New Title" {
		t.Errorf("expected 'New Title', got %s", result.Title)
	}
	if result.CommentsEnabled {
		t.Error("expected CommentsEnabled to be false")
	}
}

func TestMemoryPostRepo_UpdatePost_NotFound(t *testing.T) {
	repo := NewMemoryPostRepo()
	ctx := context.Background()

	post := makePost("Test")
	_, err := repo.UpdatePost(ctx, post)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestMemoryPostRepo_GetAllPosts_Pagination(t *testing.T) {
	repo := NewMemoryPostRepo()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		post := makePost("Post")
		post.CreatedAt = time.Now().Add(time.Duration(i) * time.Second)
		_, _ = repo.CreatePost(ctx, post)
	}
	posts, err := repo.GetAllPosts(ctx, 2, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(posts) != 2 {
		t.Errorf("expected 2 posts, got %d", len(posts))
	}

	posts, _ = repo.GetAllPosts(ctx, 10, 0)
	if len(posts) != 5 {
		t.Errorf("expected 5 posts, got %d", len(posts))
	}
	posts, _ = repo.GetAllPosts(ctx, 10, 100)
	if len(posts) != 0 {
		t.Errorf("expected 0 posts, got %d", len(posts))
	}
}

func TestMemoryPostRepo_GetAllPosts_SortedByDate(t *testing.T) {
	repo := NewMemoryPostRepo()
	ctx := context.Background()
	old := makePost("Old")
	old.CreatedAt = time.Now().Add(-1 * time.Hour)
	_, _ = repo.CreatePost(ctx, old)

	newPost := makePost("New")
	newPost.CreatedAt = time.Now()
	_, _ = repo.CreatePost(ctx, newPost)

	posts, _ := repo.GetAllPosts(ctx, 10, 0)
	if len(posts) != 2 {
		t.Fatalf("expected 2 posts, got %d", len(posts))
	}
	if posts[0].Title != "New" {
		t.Errorf("expected 'New' first, got %s", posts[0].Title)
	}
}
