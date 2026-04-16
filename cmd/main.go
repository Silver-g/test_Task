package main

import (
	"log"
	"net/http"

	"forum_service/internal/boundary"
	"forum_service/internal/config"
	graphqlHandler "forum_service/internal/handler/graphql"
	"forum_service/internal/service/commentservice"
	"forum_service/internal/service/postservice"
	"forum_service/internal/storage"
	"forum_service/internal/storage/inmemory"
	"forum_service/internal/storage/postgres"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/google/uuid"
)

func main() {
	cfg := config.Load()

	var (
		postRepo    storage.PostRepository
		commentRepo storage.CommentRepository
	)

	switch cfg.StorageType {
	case "inmemory":
		log.Println("Using in-memory storage")
		postRepo = inmemory.NewMemoryPostRepo()
		commentRepo = inmemory.NewMemoryCommentRepo()
	case "postgres":
		log.Println("Using PostgreSQL storage")
		db, err := storage.NewConnection(cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}
		defer db.Close()
		postRepo = postgres.NewPostRepo(db)
		commentRepo = postgres.NewCommentRepo(db)
	default:
		log.Fatalf("Unknown storage type: %s", cfg.StorageType)
	}

	postService := postservice.NewPostService(postRepo)
	commentService := commentservice.NewCommentService(commentRepo, postRepo)

	resolver := &graphqlHandler.Resolver{
		PostService:    postService,
		CommentService: commentService,
		Subscribers:    make(map[uuid.UUID][]chan *boundary.Comment),
	}

	srv := handler.NewDefaultServer(
		graphqlHandler.NewExecutableSchema(graphqlHandler.Config{Resolvers: resolver}),
	)
	srv.AddTransport(&transport.Websocket{})
	http.Handle("/", playground.Handler("Forum GraphQL", "/query"))
	http.Handle("/query", srv)

	log.Println("Server running at http://localhost:8080/")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
