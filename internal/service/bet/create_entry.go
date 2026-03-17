package bet

import (
	"time"

	domain "betmanagerbot/internal/domain/bet"
)

type CreateEntryService struct {
	folderRepo FolderRepository
	entryRepo  EntryRepository
}

type CreateEntryInput struct {
	ID          string
	UserID      string
	FolderID    string
	Name        string
	Description string
	Stake       float64
	Odd         float64
	Now         time.Time
}

func NewCreateEntryService(folderRepo FolderRepository, entryRepo EntryRepository) *CreateEntryService {
	return &CreateEntryService{
		folderRepo: folderRepo,
		entryRepo:  entryRepo,
	}
}

func (s *CreateEntryService) Execute(input CreateEntryInput) (domain.Entry, error) {
	folder, err := s.folderRepo.GetByID(input.FolderID)
	if err != nil {
		return domain.Entry{}, err
	}

	if folder.UserID != input.UserID {
		return domain.Entry{}, ErrForbiddenAccess
	}

	entry, err := domain.NewEntry(
		input.ID,
		input.FolderID,
		input.Name,
		input.Description,
		input.Stake,
		input.Odd,
		input.Now,
	)
	if err != nil {
		return domain.Entry{}, err
	}

	if err := s.entryRepo.Save(entry); err != nil {
		return domain.Entry{}, err
	}

	return entry, nil
}
