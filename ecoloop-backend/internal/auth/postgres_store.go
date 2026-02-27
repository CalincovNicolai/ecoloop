package auth

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type PostgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) EnsureSchema(ctx context.Context) error {
	const query = `
CREATE TABLE IF NOT EXISTS users (
  email TEXT PRIMARY KEY,
  password_hash TEXT NOT NULL,
  organization_name TEXT NOT NULL,
  organization_type TEXT NOT NULL,
  role TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`
	_, err := r.db.ExecContext(ctx, query)
	return err
}

func (r *PostgresUserRepository) Create(ctx context.Context, user User) error {
	const query = `
INSERT INTO users (email, password_hash, organization_name, organization_type, role, created_at)
VALUES ($1, $2, $3, $4, $5, $6);`

	_, err := r.db.ExecContext(ctx, query,
		NormalizeEmail(user.Email),
		user.PasswordHash,
		user.OrganizationName,
		string(user.OrganizationType),
		user.Role,
		user.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrEmailAlreadyExists
		}
	}
	return err
}

func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (User, error) {
	const query = `
SELECT email, password_hash, organization_name, organization_type, role, created_at
FROM users
WHERE email = $1;`

	var user User
	var organizationType string
	err := r.db.QueryRowContext(ctx, query, NormalizeEmail(email)).Scan(
		&user.Email,
		&user.PasswordHash,
		&user.OrganizationName,
		&organizationType,
		&user.Role,
		&user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, err
	}
	user.OrganizationType = OrganizationType(organizationType)
	return user, nil
}
