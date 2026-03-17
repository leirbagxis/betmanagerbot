package bet

import "time"

type Entry struct {
	ID          string
	FolderID    string
	Name        string
	Description string
	Stake       float64
	Odd         float64
	Status      Status
	Profit      float64
	CreatedAt   time.Time
	SettledAt   *time.Time
}

func NewEntry(id, folderID, name, description string, stake, odd float64, now time.Time) (Entry, error) {
	name = normalizeName(name)
	description = normalizeName(description)

	switch {
	case id == "":
		return Entry{}, ErrEntryIDRequired
	case folderID == "":
		return Entry{}, ErrFolderIDRequired
	case name == "":
		return Entry{}, ErrInvalidEntryName
	case stake <= 0:
		return Entry{}, ErrInvalidStake
	case odd <= 1.0:
		return Entry{}, ErrInvalidOdd
	}

	return Entry{
		ID:          id,
		FolderID:    folderID,
		Name:        name,
		Description: description,
		Stake:       stake,
		Odd:         odd,
		Status:      StatusPending,
		Profit:      0,
		CreatedAt:   now,
		SettledAt:   nil,
	}, nil
}

func (e *Entry) SettleGreen(now time.Time) error {
	if e.Status != StatusPending {
		return ErrEntryAlreadySettled
	}

	e.Status = StatusGreen
	e.Profit = e.Stake * (e.Odd - 1.0)
	e.SettledAt = &now

	return nil
}

func (e *Entry) SettleRed(now time.Time) error {
	if e.Status != StatusPending {
		return ErrEntryAlreadySettled
	}

	e.Status = StatusRed
	e.Profit = -e.Stake
	e.SettledAt = &now

	return nil
}

func (e *Entry) SettleVoid(now time.Time) error {
	if e.Status != StatusPending {
		return ErrEntryAlreadySettled
	}

	e.Status = StatusVoid
	e.Profit = 0
	e.SettledAt = &now

	return nil
}
