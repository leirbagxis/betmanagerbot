package bet

import (
	"errors"
	"testing"
	"time"

	memory "betmanagerbot/internal/repository/memory/bet"
)

func TestDeleteEntryService(t *testing.T) {
	folderRepo := memory.NewFolderRepository()
	entryRepo := memory.NewEntryRepository()

	createFolder := NewCreateFolderService(folderRepo)
	createEntry := NewCreateEntryService(folderRepo, entryRepo)
	deleteEntry := NewDeleteEntryService(folderRepo, entryRepo)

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

	_, err = createEntry.Execute(CreateEntryInput{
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
		t.Fatalf("unexpected error creating entry: %v", err)
	}

	t.Run("deletes entry successfully", func(t *testing.T) {
		err := deleteEntry.Execute(DeleteEntryInput{
			UserID:  "u1",
			EntryID: "e1",
		})
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		_, err = entryRepo.GetByID("e1")
		if !errors.Is(err, memory.ErrEntryNotFound) {
			t.Fatalf("expected %v, got %v", memory.ErrEntryNotFound, err)
		}
	})

	t.Run("fails when entry does not exist", func(t *testing.T) {
		err := deleteEntry.Execute(DeleteEntryInput{
			UserID:  "u1",
			EntryID: "missing",
		})
		if !errors.Is(err, memory.ErrEntryNotFound) {
			t.Fatalf("expected %v, got %v", memory.ErrEntryNotFound, err)
		}
	})

	t.Run("fails when another user tries to delete", func(t *testing.T) {
		_, err := createEntry.Execute(CreateEntryInput{
			ID:          "e2",
			UserID:      "u1",
			FolderID:    "f1",
			Name:        "Real Madrid x Valencia",
			Description: "Casa vence",
			Stake:       10,
			Odd:         2.00,
			Now:         now.Add(2 * time.Hour),
		})
		if err != nil {
			t.Fatalf("unexpected error creating entry: %v", err)
		}

		err = deleteEntry.Execute(DeleteEntryInput{
			UserID:  "u2",
			EntryID: "e2",
		})
		if !errors.Is(err, ErrForbiddenAccess) {
			t.Fatalf("expected %v, got %v", ErrForbiddenAccess, err)
		}
	})
}
