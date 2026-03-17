package app

import (
	"time"

	domain "betmanagerbot/internal/domain/bet"
)

type FolderView struct {
	ID              string
	Name            string
	InitialBankroll float64
}

type EntryView struct {
	ID          string
	Name        string
	Description string
	Stake       float64
	Odd         float64
	Status      domain.Status
	Profit      float64
	CreatedAt   time.Time
}

type FolderDetailsView struct {
	ID              string
	Name            string
	UserID          string
	InitialBankroll float64
	Stats           domain.Stats
	Entries         []EntryView
}
