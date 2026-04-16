package commentservice

import (
	"context"
	"errors"
	"testing"
	"time"

	"forum_service/internal/domain"
	"forum_service/internal/mocks"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

func makeTestComment(parentID *uuid.UUID) *domain.Comment {
	return &domain.Comment{
		ID:        uuid.New(),
		PostID:    uuid.New(),
		ParentID:  parentID,
		Author:    "Author",
		Content:   "Content",
		CreatedAt: time.Now(),
	}
}

func TestCreateComment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	cases := []struct {
		name       string
		setup      func(postRepo *mocks.MockPostRepository, commentRepo *mocks.MockCommentRepository, comment *domain.Comment)
		withParent bool
		wantErr    error
	}{
		{
			name: "Success",
			setup: func(postRepo *mocks.MockPostRepository, commentRepo *mocks.MockCommentRepository, comment *domain.Comment) {
				postRepo.EXPECT().GetPostByID(gomock.Any(), comment.PostID).Return(&domain.Post{CommentsEnabled: true}, nil)
				commentRepo.EXPECT().CreateComment(gomock.Any(), comment).Return(comment, nil)
			},
			wantErr: nil,
		},
		{
			name: "PostNotFound",
			setup: func(postRepo *mocks.MockPostRepository, commentRepo *mocks.MockCommentRepository, comment *domain.Comment) {
				postRepo.EXPECT().GetPostByID(gomock.Any(), comment.PostID).Return(nil, errors.New("db"))
			},
			wantErr: ErrPostNotFound,
		},
		{
			name: "CommentsDisabled",
			setup: func(postRepo *mocks.MockPostRepository, commentRepo *mocks.MockCommentRepository, comment *domain.Comment) {
				postRepo.EXPECT().GetPostByID(gomock.Any(), comment.PostID).Return(&domain.Post{CommentsEnabled: false}, nil)
			},
			wantErr: ErrCommentDisable,
		},
		{
			name:       "SuccessReply",
			withParent: true,
			setup: func(postRepo *mocks.MockPostRepository, commentRepo *mocks.MockCommentRepository, comment *domain.Comment) {
				postRepo.EXPECT().GetPostByID(gomock.Any(), comment.PostID).Return(&domain.Post{CommentsEnabled: true}, nil)
				commentRepo.EXPECT().GetCommentByID(gomock.Any(), *comment.ParentID).Return(&domain.Comment{}, nil)
				commentRepo.EXPECT().CreateComment(gomock.Any(), comment).Return(comment, nil)
			},
			wantErr: nil,
		},
		{
			name:       "ParentNotFound",
			withParent: true,
			setup: func(postRepo *mocks.MockPostRepository, commentRepo *mocks.MockCommentRepository, comment *domain.Comment) {
				postRepo.EXPECT().GetPostByID(gomock.Any(), comment.PostID).Return(&domain.Post{CommentsEnabled: true}, nil)
				commentRepo.EXPECT().GetCommentByID(gomock.Any(), *comment.ParentID).Return(nil, errors.New("not found"))
			},
			wantErr: ErrCommentNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var comment *domain.Comment
			if tc.withParent {
				parentID := uuid.New()
				comment = makeTestComment(&parentID)
			} else {
				comment = makeTestComment(nil)
			}

			postRepo := mocks.NewMockPostRepository(ctrl)
			commentRepo := mocks.NewMockCommentRepository(ctrl)
			tc.setup(postRepo, commentRepo, comment)

			svc := NewCommentService(commentRepo, postRepo)
			_, err := svc.CreateComment(context.Background(), comment)

			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Errorf("want %v, got %v", tc.wantErr, err)
			}
			if tc.wantErr == nil && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestGetCommentsByPostID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	postID := uuid.New()
	expected := []*domain.Comment{{ID: uuid.New()}, {ID: uuid.New()}}

	commentRepo := mocks.NewMockCommentRepository(ctrl)
	postRepo := mocks.NewMockPostRepository(ctrl)
	commentRepo.EXPECT().GetCommentsByPostID(gomock.Any(), postID, 10, 0).Return(expected, nil)

	svc := NewCommentService(commentRepo, postRepo)
	result, err := svc.GetCommentsByPostID(context.Background(), postID, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2 comments, got %d", len(result))
	}
}

func TestGetReplies(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	commentID := uuid.New()
	expected := []*domain.Comment{{ID: uuid.New()}}

	commentRepo := mocks.NewMockCommentRepository(ctrl)
	postRepo := mocks.NewMockPostRepository(ctrl)
	commentRepo.EXPECT().GetReplies(gomock.Any(), commentID, 10, 0).Return(expected, nil)

	svc := NewCommentService(commentRepo, postRepo)
	result, err := svc.GetReplies(context.Background(), commentID, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Errorf("expected 1 reply, got %d", len(result))
	}
}
