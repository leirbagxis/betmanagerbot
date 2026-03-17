package bet

import (
	"testing"
	"time"
)

func TestCalculateStats(t *testing.T) {
	now := time.Date(2026, 3, 16, 12, 0, 0, 0, time.UTC)

	folder, err := NewFolder("f1", "u1", "NBA", 100, now)
	if err != nil {
		t.Fatalf("unexpected error creating folder: %v", err)
	}

	t.Run("folder without entries", func(t *testing.T) {
		stats := CalculateStats(folder, nil)

		if stats.TotalEntries != 0 {
			t.Fatalf("expected TotalEntries 0, got %d", stats.TotalEntries)
		}

		if !almostEqual(stats.CurrentBankroll, 100) {
			t.Fatalf("expected CurrentBankroll 100, got %v", stats.CurrentBankroll)
		}

		if !almostEqual(stats.TotalProfit, 0) {
			t.Fatalf("expected TotalProfit 0, got %v", stats.TotalProfit)
		}
	})

	t.Run("one green entry", func(t *testing.T) {
		entry, _ := NewEntry("e1", "f1", "Jogo", "desc", 20, 1.80, now)
		_ = entry.SettleGreen(now.Add(time.Hour))

		stats := CalculateStats(folder, []Entry{entry})

		if stats.Greens != 1 {
			t.Fatalf("expected Greens 1, got %d", stats.Greens)
		}

		if !almostEqual(stats.TotalProfit, 16) {
			t.Fatalf("expected TotalProfit 16, got %v", stats.TotalProfit)
		}

		if !almostEqual(stats.CurrentBankroll, 116) {
			t.Fatalf("expected CurrentBankroll 116, got %v", stats.CurrentBankroll)
		}

		if !almostEqual(stats.WinRate, 100) {
			t.Fatalf("expected WinRate 100, got %v", stats.WinRate)
		}

		if !almostEqual(stats.ROI, 80) {
			t.Fatalf("expected ROI 80, got %v", stats.ROI)
		}
	})

	t.Run("one red entry", func(t *testing.T) {
		entry, _ := NewEntry("e2", "f1", "Jogo", "desc", 20, 1.80, now)
		_ = entry.SettleRed(now.Add(time.Hour))

		stats := CalculateStats(folder, []Entry{entry})

		if stats.Reds != 1 {
			t.Fatalf("expected Reds 1, got %d", stats.Reds)
		}

		if !almostEqual(stats.TotalProfit, -20) {
			t.Fatalf("expected TotalProfit -20, got %v", stats.TotalProfit)
		}

		if !almostEqual(stats.CurrentBankroll, 80) {
			t.Fatalf("expected CurrentBankroll 80, got %v", stats.CurrentBankroll)
		}

		if !almostEqual(stats.WinRate, 0) {
			t.Fatalf("expected WinRate 0, got %v", stats.WinRate)
		}

		if !almostEqual(stats.ROI, -100) {
			t.Fatalf("expected ROI -100, got %v", stats.ROI)
		}
	})

	t.Run("mixed entries", func(t *testing.T) {
		e1, _ := NewEntry("e1", "f1", "Green", "desc", 20, 2.00, now)
		e2, _ := NewEntry("e2", "f1", "Red", "desc", 10, 1.50, now)
		e3, _ := NewEntry("e3", "f1", "Void", "desc", 15, 1.70, now)
		e4, _ := NewEntry("e4", "f1", "Pending", "desc", 12, 1.90, now)

		_ = e1.SettleGreen(now.Add(time.Hour))
		_ = e2.SettleRed(now.Add(time.Hour))
		_ = e3.SettleVoid(now.Add(time.Hour))

		stats := CalculateStats(folder, []Entry{e1, e2, e3, e4})

		if stats.TotalEntries != 4 {
			t.Fatalf("expected TotalEntries 4, got %d", stats.TotalEntries)
		}

		if stats.PendingEntries != 1 {
			t.Fatalf("expected PendingEntries 1, got %d", stats.PendingEntries)
		}

		if stats.SettledEntries != 3 {
			t.Fatalf("expected SettledEntries 3, got %d", stats.SettledEntries)
		}

		if stats.Greens != 1 || stats.Reds != 1 || stats.Voids != 1 {
			t.Fatalf("expected greens=1 reds=1 voids=1, got %d %d %d", stats.Greens, stats.Reds, stats.Voids)
		}

		if !almostEqual(stats.TotalProfit, 10) {
			t.Fatalf("expected TotalProfit 10, got %v", stats.TotalProfit)
		}

		if !almostEqual(stats.CurrentBankroll, 110) {
			t.Fatalf("expected CurrentBankroll 110, got %v", stats.CurrentBankroll)
		}

		if !almostEqual(stats.WinRate, 50) {
			t.Fatalf("expected WinRate 50, got %v", stats.WinRate)
		}

		if !almostEqual(stats.ROI, 33.3333333333) {
			t.Fatalf("expected ROI close to 33.33, got %v", stats.ROI)
		}
	})
}
