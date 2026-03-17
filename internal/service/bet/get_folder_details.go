package bet

import domain "betmanagerbot/internal/domain/bet"

type FolderDetails struct {
	Folder  domain.Folder
	Entries []domain.Entry
	Stats   domain.Stats
}

type GetFolderDetailsService struct {
	folderRepo FolderRepository
	entryRepo  EntryRepository
}

func NewGetFolderDetailsService(folderRepo FolderRepository, entryRepo EntryRepository) *GetFolderDetailsService {
	return &GetFolderDetailsService{
		folderRepo: folderRepo,
		entryRepo:  entryRepo,
	}
}

func (s *GetFolderDetailsService) Execute(userID, folderID string) (FolderDetails, error) {
	folder, err := s.folderRepo.GetByID(folderID)
	if err != nil {
		return FolderDetails{}, err
	}

	if folder.UserID != userID {
		return FolderDetails{}, ErrForbiddenAccess
	}

	entries, err := s.entryRepo.ListByFolderID(folderID)
	if err != nil {
		return FolderDetails{}, err
	}

	stats := domain.CalculateStats(folder, entries)

	return FolderDetails{
		Folder:  folder,
		Entries: entries,
		Stats:   stats,
	}, nil
}
