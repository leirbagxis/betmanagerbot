package bet

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	domain "betmanagerbot/internal/domain/bet"
)

var ErrEntryNotFound = errors.New("entry not found")

type EntryRepository struct {
	db *pgxpool.Pool
}

func NewEntryRepository(db *pgxpool.Pool) *EntryRepository {
	return &EntryRepository{db: db}
}

func (r *EntryRepository) Save(entry domain.Entry) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.db.Exec(ctx, `
		INSERT INTO entries (
			id, folder_id, name, description, stake, odd, status, profit, created_at, settled_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	`,
		entry.ID,
		entry.FolderID,
		entry.Name,
		entry.Description,
		entry.Stake,
		entry.Odd,
		entry.Status,
		entry.Profit,
		entry.CreatedAt,
		entry.SettledAt,
	)

	return err
}

func (r *EntryRepository) GetByID(id string) (domain.Entry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	row := r.db.QueryRow(ctx, `
		SELECT id, folder_id, name, description, stake, odd, status, profit, created_at, settled_at
		FROM entries
		WHERE id = $1
	`, id)

	var e domain.Entry

	err := row.Scan(
		&e.ID,
		&e.FolderID,
		&e.Name,
		&e.Description,
		&e.Stake,
		&e.Odd,
		&e.Status,
		&e.Profit,
		&e.CreatedAt,
		&e.SettledAt,
	)
	if err != nil {
		return domain.Entry{}, ErrEntryNotFound
	}

	return e, nil
}

func (r *EntryRepository) ListByFolderID(folderID string) ([]domain.Entry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := r.db.Query(ctx, `
		SELECT id, folder_id, name, description, stake, odd, status, profit, created_at, settled_at
		FROM entries
		WHERE folder_id = $1
		ORDER BY created_at ASC
	`, folderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]domain.Entry, 0)

	for rows.Next() {
		var e domain.Entry

		if err := rows.Scan(
			&e.ID,
			&e.FolderID,
			&e.Name,
			&e.Description,
			&e.Stake,
			&e.Odd,
			&e.Status,
			&e.Profit,
			&e.CreatedAt,
			&e.SettledAt,
		); err != nil {
			return nil, err
		}

		result = append(result, e)
	}

	return result, nil
}

func (r *EntryRepository) Update(entry domain.Entry) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd, err := r.db.Exec(ctx, `
		UPDATE entries
		SET
			folder_id = $2,
			name = $3,
			description = $4,
			stake = $5,
			odd = $6,
			status = $7,
			profit = $8,
			created_at = $9,
			settled_at = $10
		WHERE id = $1
	`,
		entry.ID,
		entry.FolderID,
		entry.Name,
		entry.Description,
		entry.Stake,
		entry.Odd,
		entry.Status,
		entry.Profit,
		entry.CreatedAt,
		entry.SettledAt,
	)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return ErrEntryNotFound
	}

	return nil
}

func (r *EntryRepository) Delete(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd, err := r.db.Exec(ctx, `DELETE FROM entries WHERE id = $1`, id)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return ErrEntryNotFound
	}

	return nil
}
