package bet

import (
	"errors"
	"testing"
	"time"

	domain "betmanagerbot/internal/domain/bet"
	memory "betmanagerbot/internal/repository/memory/bet"
)

func TestSettleEntryService(t *testing.T) {
	folderRepo := memory.NewFolderRepository()
	entryRepo := memory.NewEntryRepository()

	createFolder := NewCreateFolderService(folderRepo)
	createEntry := NewCreateEntryService(folderRepo, entryRepo)
	settleEntry := NewSettleEntryService(folderRepo, entryRepo)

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

	t.Run("settles green successfully", func(t *testing.T) {
		entry, err := settleEntry.Execute(SettleEntryInput{
			UserID:  "u1",
			EntryID: "e1",
			Status:  domain.StatusGreen,
			Now:     now.Add(2 * time.Hour),
		})
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if entry.Status != domain.StatusGreen {
			t.Fatalf("expected green, got %s", entry.Status)
		}

		if !almostEqual(entry.Profit, 16) {
			t.Fatalf("expected profit 16, got %v", entry.Profit)
		}
	})

	t.Run("fails settling twice", func(t *testing.T) {
		_, err := settleEntry.Execute(SettleEntryInput{
			UserID:  "u1",
			EntryID: "e1",
			Status:  domain.StatusRed,
			Now:     now.Add(3 * time.Hour),
		})
		if !errors.Is(err, domain.ErrEntryAlreadySettled) {
			t.Fatalf("expected %v, got %v", domain.ErrEntryAlreadySettled, err)
		}
	})

	t.Run("fails with invalid status", func(t *testing.T) {
		_, err := createEntry.Execute(CreateEntryInput{
			ID:          "e2",
			UserID:      "u1",
			FolderID:    "f1",
			Name:        "Another Game",
			Description: "Desc",
			Stake:       10,
			Odd:         1.90,
			Now:         now.Add(4 * time.Hour),
		})
		if err != nil {
			t.Fatalf("unexpected error creating entry: %v", err)
		}

		_, err = settleEntry.Execute(SettleEntryInput{
			UserID:  "u1",
			EntryID: "e2",
			Status:  domain.Status("invalid"),
			Now:     now.Add(5 * time.Hour),
		})
		if !errors.Is(err, domain.ErrInvalidStatus) {
			t.Fatalf("expected %v, got %v", domain.ErrInvalidStatus, err)
		}
	})

	t.Run("fails when another user tries to settle", func(t *testing.T) {
		_, err := createEntry.Execute(CreateEntryInput{
			ID:          "e3",
			UserID:      "u1",
			FolderID:    "f1",
			Name:        "Third Game",
			Description: "Desc",
			Stake:       10,
			Odd:         2.00,
			Now:         now.Add(6 * time.Hour),
		})
		if err != nil {
			t.Fatalf("unexpected error creating entry: %v", err)
		}

		_, err = settleEntry.Execute(SettleEntryInput{
			UserID:  "u2",
			EntryID: "e3",
			Status:  domain.StatusGreen,
			Now:     now.Add(7 * time.Hour),
		})
		if !errors.Is(err, ErrForbiddenAccess) {
			t.Fatalf("expected %v, got %v", ErrForbiddenAccess, err)
		}
	})
}
