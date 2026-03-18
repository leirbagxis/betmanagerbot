package bet

type DeleteFolderService struct {
	folderRepo FolderRepository
}

type DeleteFolderInput struct {
	UserID   string
	FolderID string
}

func NewDeleteFolderService(folderRepo FolderRepository) *DeleteFolderService {
	return &DeleteFolderService{
		folderRepo: folderRepo,
	}
}

func (s *DeleteFolderService) Execute(input DeleteFolderInput) error {
	folder, err := s.folderRepo.GetByID(input.FolderID)
	if err != nil {
		return err
	}

	if folder.UserID != input.UserID {
		return ErrForbiddenAccess
	}

	return s.folderRepo.Delete(folder.ID)
}
