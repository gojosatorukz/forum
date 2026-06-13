package models

import (
	"context"
	"time"
)

type Category struct {
	Id   int
	Name string
}

type Comment struct {
	Id         int
	Content    string
	UserId     int
	PostId     int
	CreatedAt  string
	AuthorName string
	Likes      int
	Dislikes   int
	UserVote   int
}

type Post struct {
	Id         int
	Title      string
	Content    string
	CreatedAt  string
	UserId     int
	AuthorName string
	Categories []Category
	Likes      int
	Dislikes   int
	UserVote   int
}

type User struct {
	Id       int
	Username string
	Email    string
}

type Session struct {
	Token     string
	UserId    int
	ExpiresAt time.Time
}

type PostRepository interface {
	GetAll(ctx context.Context, filter string, userID int, categoryIDs []int, page int) ([]*Post, int, error)
	GetByID(ctx context.Context, id int) (*Post, error)
	Create(ctx context.Context, title, content string, userID int, categoryIDs []int) (int, error)
	Delete(ctx context.Context, postID, userID int) error
	GetCategories(ctx context.Context) ([]Category, error)
}

type UserRepository interface {
	Create(ctx context.Context, name, email, password string) (*Session, error)
	Login(ctx context.Context, identifier, password string) (*User, *Session, error)
	GetByID(ctx context.Context, id int) (*User, error)
	CreateSession(ctx context.Context, userId int) (*Session, error)
	GetUserByCookie(ctx context.Context, token string) (*User, error)
	DeleteSession(ctx context.Context, token string) error
}

type ReactionRepository interface {
	SetPostReaction(ctx context.Context, postId, userId, vote int) error
	SetCommentReaction(ctx context.Context, commentId, userId, vote int) error
	GetUserPostVote(ctx context.Context, postId, userId int) (int, error)
}

type CommentRepository interface {
	GetByPostID(ctx context.Context, postId int, userId int) ([]*Comment, error)
	Create(ctx context.Context, content string, userId int, postId int) error
	Delete(ctx context.Context, commentID, userID int) error
}
