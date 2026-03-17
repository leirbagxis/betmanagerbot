package bet

import (
	"errors"
	"sort"
	"sync"

	domain "betmanagerbot/internal/domain/bet"
)

var ErrFolderNotFound = errors.New("folder not found")

type FolderReposistory struct {
	mu      sync.RWMutex
	folders map[string]domain.Folder
}

func NewFolderRepository() *FolderReposistory {
	return &FolderReposistory{
		folders: make(map[string]domain.Folder),
	}
}

func (r *FolderReposistory) Save(
	folder domain.Folder,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.folders[folder.ID] = folder
	return nil
}

func (r *FolderReposistory) GetByID(
	id string,
) (domain.Folder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	folder, ok := r.folders[id]
	if !ok {
		return domain.Folder{}, ErrFolderNotFound
	}

	return folder, nil
}

func (r *FolderReposistory) ListByUserID(
	userID string,
) ([]domain.Folder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Folder, 0)
	for _, folder := range r.folders {
		if folder.UserID == userID {
			result = append(result, folder)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})

	return result, nil
}
