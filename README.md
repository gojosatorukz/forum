# Forum

Учебный веб-форум на Go + SQLite.

Проект реализует базовый функционал форума по заданию:
- регистрация и логин пользователей;
- сессии через cookies (одна активная сессия на пользователя);
- создание постов и комментариев;
- лайки/дизлайки для постов и комментариев;
- категории постов;
- фильтрация постов (по категориям, созданным и лайкнутым);
- контейнеризация через Docker.

## Технологии

- Go
- SQLite (`github.com/mattn/go-sqlite3`)
- Bcrypt (`golang.org/x/crypto/bcrypt`)
- UUID (`github.com/google/uuid`)
- HTML/CSS (без фронтенд-фреймворков)
- Docker / Docker Compose

## Функциональность

### Аутентификация
- Регистрация по `username`, `email`, `password`.
- Проверка уникальности `email` и `username`.
- Пароли хранятся в хешированном виде (`bcrypt`).
- Логин по email или username + password.
- Сессии хранятся в БД (`sessions`), с `expires_at`.
- Политика одной активной сессии: при новом логине старые сессии пользователя удаляются.

### Форум
- Только авторизованные пользователи могут:
  - создавать посты;
  - писать комментарии;
  - ставить лайк/дизлайк постам и комментариям.
- Гости могут:
  - просматривать посты и комментарии;
  - видеть количество лайков/дизлайков.
- При создании поста можно выбрать одну или несколько категорий.

### Фильтры
- Все посты;
- Посты по категориям;
- Посты текущего пользователя (`created`);
- Лайкнутые текущим пользователем посты (`liked`).

## Структура проекта

```text
.
├── cmd/web/main.go                # Точка входа, роуты, запуск HTTP-сервера
├── internal/
│   ├── handlers/                  # HTTP-обработчики, middleware, templates
│   ├── models/                    # Доменные модели и интерфейсы репозиториев
│   └── repository/                # Работа с SQLite (users/posts/comments/reactions)
├── ui/
│   ├── html/                      # HTML-шаблоны
│   └── static/                    # CSS и статика
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── README.md
```

## База данных

Схема находится в `internal/repository/schema.sql` и содержит таблицы:
- `users`
- `posts`
- `categories`
- `post_categories`
- `comments`
- `post_reactions`
- `comment_reactions`
- `sessions`

При старте приложения:
- создаются таблицы (если отсутствуют);
- включаются foreign keys;
- добавляются базовые категории.

## Запуск

### Вариант 1: Docker (рекомендуется)

```bash
docker compose up --build
```

Приложение будет доступно по адресу:

```text
http://localhost:8080
```

Остановка:

```bash
docker compose down
```

### Вариант 2: Локально

Требуется установленный Go и SQLite toolchain для `go-sqlite3`.

```bash
go mod download
go run ./cmd/web/main.go
```

Открыть в браузере:

```text
http://localhost:8080
```

## Основные маршруты

### Публичные
- `GET /` — главная страница с постами
- `GET /posts/{id}` — страница поста
- `GET /login` — форма логина
- `GET /register` — форма регистрации
- `GET /static/*` — статика

### Только для авторизованных
- `GET /posts/create` — форма создания поста
- `POST /posts/create` — создание поста
- `POST /posts/{id}/comment` — создание комментария
- `POST /posts/{id}/reaction` — реакция на пост
- `POST /comments/{id}/reaction` — реакция на комментарий
- `POST /posts/{id}/delete` — удаление поста (только владелец)
- `POST /comments/{id}/delete` — удаление комментария (только владелец)
- `POST /logout` — выход

## Проверка через SQLite CLI

После действий в приложении можно проверить данные напрямую:

```bash
sqlite3 forum.db
```

Примеры:

```sql
SELECT * FROM users;
SELECT * FROM posts;
SELECT * FROM comments;
```
