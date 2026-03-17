package bet

import "errors"

var (
	ErrInvalidFolderName   = errors.New("invalid folder name")
	ErrNegativeBankroll    = errors.New("initial bankroll cannot be negative")
	ErrInvalidEntryName    = errors.New("invalid entry name")
	ErrInvalidStake        = errors.New("stake must be greater than zero")
	ErrInvalidOdd          = errors.New("odd mus be greater than 1.0")
	ErrEntryAlreadySettled = errors.New("entry already settled")
	ErrEntryNotPending     = errors.New("entry is not pending")
	ErrInvalidStatus       = errors.New("invalid status")
	ErrFolderIDRequired    = errors.New("folder id is required")
	ErrUserIDRequired      = errors.New("user id is required")
	ErrEntryIDRequired     = errors.New("entry id is required")
)
