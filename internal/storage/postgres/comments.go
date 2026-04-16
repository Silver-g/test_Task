package postgres

import (
	"context"
	"database/sql"
	"forum_service/internal/domain"

	"github.com/google/uuid"
)

type CommentRepo struct {
	db *sql.DB
}

func NewCommentRepo(db *sql.DB) *CommentRepo {
	return &CommentRepo{db: db}
}

func (r *CommentRepo) CreateComment(ctx context.Context, comment *domain.Comment) (*domain.Comment, error) {
	query := "INSERT INTO comments (id, post_id, parent_id, author, content, created_at) VALUES ($1, $2, $3, $4, $5, $6)"
	_, err := r.db.ExecContext(ctx, query, comment.ID, comment.PostID, comment.ParentID, comment.Author, comment.Content, comment.CreatedAt)
	if err != nil {
		return nil, err
	}
	return comment, nil
}

func (r *CommentRepo) GetCommentByID(ctx context.Context, id uuid.UUID) (*domain.Comment, error) {
	query := "SELECT id, post_id, parent_id, author, content, created_at FROM comments WHERE id = $1"
	comment := &domain.Comment{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&comment.ID,
		&comment.PostID,
		&comment.ParentID,
		&comment.Author,
		&comment.Content,
		&comment.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return comment, nil
}

func (r *CommentRepo) GetCommentsByPostID(ctx context.Context, postId uuid.UUID, limit, offset int) ([]*domain.Comment, error) {
	query := "SELECT id, post_id, parent_id, author, content, created_at FROM comments WHERE post_id = $1 AND parent_id IS NULL ORDER BY created_at ASC LIMIT $2 OFFSET $3"
	rows, err := r.db.QueryContext(ctx, query, postId, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	comments := []*domain.Comment{}
	for rows.Next() {
		comment := &domain.Comment{}
		err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.ParentID,
			&comment.Author,
			&comment.Content,
			&comment.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	return comments, nil
}

func (r *CommentRepo) GetReplies(ctx context.Context, commentId uuid.UUID, limit, offset int) ([]*domain.Comment, error) {
	query := "SELECT id, post_id, parent_id, author, content, created_at FROM comments WHERE parent_id = $1 ORDER BY created_at ASC LIMIT $2 OFFSET $3"
	rows, err := r.db.QueryContext(ctx, query, commentId, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	comments := []*domain.Comment{}
	for rows.Next() {
		comment := &domain.Comment{}
		err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.ParentID,
			&comment.Author,
			&comment.Content,
			&comment.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	return comments, nil
}
