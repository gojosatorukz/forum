package repository

import (
	"context"
	"database/sql"
	"time"

	"forum/internal/models"
)

type CommentRepo struct {
	DB *sql.DB
}

func (cr *CommentRepo) Create(ctx context.Context, content string, userId int, postId int) error {
	_, err := cr.DB.ExecContext(ctx,
		"INSERT INTO comments (content, user_id, post_id) VALUES (?, ?, ?)",
		content, userId, postId,
	)
	return err
}

func (cr *CommentRepo) GetByPostID(ctx context.Context, postId int, userId int) ([]*models.Comment, error) {
	query := `
		SELECT c.id, c.content, c.user_id, c.post_id, c.created_at, u.username,
			(SELECT COUNT(*) FROM comment_reactions WHERE comment_id = c.id AND vote = 1),
			(SELECT COUNT(*) FROM comment_reactions WHERE comment_id = c.id AND vote = -1),
			COALESCE((SELECT vote FROM comment_reactions WHERE comment_id = c.id AND user_id = ?), 0)
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC`

	rows, err := cr.DB.QueryContext(ctx, query, userId, postId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*models.Comment
	for rows.Next() {
		c := &models.Comment{}
		var createdAt time.Time
		err := rows.Scan(
			&c.Id, &c.Content, &c.UserId, &c.PostId, &createdAt,
			&c.AuthorName, &c.Likes, &c.Dislikes, &c.UserVote,
		)
		if err != nil {
			return nil, err
		}
		c.CreatedAt = createdAt.In(tz).Format("01.02.2006 15:04")
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

func (cr *CommentRepo) Delete(ctx context.Context, commentID, userID int) error {
	var ownerID int
	err := cr.DB.QueryRowContext(ctx, "SELECT user_id FROM comments WHERE id = ?", commentID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if ownerID != userID {
		return ErrForbidden
	}

	_, err = cr.DB.ExecContext(ctx, "DELETE FROM comments WHERE id = ?", commentID)
	return err
}
