package render

import (
	"fmt"
	"strings"
	"time"

	"betmanagerbot/internal/app"
)

func FolderDetails(details app.FolderDetailsView) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("📂 %s\n\n", details.Name))

	sb.WriteString("💰 Banca\n")
	sb.WriteString(fmt.Sprintf("%.2f / %.2f\n\n",
		details.Stats.CurrentBankroll,
		details.InitialBankroll,
	))

	sb.WriteString("📈 Lucro\n")
	sb.WriteString(fmt.Sprintf("%s\n\n", formatProfit(details.Stats.TotalProfit)))

	sb.WriteString("🎯 Performance\n")
	sb.WriteString(fmt.Sprintf(
		"ROI: %.2f%% • WinRate: %.2f%%\n\n",
		details.Stats.ROI,
		details.Stats.WinRate,
	))

	sb.WriteString("📊 Entradas\n")
	sb.WriteString(fmt.Sprintf(
		"%d total\n%d green • %d red • %d void\n",
		details.Stats.TotalEntries,
		details.Stats.Greens,
		details.Stats.Reds,
		details.Stats.Voids,
	))

	sb.WriteString("\nHoje\n\n")

	today := time.Now().Format("2006-01-02")

	count := 0
	limit := 5

	found := false

	for _, entry := range details.Entries {

		if entry.CreatedAt.Format("2006-01-02") != today {
			continue
		}

		found = true

		sb.WriteString(fmt.Sprintf(
			"%s %s\n%.2f @ %.2f • %.2f\n\n",
			statusEmoji(string(entry.Status)),
			entry.Name,
			entry.Stake,
			entry.Odd,
			entry.Profit,
		))

		count++
		if count >= limit {
			break
		}
	}

	if !found {
		sb.WriteString("Nenhuma entrada registrada hoje.\n")
	}

	return sb.String()
}

func formatProfit(v float64) string {
	if v > 0 {
		return fmt.Sprintf("🟢 +%.2f", v)
	}
	if v < 0 {
		return fmt.Sprintf("🔴 %.2f", v)
	}
	return fmt.Sprintf("⚪ %.2f", v)
}

func statusEmoji(status string) string {
	switch status {
	case "green":
		return "🟢"
	case "red":
		return "🔴"
	case "void":
		return "⚪"
	case "pending":
		return "🕓"
	default:
		return "•"
	}
}
