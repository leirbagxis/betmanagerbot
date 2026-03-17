package bet

import domain "betmanagerbot/internal/domain/bet"

type ListFoldersService struct {
	folderRepo FolderRepository
}

func NewListFoldersService(folderRepo FolderRepository) *ListFoldersService {
	return &ListFoldersService{
		folderRepo: folderRepo,
	}
}

func (s *ListFoldersService) Execute(userID string) ([]domain.Folder, error) {
	return s.folderRepo.ListByUserID(userID)
}
