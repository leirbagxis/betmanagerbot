package bet

import (
	"time"

	domain "betmanagerbot/internal/domain/bet"
)

type SettleEntryService struct {
	folderRepo FolderRepository
	entryRepo  EntryRepository
}

type SettleEntryInput struct {
	UserID  string
	EntryID string
	Status  domain.Status
	Now     time.Time
}

func NewSettleEntryService(folderRepo FolderRepository, entryRepo EntryRepository) *SettleEntryService {
	return &SettleEntryService{
		folderRepo: folderRepo,
		entryRepo:  entryRepo,
	}
}

func (s *SettleEntryService) Execute(input SettleEntryInput) (domain.Entry, error) {
	entry, err := s.entryRepo.GetByID(input.EntryID)
	if err != nil {
		return domain.Entry{}, err
	}

	folder, err := s.folderRepo.GetByID(entry.FolderID)
	if err != nil {
		return domain.Entry{}, err
	}

	if folder.UserID != input.UserID {
		return domain.Entry{}, ErrForbiddenAccess
	}

	switch input.Status {
	case domain.StatusGreen:
		err = entry.SettleGreen(input.Now)
	case domain.StatusRed:
		err = entry.SettleRed(input.Now)
	case domain.StatusVoid:
		err = entry.SettleVoid(input.Now)
	default:
		return domain.Entry{}, domain.ErrInvalidStatus
	}

	if err != nil {
		return domain.Entry{}, err
	}

	if err := s.entryRepo.Update(entry); err != nil {
		return domain.Entry{}, err
	}

	return entry, nil
}
