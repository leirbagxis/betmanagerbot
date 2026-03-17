package bet

import (
	"errors"
	"testing"
	"time"
)

func TestNewFolder(t *testing.T) {
	now := time.Date(2026, 3, 16, 12, 0, 0, 0, time.UTC)

	t.Run("creates valid folder", func(t *testing.T) {
		folder, err := NewFolder("f1", "u1", "NBA", 100, now)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if folder.ID != "f1" {
			t.Fatalf("expected ID f1, got %s", folder.ID)
		}

		if folder.UserID != "u1" {
			t.Fatalf("expected UserID u1, got %s", folder.UserID)
		}

		if folder.Name != "NBA" {
			t.Fatalf("expected Name NBA, got %s", folder.Name)
		}

		if folder.InitialBankroll != 100 {
			t.Fatalf("expected InitialBankroll 100, got %v", folder.InitialBankroll)
		}
	})

	t.Run("creates folder with zero bankroll", func(t *testing.T) {
		folder, err := NewFolder("f2", "u1", "Alavancagem", 0, now)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if folder.InitialBankroll != 0 {
			t.Fatalf("expected InitialBankroll 0, got %v", folder.InitialBankroll)
		}
	})

	t.Run("fails with empty id", func(t *testing.T) {
		_, err := NewFolder("", "u1", "NBA", 100, now)
		if !errors.Is(err, ErrFolderIDRequired) {
			t.Fatalf("expected %v, got %v", ErrFolderIDRequired, err)
		}
	})

	t.Run("fails with empty user id", func(t *testing.T) {
		_, err := NewFolder("f1", "", "NBA", 100, now)
		if !errors.Is(err, ErrUserIDRequired) {
			t.Fatalf("expected %v, got %v", ErrUserIDRequired, err)
		}
	})

	t.Run("fails with empty name", func(t *testing.T) {
		_, err := NewFolder("f1", "u1", "   ", 100, now)
		if !errors.Is(err, ErrInvalidFolderName) {
			t.Fatalf("expected %v, got %v", ErrInvalidFolderName, err)
		}
	})

	t.Run("fails with negative bankroll", func(t *testing.T) {
		_, err := NewFolder("f1", "u1", "NBA", -1, now)
		if !errors.Is(err, ErrNegativeBankroll) {
			t.Fatalf("expected %v, got %v", ErrNegativeBankroll, err)
		}
	})
}
