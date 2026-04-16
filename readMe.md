# Forum Service

GraphQL-сервис для постов и иерархических комментариев.
## Запуск

### Через docker (PostgreSQL)

```bash
docker compose up --build
```

Поднимет PostgreSQL и сервис. Миграции применятся автоматически при первом старте.

Playground: `http://localhost:8080/`

### Локально (in-memory)

```bash
go run cmd/main.go --storage=inmemory
```

### Локально (PostgreSQL)

```bash
go run cmd/main.go --storage=postgres --database-url="postgres://postgres:postgres@localhost:5432/forum_db?sslmode=disable"
```

## Флаги запуска

| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `--storage` | `inmemory` | Тип хранилища: `inmemory` или `postgres` |
| `--database-url` | `""` | Строка подключения к PostgreSQL. Альтернативно — переменная окружения `DATABASE_URL` |

## Примеры запросов

### Создать пост

```graphql
mutation {
  createPost(input: {
    title: "Первый пост"
    content: "Текст поста"
    author: "Егор"
    commentsEnabled: true
  }) {
    id
    title
    author
  }
}
```

### Получить список постов

```graphql
query {
  posts(limit: 10, offset: 0) {
    id
    title
    author
    createdAt
  }
}
```

### Получить пост с комментариями

```graphql
query {
  post(id: "UUID_ПОСТА") {
    title
    content
    comments(limit: 10) {
      id
      content
      author
      replies(limit: 5) {
        id
        content
        author
      }
    }
  }
}
```

### Оставить комментарий

```graphql
mutation {
  createComment(input: {
    postId: "UUID_ПОСТА"
    author: "Вася"
    content: "Текст коммента"
  }) {
    id
    content
  }
}
```

### Ответить на комментарий

```graphql
mutation {
  createComment(input: {
    postId: "UUID_ПОСТА"
    parentId: "UUID_РОДИТЕЛЬСКОГО_КОММЕНТА"
    author: "Петя"
    content: "Ответ"
  }) {
    id
    parentId
    content
  }
}
```

### Запретить/разрешить комментарии (только автор)

```graphql
mutation {
  enableComments(input: {
    postId: "UUID_ПОСТА"
    author: "Егор"
    commentsEnabled: false
  }) {
    id
    commentsEnabled
  }
}
```
### Подписка на новые комментарии поста 
```graphql
subscription {
  commentAdded(postId: "UUID_ПОСТА") {
    id
    content
    author
    parentId
    createdAt
  }
}
```
### Тесты

```bash
go test ./...
```