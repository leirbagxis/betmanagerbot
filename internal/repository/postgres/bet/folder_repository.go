package bet

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	domain "betmanagerbot/internal/domain/bet"
)

var ErrFolderNotFound = errors.New("folder not found")

type FolderRepository struct {
	db *pgxpool.Pool
}

func NewFolderRepository(db *pgxpool.Pool) *FolderRepository {
	return &FolderRepository{db: db}
}

func (r *FolderRepository) Save(folder domain.Folder) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.db.Exec(ctx, `
		INSERT INTO folders (id, user_id, name, initial_bankroll, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`,
		folder.ID,
		folder.UserID,
		folder.Name,
		folder.InitialBankroll,
		folder.CreatedAt,
		folder.UpdatedAt,
	)

	return err
}

func (r *FolderRepository) GetByID(id string) (domain.Folder, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	row := r.db.QueryRow(ctx, `
		SELECT id, user_id, name, initial_bankroll, created_at, updated_at
		FROM folders
		WHERE id = $1
	`, id)

	var f domain.Folder

	err := row.Scan(
		&f.ID,
		&f.UserID,
		&f.Name,
		&f.InitialBankroll,
		&f.CreatedAt,
		&f.UpdatedAt,
	)
	if err != nil {
		return domain.Folder{}, ErrFolderNotFound
	}

	return f, nil
}

func (r *FolderRepository) ListByUserID(userID string) ([]domain.Folder, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, name, initial_bankroll, created_at, updated_at
		FROM folders
		WHERE user_id = $1
		ORDER BY created_at ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]domain.Folder, 0)

	for rows.Next() {
		var f domain.Folder

		if err := rows.Scan(
			&f.ID,
			&f.UserID,
			&f.Name,
			&f.InitialBankroll,
			&f.CreatedAt,
			&f.UpdatedAt,
		); err != nil {
			return nil, err
		}

		result = append(result, f)
	}

	return result, nil
}

func (r *FolderRepository) Delete(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd, err := r.db.Exec(ctx, `DELETE FROM folders WHERE id = $1`, id)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return ErrFolderNotFound
	}

	return nil
}
