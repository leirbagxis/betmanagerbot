package bet

import (
	"errors"
	"sort"
	"sync"

	domain "betmanagerbot/internal/domain/bet"
)

var ErrFolderNotFound = errors.New("folder not found")

type FolderRepository struct {
	mu      sync.RWMutex
	folders map[string]domain.Folder
}

func NewFolderRepository() *FolderRepository {
	return &FolderRepository{
		folders: make(map[string]domain.Folder),
	}
}

func (r *FolderRepository) Save(folder domain.Folder) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.folders[folder.ID] = folder
	return nil
}

func (r *FolderRepository) GetByID(id string) (domain.Folder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	folder, ok := r.folders[id]
	if !ok {
		return domain.Folder{}, ErrFolderNotFound
	}

	return folder, nil
}

func (r *FolderRepository) ListByUserID(userID string) ([]domain.Folder, error) {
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

func (r *FolderRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.folders[id]; !ok {
		return ErrFolderNotFound
	}

	delete(r.folders, id)
	return nil
}
