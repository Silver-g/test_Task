package postgres

import (
	"context"
	"database/sql"
	"forum_service/internal/domain"

	"github.com/google/uuid"
)

type PostRepo struct {
	db *sql.DB
}

func NewPostRepo(db *sql.DB) *PostRepo {
	return &PostRepo{db: db}
}

func (r *PostRepo) CreatePost(ctx context.Context, post *domain.Post) (*domain.Post, error) {
	query := "INSERT INTO posts (id, title, content, author, comments_enabled, created_at) VALUES ($1, $2, $3, $4, $5, $6)"
	_, err := r.db.ExecContext(ctx, query, post.ID, post.Title, post.Content, post.Author, post.CommentsEnabled, post.CreatedAt)
	if err != nil {
		return nil, err
	}
	return post, nil
}
func (r *PostRepo) GetPostByID(ctx context.Context, id uuid.UUID) (*domain.Post, error) {
	post := &domain.Post{}
	query := "SELECT id, title, content, author, comments_enabled, created_at FROM posts WHERE id = $1"
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&post.ID,
		&post.Title,
		&post.Content,
		&post.Author,
		&post.CommentsEnabled,
		&post.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return post, nil
}
func (r *PostRepo) GetAllPosts(ctx context.Context, limit, offset int) ([]*domain.Post, error) {
	query := "SELECT id, title, content, author, comments_enabled, created_at FROM posts ORDER BY created_at DESC LIMIT $1 OFFSET $2"
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	posts := []*domain.Post{}
	for rows.Next() {
		post := &domain.Post{}
		err := rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.Author,
			&post.CommentsEnabled,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func (r *PostRepo) UpdatePost(ctx context.Context, post *domain.Post) (*domain.Post, error) {
	query := "UPDATE posts SET title = $1, content = $2, author = $3, comments_enabled = $4 WHERE id = $5"
	_, err := r.db.ExecContext(ctx, query, post.Title, post.Content, post.Author, post.CommentsEnabled, post.ID)
	if err != nil {
		return nil, err
	}
	return post, nil
}
