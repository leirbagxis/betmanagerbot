package render

import (
	"fmt"
	"strings"

	"betmanagerbot/internal/app"
)

func EntryDetails(folderName string, entry app.EntryView) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("%s %s\n\n", entryStatusEmoji(string(entry.Status)), entry.Name))
	sb.WriteString(fmt.Sprintf("📂 %s\n", folderName))
	sb.WriteString(fmt.Sprintf("💸 Stake: %.2f\n", entry.Stake))
	sb.WriteString(fmt.Sprintf("🎯 Odd: %.2f\n", entry.Odd))
	sb.WriteString(fmt.Sprintf("📈 Profit: %.2f\n", entry.Profit))

	if entry.Description != "" {
		sb.WriteString(fmt.Sprintf("\n<blockquote>%s</blockquote>", entry.Description))
	}

	return sb.String()
}

func entryStatusEmoji(status string) string {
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
