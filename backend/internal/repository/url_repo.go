package repository

import (
	"database/sql"
	"errors"

	"github.com/lib/pq"

	"github.com/jhanvi857/Shortify/backend/internal/model"
)

var (
	ErrNotFound      = errors.New("url not found")
	ErrAlreadyExists = errors.New("short code already exists")
)

type URLRepo struct {
	db *sql.DB
}

func NewURLRepo(db *sql.DB) *URLRepo {
	return &URLRepo{db: db}
}

func (r *URLRepo) Save(u *model.URL) error {
	var userID sql.NullInt64
	if u.UserID != nil {
		userID = sql.NullInt64{Int64: int64(*u.UserID), Valid: true}
	}

	var expiresAt sql.NullTime
	if u.ExpiresAt != nil {
		expiresAt = sql.NullTime{Time: *u.ExpiresAt, Valid: true}
	}

	err := r.db.QueryRow(
		`INSERT INTO urls (short_code, long_url, user_id, expires_at) VALUES ($1, $2, $3, $4) RETURNING id, created_at`,
		u.ShortCode, u.LongURL, userID, expiresAt,
	).Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (r *URLRepo) FindByCode(code string) (*model.URL, error) {
	u := &model.URL{}
	var userID sql.NullInt64
	var expiresAt sql.NullTime
	err := r.db.QueryRow(
		`SELECT id, short_code, long_url, user_id, expires_at, created_at FROM urls WHERE short_code = $1`,
		code,
	).Scan(&u.ID, &u.ShortCode, &u.LongURL, &userID, &expiresAt, &u.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if userID.Valid {
		uid := int(userID.Int64)
		u.UserID = &uid
	}
	if expiresAt.Valid {
		t := expiresAt.Time
		u.ExpiresAt = &t
	}
	return u, nil
}

func (r *URLRepo) ListByUser(userID int) ([]*model.URL, error) {
	rows, err := r.db.Query(
		`SELECT id, short_code, long_url, user_id, expires_at, created_at FROM urls WHERE user_id = $1 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	urls := make([]*model.URL, 0)
	for rows.Next() {
		u := &model.URL{}
		var uid sql.NullInt64
		var expiresAt sql.NullTime
		if err := rows.Scan(&u.ID, &u.ShortCode, &u.LongURL, &uid, &expiresAt, &u.CreatedAt); err != nil {
			return nil, err
		}
		if uid.Valid {
			v := int(uid.Int64)
			u.UserID = &v
		}
		if expiresAt.Valid {
			t := expiresAt.Time
			u.ExpiresAt = &t
		}
		urls = append(urls, u)
	}
	return urls, rows.Err()
}

func (r *URLRepo) DeleteByCodeForUser(code string, userID int) error {
	res, err := r.db.Exec(`DELETE FROM urls WHERE short_code = $1 AND user_id = $2`, code, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *URLRepo) DeleteAllForUser(userID int) error {
	_, err := r.db.Exec(`DELETE FROM urls WHERE user_id = $1`, userID)
	return err
}
