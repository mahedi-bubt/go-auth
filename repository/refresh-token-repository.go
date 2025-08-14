package repository

import (
    "database/sql"
    "errors"
    "go-auth/models"
)

type RefreshTokenRepository struct {
    db *sql.DB
}

func NewRefreshTokenRepository(db *sql.DB) *RefreshTokenRepository {
    return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(token *models.RefreshToken) error {
    query := `
        INSERT INTO refresh_tokens (user_id, token, expires_at)
        VALUES ($1, $2, $3)
        RETURNING id, created_at
    `
    return r.db.QueryRow(
        query,
        token.UserID,
        token.Token,
        token.ExpiresAt,
    ).Scan(&token.ID, &token.CreatedAt)
}

func (r *RefreshTokenRepository) GetByToken(token string) (*models.RefreshToken, error) {
    query := `
        SELECT id, user_id, token, expires_at, created_at
        FROM refresh_tokens
        WHERE token = $1
    `
    
    result := &models.RefreshToken{}
    err := r.db.QueryRow(query, token).Scan(
        &result.ID,
        &result.UserID,
        &result.Token,
        &result.ExpiresAt,
        &result.CreatedAt,
    )
    
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, errors.New("refresh token not found")
        }
        return nil, err
    }
    
    return result, nil
}

func (r *RefreshTokenRepository) Delete(id int) error {
    _, err := r.db.Exec("DELETE FROM refresh_tokens WHERE id = $1", id)
    return err
}