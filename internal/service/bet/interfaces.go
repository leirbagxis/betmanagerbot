package bet

import domain "betmanagerbot/internal/domain/bet"

type FolderRepository interface {
	Save(folder domain.Folder) error
	GetByID(id string) (domain.Folder, error)
	ListByUserID(userID string) ([]domain.Folder, error)
	Delete(id string) error
}

type EntryRepository interface {
	Save(entry domain.Entry) error
	GetByID(id string) (domain.Entry, error)
	ListByFolderID(folderID string) ([]domain.Entry, error)
	Update(entry domain.Entry) error
	Delete(id string) error
}
