package bet

import domain "betmanagerbot/internal/domain/bet"

type UpdateEntryService struct {
	folderRepo FolderRepository
	entryRepo  EntryRepository
}

type UpdateEntryInput struct {
	UserID      string
	EntryID     string
	Name        *string
	Description *string
	Stake       *float64
	Odd         *float64
}

func NewUpdateEntryService(folderRepo FolderRepository, entryRepo EntryRepository) *UpdateEntryService {
	return &UpdateEntryService{
		folderRepo: folderRepo,
		entryRepo:  entryRepo,
	}
}

func (s *UpdateEntryService) Execute(input UpdateEntryInput) (domain.Entry, error) {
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

	if input.Name != nil {
		entry.Name = *input.Name
	}

	if input.Description != nil {
		entry.Description = *input.Description
	}

	if input.Stake != nil {
		entry.Stake = *input.Stake
	}

	if input.Odd != nil {
		entry.Odd = *input.Odd
	}

	if err := s.entryRepo.Update(entry); err != nil {
		return domain.Entry{}, err
	}

	return entry, nil
}
