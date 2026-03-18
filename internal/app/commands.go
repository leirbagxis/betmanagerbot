package app

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	domain "betmanagerbot/internal/domain/bet"
	service "betmanagerbot/internal/service/bet"
)

var (
	ErrInvalidUserID   = errors.New("invalid user id")
	ErrInvalidFolderID = errors.New("invalid folder id")
	ErrInvalidEntryID  = errors.New("invalid entry id")
)

type CreateFolderInput struct {
	ID              string
	UserID          string
	Name            string
	InitialBankroll float64
}

type StartCreateEntryInput struct {
	UserID   string
	FolderID string
	EntryID  string
}

type ContinueCreateEntryInput struct {
	UserID string
	Value  string
}

type SettleEntryInput struct {
	UserID  string
	EntryID string
	Status  domain.Status
}

type DeleteEntryInput struct {
	UserID  string
	EntryID string
}

type ContinueCreateEntryResult struct {
	Done          bool
	CurrentStep   CreateEntryStep
	NextStep      CreateEntryStep
	CreatedEntry  *EntryView
	PromptMessage string
}
type CreateEntryDraftView struct {
	FolderID    string
	EntryID     string
	Step        CreateEntryStep
	Name        string
	Description string
	Stake       float64
}

type EditEntryDraftView struct {
	FolderID string
	EntryID  string
	Field    string
	Buffer   string
}

type ContinueCreateFolderInput struct {
	UserID string
	Value  string
}

type ContinueCreateFolderResult struct {
	Done          bool
	PromptMessage string
	CreatedFolder *FolderView
}

type DeleteFolderInput struct {
	UserID   string
	FolderID string
}

func validateRequired(value string, err error) error {
	if normalizeInput(value) == "" {
		return err
	}
	return nil
}

func parseStake(value string) (float64, error) {
	stake, err := strconv.ParseFloat(normalizeInput(value), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid stake")
	}
	return stake, nil
}

func parseOdd(value string) (float64, error) {
	odd, err := strconv.ParseFloat(normalizeInput(value), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid odd")
	}
	return odd, nil
}

func mapEntryView(entry domain.Entry) EntryView {
	return EntryView{
		ID:          entry.ID,
		Name:        entry.Name,
		Description: entry.Description,
		Stake:       entry.Stake,
		Odd:         entry.Odd,
		Status:      entry.Status,
		Profit:      entry.Profit,
		CreatedAt:   entry.CreatedAt,
	}
}

func mapFolderDetailsView(details service.FolderDetails) FolderDetailsView {
	entries := make([]EntryView, 0, len(details.Entries))
	for _, entry := range details.Entries {
		entries = append(entries, mapEntryView(entry))
	}

	return FolderDetailsView{
		ID:              details.Folder.ID,
		Name:            details.Folder.Name,
		UserID:          details.Folder.UserID,
		InitialBankroll: details.Folder.InitialBankroll,
		Stats:           details.Stats,
		Entries:         entries,
	}
}

func now() time.Time {
	return time.Now()
}
