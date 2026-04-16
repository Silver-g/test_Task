package graphql

import (
	"forum_service/internal/boundary"
	"forum_service/internal/service/commentservice"
	"forum_service/internal/service/postservice"
	"sync"

	"github.com/google/uuid"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	PostService    postservice.PostService
	CommentService commentservice.CommentService

	SubMu       sync.Mutex
	Subscribers map[uuid.UUID][]chan *boundary.Comment
}
