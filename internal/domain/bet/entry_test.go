package bet

import (
	"errors"
	"math"
	"testing"
	"time"
)

func almostEqual(a, b float64) bool {
	const epsilon = 0.000001
	return math.Abs(a-b) < epsilon
}

func TestNewEntry(t *testing.T) {
	now := time.Date(2026, 3, 16, 12, 0, 0, 0, time.UTC)

	t.Run("creates valid entry", func(t *testing.T) {
		entry, err := NewEntry("e1", "f1", "Barcelona x Sevilla", "Mais de 1.5 gols", 20, 1.80, now)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if entry.Status != StatusPending {
			t.Fatalf("expected status pending, got %s", entry.Status)
		}

		if entry.Profit != 0 {
			t.Fatalf("expected profit 0, got %v", entry.Profit)
		}
	})

	t.Run("fails with empty id", func(t *testing.T) {
		_, err := NewEntry("", "f1", "Jogo", "desc", 10, 1.5, now)
		if !errors.Is(err, ErrEntryIDRequired) {
			t.Fatalf("expected %v, got %v", ErrEntryIDRequired, err)
		}
	})

	t.Run("fails with empty folder id", func(t *testing.T) {
		_, err := NewEntry("e1", "", "Jogo", "desc", 10, 1.5, now)
		if !errors.Is(err, ErrFolderIDRequired) {
			t.Fatalf("expected %v, got %v", ErrFolderIDRequired, err)
		}
	})

	t.Run("fails with empty name", func(t *testing.T) {
		_, err := NewEntry("e1", "f1", "   ", "desc", 10, 1.5, now)
		if !errors.Is(err, ErrInvalidEntryName) {
			t.Fatalf("expected %v, got %v", ErrInvalidEntryName, err)
		}
	})

	t.Run("fails with zero stake", func(t *testing.T) {
		_, err := NewEntry("e1", "f1", "Jogo", "desc", 0, 1.5, now)
		if !errors.Is(err, ErrInvalidStake) {
			t.Fatalf("expected %v, got %v", ErrInvalidStake, err)
		}
	})

	t.Run("fails with negative stake", func(t *testing.T) {
		_, err := NewEntry("e1", "f1", "Jogo", "desc", -10, 1.5, now)
		if !errors.Is(err, ErrInvalidStake) {
			t.Fatalf("expected %v, got %v", ErrInvalidStake, err)
		}
	})

	t.Run("fails with odd equal to one", func(t *testing.T) {
		_, err := NewEntry("e1", "f1", "Jogo", "desc", 10, 1.0, now)
		if !errors.Is(err, ErrInvalidOdd) {
			t.Fatalf("expected %v, got %v", ErrInvalidOdd, err)
		}
	})

	t.Run("fails with odd lower than one", func(t *testing.T) {
		_, err := NewEntry("e1", "f1", "Jogo", "desc", 10, 0.99, now)
		if !errors.Is(err, ErrInvalidOdd) {
			t.Fatalf("expected %v, got %v", ErrInvalidOdd, err)
		}
	})
}

func TestEntrySettle(t *testing.T) {
	createdAt := time.Date(2026, 3, 16, 12, 0, 0, 0, time.UTC)
	settledAt := createdAt.Add(2 * time.Hour)

	t.Run("settles green correctly", func(t *testing.T) {
		entry, err := NewEntry("e1", "f1", "Jogo", "desc", 20, 1.80, createdAt)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		err = entry.SettleGreen(settledAt)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if entry.Status != StatusGreen {
			t.Fatalf("expected green, got %s", entry.Status)
		}

		if !almostEqual(entry.Profit, 16) {
			t.Fatalf("expected profit 16, got %v", entry.Profit)
		}
	})

	t.Run("settles red correctly", func(t *testing.T) {
		entry, err := NewEntry("e2", "f1", "Jogo", "desc", 20, 1.80, createdAt)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		err = entry.SettleRed(settledAt)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if entry.Status != StatusRed {
			t.Fatalf("expected red, got %s", entry.Status)
		}

		if !almostEqual(entry.Profit, -20) {
			t.Fatalf("expected profit -20, got %v", entry.Profit)
		}
	})

	t.Run("settles void correctly", func(t *testing.T) {
		entry, err := NewEntry("e3", "f1", "Jogo", "desc", 20, 1.80, createdAt)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		err = entry.SettleVoid(settledAt)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if entry.Status != StatusVoid {
			t.Fatalf("expected void, got %s", entry.Status)
		}

		if !almostEqual(entry.Profit, 0) {
			t.Fatalf("expected profit 0, got %v", entry.Profit)
		}
	})

	t.Run("cannot settle twice", func(t *testing.T) {
		entry, err := NewEntry("e4", "f1", "Jogo", "desc", 20, 1.80, createdAt)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if err := entry.SettleGreen(settledAt); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		err = entry.SettleRed(settledAt.Add(time.Hour))
		if !errors.Is(err, ErrEntryAlreadySettled) {
			t.Fatalf("expected %v, got %v", ErrEntryAlreadySettled, err)
		}
	})
}
