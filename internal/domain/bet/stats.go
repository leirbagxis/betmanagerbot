package bet

type Stats struct {
	TotalEntries    int
	PendingEntries  int
	SettledEntries  int
	Greens          int
	Reds            int
	Voids           int
	TotalStaked     float64
	TotalProfit     float64
	CurrentBankroll float64
	WinRate         float64
	ROI             float64
}

func CalculateStats(folder Folder, entries []Entry) Stats {
	stats := Stats{
		CurrentBankroll: folder.InitialBankroll,
	}

	var settledStakeForROI float64
	var winRateBase int

	for _, entry := range entries {
		stats.TotalEntries++

		switch entry.Status {
		case StatusPending:
			stats.PendingEntries++

		case StatusGreen:
			stats.SettledEntries++
			stats.Greens++
			stats.TotalProfit += entry.Profit
			stats.TotalStaked += entry.Stake
			settledStakeForROI += entry.Stake
			winRateBase++

		case StatusRed:
			stats.SettledEntries++
			stats.Reds++
			stats.TotalProfit += entry.Profit
			stats.TotalStaked += entry.Stake
			settledStakeForROI += entry.Stake
			winRateBase++

		case StatusVoid:
			stats.SettledEntries++
			stats.Voids++
			stats.TotalProfit += entry.Profit
			stats.TotalStaked += entry.Stake
		}
	}

	stats.CurrentBankroll = folder.InitialBankroll + stats.TotalProfit

	if winRateBase > 0 {
		stats.WinRate = (float64(stats.Greens) / float64(winRateBase)) * 100
	}

	if settledStakeForROI > 0 {
		stats.ROI = (stats.TotalProfit / settledStakeForROI) * 100
	}

	return stats
}
