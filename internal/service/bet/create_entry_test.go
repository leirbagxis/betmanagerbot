package bet

import (
	"errors"
	"testing"
	"time"

	domain "betmanagerbot/internal/domain/bet"
	memory "betmanagerbot/internal/repository/memory/bet"
)

func TestCreateEntryService(t *testing.T) {
	folderRepo := memory.NewFolderRepository()
	entryRepo := memory.NewEntryRepository()

	createFolder := NewCreateFolderService(folderRepo)
	createEntry := NewCreateEntryService(folderRepo, entryRepo)

	now := time.Date(2026, 3, 16, 12, 0, 0, 0, time.UTC)

	_, err := createFolder.Execute(CreateFolderInput{
		ID:              "f1",
		UserID:          "u1",
		Name:            "NBA",
		InitialBankroll: 100,
		Now:             now,
	})
	if err != nil {
		t.Fatalf("unexpected error creating folder: %v", err)
	}

	t.Run("creates entry successfully", func(t *testing.T) {
		entry, err := createEntry.Execute(CreateEntryInput{
			ID:          "e1",
			UserID:      "u1",
			FolderID:    "f1",
			Name:        "Barcelona x Sevilla",
			Description: "Mais de 1.5 gols",
			Stake:       20,
			Odd:         1.80,
			Now:         now.Add(time.Hour),
		})
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if entry.Status != domain.StatusPending {
			t.Fatalf("expected pending, got %s", entry.Status)
		}
	})

	t.Run("fails when folder does not exist", func(t *testing.T) {
		_, err := createEntry.Execute(CreateEntryInput{
			ID:          "e2",
			UserID:      "u1",
			FolderID:    "missing",
			Name:        "Game",
			Description: "Desc",
			Stake:       10,
			Odd:         1.50,
			Now:         now,
		})
		if !errors.Is(err, memory.ErrFolderNotFound) {
			t.Fatalf("expected %v, got %v", memory.ErrFolderNotFound, err)
		}
	})

	t.Run("fails when folder belongs to another user", func(t *testing.T) {
		_, err := createEntry.Execute(CreateEntryInput{
			ID:          "e3",
			UserID:      "u2",
			FolderID:    "f1",
			Name:        "Game",
			Description: "Desc",
			Stake:       10,
			Odd:         1.50,
			Now:         now,
		})
		if !errors.Is(err, ErrForbiddenAccess) {
			t.Fatalf("expected %v, got %v", ErrForbiddenAccess, err)
		}
	})
}
