package render

import (
	"fmt"
	"strings"

	"betmanagerbot/internal/app"
)

func EntryDetails(folderName string, entry app.EntryView) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf(
		"%s %s\n\n",
		statusEmoji(string(entry.Status)),
		entry.Name,
	))

	sb.WriteString(fmt.Sprintf("📂 Pasta: %s\n", folderName))
	sb.WriteString(fmt.Sprintf("💸 Stake: %.2f\n", entry.Stake))
	sb.WriteString(fmt.Sprintf("🎯 Odd: %.2f\n", entry.Odd))
	sb.WriteString(fmt.Sprintf("📈 Profit: %.2f\n", entry.Profit))

	if entry.Description != "" {
		sb.WriteString(fmt.Sprintf("\n📝 %s\n", entry.Description))
	}

	return sb.String()
}
