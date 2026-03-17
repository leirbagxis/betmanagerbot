package bet

import (
	"errors"
	"testing"
	"time"

	domain "betmanagerbot/internal/domain/bet"
	memory "betmanagerbot/internal/repository/memory/bet"
)

func TestGetFolderDetailsService(t *testing.T) {
	folderRepo := memory.NewFolderRepository()
	entryRepo := memory.NewEntryRepository()

	createFolder := NewCreateFolderService(folderRepo)
	createEntry := NewCreateEntryService(folderRepo, entryRepo)
	settleEntry := NewSettleEntryService(folderRepo, entryRepo)
	getDetails := NewGetFolderDetailsService(folderRepo, entryRepo)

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

	_, err = createEntry.Execute(CreateEntryInput{
		ID:          "e2",
		UserID:      "u1",
		FolderID:    "f1",
		Name:        "Real Madrid x Valencia",
		Description: "Vitória do mandante",
		Stake:       10,
		Odd:         2.00,
		Now:         now.Add(2 * time.Hour),
	})
	if err != nil {
		t.Fatalf("unexpected error creating entry: %v", err)
	}

	_, err = settleEntry.Execute(SettleEntryInput{
		UserID:  "u1",
		EntryID: "e1",
		Status:  domain.StatusGreen,
		Now:     now.Add(3 * time.Hour),
	})
	if err != nil {
		t.Fatalf("unexpected error settling entry: %v", err)
	}

	_, err = settleEntry.Execute(SettleEntryInput{
		UserID:  "u1",
		EntryID: "e2",
		Status:  domain.StatusRed,
		Now:     now.Add(4 * time.Hour),
	})
	if err != nil {
		t.Fatalf("unexpected error settling entry: %v", err)
	}

	t.Run("gets folder details successfully", func(t *testing.T) {
		details, err := getDetails.Execute("u1", "f1")
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if details.Folder.ID != "f1" {
			t.Fatalf("expected folder id f1, got %s", details.Folder.ID)
		}

		if len(details.Entries) != 2 {
			t.Fatalf("expected 2 entries, got %d", len(details.Entries))
		}

		if !almostEqual(details.Stats.TotalProfit, 6) {
			t.Fatalf("expected total profit 6, got %v", details.Stats.TotalProfit)
		}

		if !almostEqual(details.Stats.CurrentBankroll, 106) {
			t.Fatalf("expected current bankroll 106, got %v", details.Stats.CurrentBankroll)
		}

		if !almostEqual(details.Stats.WinRate, 50) {
			t.Fatalf("expected winrate 50, got %v", details.Stats.WinRate)
		}
	})

	t.Run("fails when another user tries to access folder", func(t *testing.T) {
		_, err := getDetails.Execute("u2", "f1")
		if !errors.Is(err, ErrForbiddenAccess) {
			t.Fatalf("expected %v, got %v", ErrForbiddenAccess, err)
		}
	})
}
