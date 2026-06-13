package repository

import (
	"context"
	"database/sql"
)

type ReactionRepo struct {
	DB *sql.DB
}

func (r *ReactionRepo) SetPostReaction(ctx context.Context, postId, userId, vote int) error {
	var currentVote int
	err := r.DB.QueryRowContext(ctx,
		"SELECT vote FROM post_reactions WHERE post_id = ? AND user_id = ?",
		postId, userId,
	).Scan(&currentVote)

	r.DB.ExecContext(ctx, "DELETE FROM post_reactions WHERE post_id = ? AND user_id = ?", postId, userId)

	if err == sql.ErrNoRows || currentVote != vote {
		_, err = r.DB.ExecContext(ctx,
			"INSERT INTO post_reactions (post_id, user_id, vote) VALUES (?, ?, ?)",
			postId, userId, vote,
		)
		return err
	}
	return nil
}

func (r *ReactionRepo) SetCommentReaction(ctx context.Context, commentId, userId, vote int) error {
	var currentVote int
	err := r.DB.QueryRowContext(ctx,
		"SELECT vote FROM comment_reactions WHERE comment_id = ? AND user_id = ?",
		commentId, userId,
	).Scan(&currentVote)

	r.DB.ExecContext(ctx, "DELETE FROM comment_reactions WHERE comment_id = ? AND user_id = ?", commentId, userId)

	if err == sql.ErrNoRows || currentVote != vote {
		_, err = r.DB.ExecContext(ctx,
			"INSERT INTO comment_reactions (comment_id, user_id, vote) VALUES (?, ?, ?)",
			commentId, userId, vote,
		)
		return err
	}
	return nil
}

func (r *ReactionRepo) GetUserPostVote(ctx context.Context, postId, userId int) (int, error) {
	var vote int
	err := r.DB.QueryRowContext(ctx,
		"SELECT vote FROM post_reactions WHERE post_id = ? AND user_id = ?",
		postId, userId,
	).Scan(&vote)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return vote, err
}
