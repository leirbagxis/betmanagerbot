package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	apppkg "betmanagerbot/internal/app"
	domain "betmanagerbot/internal/domain/bet"
)

type cli struct {
	app *apppkg.App
}

func main() {
	c := &cli{
		app: apppkg.New(),
	}

	fmt.Println("Bet Manager Dev CLI")
	fmt.Println("Comandos disponíveis:")
	fmt.Println("  help")
	fmt.Println("  new-folder <folderID> <userID> <name> <initialBankroll>")
	fmt.Println("  list-folders <userID>")
	fmt.Println("  show-folder <userID> <folderID>")
	fmt.Println("  start-entry <userID> <folderID> <entryID>")
	fmt.Println("  continue-entry <userID> <valor>")
	fmt.Println("  draft-entry <userID>")
	fmt.Println("  cancel-entry <userID>")
	fmt.Println("  settle-entry <userID> <entryID> <green|red|void>")
	fmt.Println("  exit")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			fmt.Println()
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if line == "exit" {
			fmt.Println("Saindo...")
			break
		}

		if line == "help" {
			printHelp()
			continue
		}

		if err := c.handle(line); err != nil {
			fmt.Printf("erro: %v\n", err)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("erro de leitura: %v\n", err)
	}
}

func printHelp() {
	fmt.Println("Comandos:")
	fmt.Println("  new-folder <folderID> <userID> <name> <initialBankroll>")
	fmt.Println("  list-folders <userID>")
	fmt.Println("  show-folder <userID> <folderID>")
	fmt.Println("  start-entry <userID> <folderID> <entryID>")
	fmt.Println("  continue-entry <userID> <valor>")
	fmt.Println("  draft-entry <userID>")
	fmt.Println("  cancel-entry <userID>")
	fmt.Println("  settle-entry <userID> <entryID> <green|red|void>")
	fmt.Println("  exit")
}

func (c *cli) handle(line string) error {
	switch {
	case strings.HasPrefix(line, "new-folder "):
		return c.handleNewFolder(line)
	case strings.HasPrefix(line, "list-folders "):
		return c.handleListFolders(line)
	case strings.HasPrefix(line, "show-folder "):
		return c.handleShowFolder(line)
	case strings.HasPrefix(line, "start-entry "):
		return c.handleStartEntry(line)
	case strings.HasPrefix(line, "continue-entry "):
		return c.handleContinueEntry(line)
	case strings.HasPrefix(line, "draft-entry "):
		return c.handleDraftEntry(line)
	case strings.HasPrefix(line, "cancel-entry "):
		return c.handleCancelEntry(line)
	case strings.HasPrefix(line, "settle-entry "):
		return c.handleSettleEntry(line)
	default:
		return fmt.Errorf("comando inválido")
	}
}

func (c *cli) handleNewFolder(line string) error {
	parts := strings.Fields(line)
	if len(parts) < 5 {
		return fmt.Errorf("uso: new-folder <folderID> <userID> <name> <initialBankroll>")
	}

	folderID := parts[1]
	userID := parts[2]
	initialBankrollStr := parts[len(parts)-1]
	name := strings.Join(parts[3:len(parts)-1], " ")

	initialBankroll, err := strconv.ParseFloat(initialBankrollStr, 64)
	if err != nil {
		return fmt.Errorf("initialBankroll inválido")
	}

	folder, err := c.app.CreateFolder(apppkg.CreateFolderInput{
		ID:              folderID,
		UserID:          userID,
		Name:            name,
		InitialBankroll: initialBankroll,
	})
	if err != nil {
		return err
	}

	fmt.Println("pasta criada com sucesso:")
	fmt.Printf("  ID: %s\n", folder.ID)
	fmt.Printf("  Nome: %s\n", folder.Name)
	fmt.Printf("  Banca inicial: %.2f\n", folder.InitialBankroll)
	return nil
}

func (c *cli) handleListFolders(line string) error {
	parts := strings.Fields(line)
	if len(parts) != 2 {
		return fmt.Errorf("uso: list-folders <userID>")
	}

	folders, err := c.app.ListFolders(parts[1])
	if err != nil {
		return err
	}

	if len(folders) == 0 {
		fmt.Println("nenhuma pasta encontrada")
		return nil
	}

	fmt.Println("pastas:")
	for _, folder := range folders {
		fmt.Printf("  - ID: %s | Nome: %s | Banca inicial: %.2f\n",
			folder.ID,
			folder.Name,
			folder.InitialBankroll,
		)
	}

	return nil
}

func (c *cli) handleShowFolder(line string) error {
	parts := strings.Fields(line)
	if len(parts) != 3 {
		return fmt.Errorf("uso: show-folder <userID> <folderID>")
	}

	details, err := c.app.ShowFolder(parts[1], parts[2])
	if err != nil {
		return err
	}

	fmt.Println("detalhes da pasta:")
	fmt.Printf("  ID: %s\n", details.ID)
	fmt.Printf("  Nome: %s\n", details.Name)
	fmt.Printf("  UserID: %s\n", details.UserID)
	fmt.Printf("  Banca inicial: %.2f\n", details.InitialBankroll)
	fmt.Println()

	fmt.Println("estatísticas:")
	fmt.Printf("  Total de entradas: %d\n", details.Stats.TotalEntries)
	fmt.Printf("  Pendentes: %d\n", details.Stats.PendingEntries)
	fmt.Printf("  Resolvidas: %d\n", details.Stats.SettledEntries)
	fmt.Printf("  Greens: %d\n", details.Stats.Greens)
	fmt.Printf("  Reds: %d\n", details.Stats.Reds)
	fmt.Printf("  Voids: %d\n", details.Stats.Voids)
	fmt.Printf("  Total apostado: %.2f\n", details.Stats.TotalStaked)
	fmt.Printf("  Lucro total: %.2f\n", details.Stats.TotalProfit)
	fmt.Printf("  Banca atual: %.2f\n", details.Stats.CurrentBankroll)
	fmt.Printf("  WinRate: %.2f%%\n", details.Stats.WinRate)
	fmt.Printf("  ROI: %.2f%%\n", details.Stats.ROI)
	fmt.Println()

	fmt.Println("entradas:")
	if len(details.Entries) == 0 {
		fmt.Println("  nenhuma entrada cadastrada")
		return nil
	}

	for _, entry := range details.Entries {
		fmt.Printf("  - ID: %s | Nome: %s | Status: %s | Stake: %.2f | Odd: %.2f | Profit: %.2f\n",
			entry.ID,
			entry.Name,
			entry.Status,
			entry.Stake,
			entry.Odd,
			entry.Profit,
		)
		if entry.Description != "" {
			fmt.Printf("    Descrição: %s\n", entry.Description)
		}
	}

	return nil
}

func (c *cli) handleStartEntry(line string) error {
	parts := strings.Fields(line)
	if len(parts) != 4 {
		return fmt.Errorf("uso: start-entry <userID> <folderID> <entryID>")
	}

	message, err := c.app.StartCreateEntry(apppkg.StartCreateEntryInput{
		UserID:   parts[1],
		FolderID: parts[2],
		EntryID:  parts[3],
	})
	if err != nil {
		return err
	}

	fmt.Println(message)
	return nil
}

func (c *cli) handleContinueEntry(line string) error {
	payload := strings.TrimSpace(strings.TrimPrefix(line, "continue-entry "))
	parts := strings.Fields(payload)
	if len(parts) < 2 {
		return fmt.Errorf("uso: continue-entry <userID> <valor>")
	}

	userID := parts[0]
	value := strings.TrimSpace(strings.TrimPrefix(payload, userID))

	result, err := c.app.ContinueCreateEntry(apppkg.ContinueCreateEntryInput{
		UserID: userID,
		Value:  value,
	})
	if err != nil {
		return err
	}

	fmt.Println(result.PromptMessage)
	return nil
}

func (c *cli) handleDraftEntry(line string) error {
	parts := strings.Fields(line)
	if len(parts) != 2 {
		return fmt.Errorf("uso: draft-entry <userID>")
	}

	draft, err := c.app.GetCreateEntryDraft(parts[1])
	if err != nil {
		return err
	}

	fmt.Println("rascunho da entrada:")
	fmt.Printf("  FolderID: %s\n", draft.FolderID)
	fmt.Printf("  EntryID: %s\n", draft.EntryID)
	fmt.Printf("  Step: %s\n", draft.Step)
	fmt.Printf("  Name: %s\n", draft.Name)
	fmt.Printf("  Description: %s\n", draft.Description)
	fmt.Printf("  Stake: %.2f\n", draft.Stake)

	return nil
}

func (c *cli) handleCancelEntry(line string) error {
	parts := strings.Fields(line)
	if len(parts) != 2 {
		return fmt.Errorf("uso: cancel-entry <userID>")
	}

	if err := c.app.CancelCreateEntry(parts[1]); err != nil {
		return err
	}

	fmt.Println("fluxo de criação de entrada cancelado")
	return nil
}

func (c *cli) handleSettleEntry(line string) error {
	parts := strings.Fields(line)
	if len(parts) != 4 {
		return fmt.Errorf("uso: settle-entry <userID> <entryID> <green|red|void>")
	}

	var status domain.Status
	switch parts[3] {
	case "green":
		status = domain.StatusGreen
	case "red":
		status = domain.StatusRed
	case "void":
		status = domain.StatusVoid
	default:
		return fmt.Errorf("status inválido: use green, red ou void")
	}

	entry, err := c.app.SettleEntry(apppkg.SettleEntryInput{
		UserID:  parts[1],
		EntryID: parts[2],
		Status:  status,
	})
	if err != nil {
		return err
	}

	fmt.Println("entrada finalizada com sucesso:")
	fmt.Printf("  ID: %s\n", entry.ID)
	fmt.Printf("  Status: %s\n", entry.Status)
	fmt.Printf("  Profit: %.2f\n", entry.Profit)

	return nil
}
