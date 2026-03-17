package bet

type DeleteEntryService struct {
	folderRepo FolderRepository
	entryRepo  EntryRepository
}

type DeleteEntryInput struct {
	UserID  string
	EntryID string
}

func NewDeleteEntryService(folderRepo FolderRepository, entryRepo EntryRepository) *DeleteEntryService {
	return &DeleteEntryService{
		folderRepo: folderRepo,
		entryRepo:  entryRepo,
	}
}

func (s *DeleteEntryService) Execute(input DeleteEntryInput) error {
	entry, err := s.entryRepo.GetByID(input.EntryID)
	if err != nil {
		return err
	}

	folder, err := s.folderRepo.GetByID(entry.FolderID)
	if err != nil {
		return err
	}

	if folder.UserID != input.UserID {
		return ErrForbiddenAccess
	}

	return s.entryRepo.Delete(entry.ID)
}
