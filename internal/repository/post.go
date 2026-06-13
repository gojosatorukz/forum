package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"forum/internal/models"
)

type PostRepo struct {
	DB *sql.DB
}

func (pr *PostRepo) Create(ctx context.Context, title, content string, userId int, categoryIDs []int) (int, error) {
	tx, err := pr.DB.BeginTx(ctx, nil)
	if err != nil {
		return -1, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		"INSERT INTO posts (title, content, user_id) VALUES (?, ?, ?)",
		title, content, userId,
	)
	if err != nil {
		return -1, err
	}

	postId, err := result.LastInsertId()
	if err != nil {
		return -1, err
	}

	for _, catId := range categoryIDs {
		_, err := tx.ExecContext(ctx,
			"INSERT OR IGNORE INTO post_categories (post_id, category_id) VALUES (?, ?)",
			postId, catId,
		)
		if err != nil {
			return -1, err
		}
	}

	return int(postId), tx.Commit()
}

func (pr *PostRepo) GetByID(ctx context.Context, id int) (*models.Post, error) {
	query := `
		SELECT p.id, p.title, p.content, p.created_at, p.user_id, u.username,
			(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND vote = 1),
			(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND vote = -1)
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = ?`

	post := &models.Post{}
	var createdAt time.Time
	err := pr.DB.QueryRowContext(ctx, query, id).Scan(
		&post.Id, &post.Title, &post.Content, &createdAt,
		&post.UserId, &post.AuthorName, &post.Likes, &post.Dislikes,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	post.CreatedAt = createdAt.In(tz).Format("01.02.2006 15:04")

	cats, err := pr.getPostCategories(ctx, post.Id)
	if err != nil {
		return nil, err
	}
	post.Categories = cats
	return post, nil
}

func (pr *PostRepo) getPostCategories(ctx context.Context, postId int) ([]models.Category, error) {
	rows, err := pr.DB.QueryContext(ctx, `
		SELECT c.id, c.name FROM categories c
		JOIN post_categories pc ON c.id = pc.category_id
		WHERE pc.post_id = ?`, postId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.Id, &c.Name); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, nil
}

const postsPerPage = 10

func (pr *PostRepo) GetAll(ctx context.Context, filter string, userID int, categoryIDs []int, page int) ([]*models.Post, int, error) {
	joins := ""
	where := ""
	args := []any{}

	switch filter {
	case "created":
		where = " WHERE p.user_id = ?"
		args = append(args, userID)
	case "liked":
		joins = " JOIN post_reactions pr_f ON p.id = pr_f.post_id"
		where = " WHERE pr_f.user_id = ? AND pr_f.vote = 1"
		args = append(args, userID)
	default:
		if len(categoryIDs) > 0 {
			placeholders := strings.TrimSuffix(strings.Repeat("?,", len(categoryIDs)), ",")
			joins = " JOIN post_categories pc_f ON p.id = pc_f.post_id"
			where = fmt.Sprintf(" WHERE pc_f.category_id IN (%s)", placeholders)
			for _, id := range categoryIDs {
				args = append(args, id)
			}
		}
	}

	countQuery := "SELECT COUNT(DISTINCT p.id) FROM posts p JOIN users u ON p.user_id = u.id" + joins + where
	var total int
	if err := pr.DB.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	offset := (page - 1) * postsPerPage

	selectQuery := `
		SELECT DISTINCT p.id, p.title, p.content, p.created_at, p.user_id, u.username,
			(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND vote = 1),
			(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND vote = -1)
		FROM posts p
		JOIN users u ON p.user_id = u.id` + joins + where +
		" ORDER BY p.created_at DESC LIMIT ? OFFSET ?"

	pageArgs := append(args, postsPerPage, offset)
	rows, err := pr.DB.QueryContext(ctx, selectQuery, pageArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		post := &models.Post{}
		var createdAt time.Time
		err := rows.Scan(
			&post.Id, &post.Title, &post.Content, &createdAt,
			&post.UserId, &post.AuthorName, &post.Likes, &post.Dislikes,
		)
		if err != nil {
			return nil, 0, err
		}
		post.CreatedAt = createdAt.In(tz).Format("01.02.2006 15:04")
		cats, err := pr.getPostCategories(ctx, post.Id)
		if err != nil {
			return nil, 0, err
		}
		post.Categories = cats
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return posts, total, nil
}

func (pr *PostRepo) Delete(ctx context.Context, postID, userID int) error {
	var ownerID int
	err := pr.DB.QueryRowContext(ctx, "SELECT user_id FROM posts WHERE id = ?", postID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if ownerID != userID {
		return ErrForbidden
	}

	_, err = pr.DB.ExecContext(ctx, "DELETE FROM posts WHERE id = ?", postID)
	return err
}

func (pr *PostRepo) GetCategories(ctx context.Context) ([]models.Category, error) {
	rows, err := pr.DB.QueryContext(ctx, "SELECT id, name FROM categories ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.Id, &c.Name); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, nil
}
