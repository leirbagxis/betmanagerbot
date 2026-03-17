package bet

import (
	"time"

	domain "betmanagerbot/internal/domain/bet"
)

type CreateFolderService struct {
	folderRepo FolderRepository
}

type CreateFolderInput struct {
	ID              string
	UserID          string
	Name            string
	InitialBankroll float64
	Now             time.Time
}

func NewCreateFolderService(folderRepo FolderRepository) *CreateFolderService {
	return &CreateFolderService{
		folderRepo: folderRepo,
	}
}

func (s *CreateFolderService) Execute(input CreateFolderInput) (domain.Folder, error) {
	folder, err := domain.NewFolder(
		input.ID,
		input.UserID,
		input.Name,
		input.InitialBankroll,
		input.Now,
	)
	if err != nil {
		return domain.Folder{}, err
	}

	if err := s.folderRepo.Save(folder); err != nil {
		return domain.Folder{}, err
	}

	return folder, nil
}
