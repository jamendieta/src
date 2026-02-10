package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jamendieta/gopost-api/models"
)

type PostRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) Create(ctx context.Context, post *models.Post) error {
	query := "INSERT INTO posts (title, content, user_id) VALUES (?, ?, ?)"
	result, err := r.db.ExecContext(ctx, query, post.Title, post.Content, post.UserID)
	if err != nil {
		return fmt.Errorf("Error creating post: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("Error getting last insert ID: %w", err)
	}

	post.ID = uint(id)
	return nil
}

func (r *PostRepository) FindAll(ctx context.Context) ([]models.Post, error) {
	query := "SELECT id, title, content, user_id FROM posts"
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("Error finding all posts: %w", err)
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		post := models.Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.UserID)
		if err != nil {
			return nil, fmt.Errorf("Error scanning post: %w", err)
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func (r *PostRepository) FindByID(ctx context.Context, id uint) (*models.Post, error) {
	post := &models.Post{}
	query := "SELECT id, title, content, user_id FROM posts WHERE id = ?"
	row := r.db.QueryRowContext(ctx, query, id)
	err := row.Scan(&post.ID, &post.Title, &post.Content, &post.UserID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("Error finding post by id: %w", err)
	}
	return post, nil
}

func (r *PostRepository) FindByUserID(ctx context.Context, userID uint) ([]models.Post, error) {
	query := "SELECT id, title, content, user_id FROM posts WHERE user_id = ?"
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("Error finding posts by user id: %w", err)
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		post := models.Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.UserID)
		if err != nil {
			return nil, fmt.Errorf("Error scanning post: %w", err)
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func (r *PostRepository) Update(ctx context.Context, post *models.Post) error {
	query := "UPDATE posts SET title = ?, content = ? WHERE id = ?"
	result, err := r.db.ExecContext(ctx, query, post.Title, post.Content, post.ID)
	if err != nil {
		return fmt.Errorf("Error updating post: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("Error getting rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("No rows affected when updating post with ID %d", post.ID)
	}
	return nil
}

func (r *PostRepository) Delete(ctx context.Context, id uint) error {
	query := "DELETE FROM posts WHERE id = ?"
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("Error deleting post: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("Error getting rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("No rows affected when deleting post with ID %d", id)
	}
	return nil
}
