package postservice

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

func makeTestPost(author string) *domain.Post {
	return &domain.Post{
		ID:              uuid.New(),
		Title:           "Title",
		Content:         "Content",
		Author:          author,
		CommentsEnabled: true,
		CreatedAt:       time.Now(),
	}
}

func TestCreatePost(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	post := makeTestPost("Author")

	cases := []struct {
		name    string
		setup   func(m *mocks.MockPostRepository)
		wantErr bool
	}{
		{
			name: "Success",
			setup: func(m *mocks.MockPostRepository) {
				m.EXPECT().CreatePost(gomock.Any(), post).Return(post, nil)
			},
			wantErr: false,
		},
		{
			name: "RepoError",
			setup: func(m *mocks.MockPostRepository) {
				m.EXPECT().CreatePost(gomock.Any(), post).Return(nil, errors.New("db error"))
			},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := mocks.NewMockPostRepository(ctrl)
			tc.setup(repo)
			svc := NewPostService(repo)

			_, err := svc.CreatePost(context.Background(), post)
			if (err != nil) != tc.wantErr {
				t.Errorf("wantErr=%v, got err=%v", tc.wantErr, err)
			}
		})
	}
}

func TestGetPostByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	id := uuid.New()
	post := makeTestPost("Author")

	cases := []struct {
		name    string
		setup   func(m *mocks.MockPostRepository)
		wantErr error
	}{
		{
			name: "Success",
			setup: func(m *mocks.MockPostRepository) {
				m.EXPECT().GetPostByID(gomock.Any(), id).Return(post, nil)
			},
			wantErr: nil,
		},
		{
			name: "NotFound",
			setup: func(m *mocks.MockPostRepository) {
				m.EXPECT().GetPostByID(gomock.Any(), id).Return(nil, errors.New("not found"))
			},
			wantErr: ErrPostNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := mocks.NewMockPostRepository(ctrl)
			tc.setup(repo)
			svc := NewPostService(repo)

			_, err := svc.GetPostByID(context.Background(), id)
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Errorf("want %v, got %v", tc.wantErr, err)
			}
			if tc.wantErr == nil && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestEnableComments(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	id := uuid.New()

	cases := []struct {
		name    string
		author  string
		setup   func(m *mocks.MockPostRepository)
		wantErr error
	}{
		{
			name:   "SuccessByAuthor",
			author: "Author",
			setup: func(m *mocks.MockPostRepository) {
				post := makeTestPost("Author")
				post.ID = id
				m.EXPECT().GetPostByID(gomock.Any(), id).Return(post, nil)
				m.EXPECT().UpdatePost(gomock.Any(), gomock.Any()).Return(post, nil)
			},
			wantErr: nil,
		},
		{
			name:   "NotAuthor",
			author: "Hacker",
			setup: func(m *mocks.MockPostRepository) {
				post := makeTestPost("Author")
				post.ID = id
				m.EXPECT().GetPostByID(gomock.Any(), id).Return(post, nil)
			},
			wantErr: ErrToggleComments,
		},
		{
			name:   "PostNotFound",
			author: "Author",
			setup: func(m *mocks.MockPostRepository) {
				m.EXPECT().GetPostByID(gomock.Any(), id).Return(nil, errors.New("not found"))
			},
			wantErr: ErrPostNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := mocks.NewMockPostRepository(ctrl)
			tc.setup(repo)
			svc := NewPostService(repo)

			_, err := svc.EnableComments(context.Background(), id, tc.author, false)
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Errorf("want %v, got %v", tc.wantErr, err)
			}
			if tc.wantErr == nil && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
