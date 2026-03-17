package bet

import "time"

type Folder struct {
	ID              string
	UserID          string
	Name            string
	InitialBankroll float64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func NewFolder(id, userID, name string, initialBankroll float64, now time.Time) (Folder, error) {
	name = normalizeName(name)

	switch {
	case id == "":
		return Folder{}, ErrFolderIDRequired
	case userID == "":
		return Folder{}, ErrUserIDRequired
	case name == "":
		return Folder{}, ErrInvalidFolderName
	case initialBankroll < 0:
		return Folder{}, ErrNegativeBankroll
	}

	return Folder{
		ID:              id,
		UserID:          userID,
		Name:            name,
		InitialBankroll: initialBankroll,
		CreatedAt:       now,
		UpdatedAt:       now,
	}, nil
}
