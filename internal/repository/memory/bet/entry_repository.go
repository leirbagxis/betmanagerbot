package bet

import (
	"errors"
	"sort"
	"sync"

	domain "betmanagerbot/internal/domain/bet"
)

var ErrEntryNotFound = errors.New("entry not found")

type EntryRepository struct {
	mu      sync.RWMutex
	entries map[string]domain.Entry
}

func NewEntryRepository() *EntryRepository {
	return &EntryRepository{
		entries: make(map[string]domain.Entry),
	}
}

func (r *EntryRepository) Save(entry domain.Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.entries[entry.ID] = entry
	return nil
}

func (r *EntryRepository) GetByID(id string) (domain.Entry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entry, ok := r.entries[id]
	if !ok {
		return domain.Entry{}, ErrEntryNotFound
	}

	return entry, nil
}

func (r *EntryRepository) ListByFolderID(folderID string) ([]domain.Entry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Entry, 0)
	for _, entry := range r.entries {
		if entry.FolderID == folderID {
			result = append(result, entry)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})

	return result, nil
}

func (r *EntryRepository) Update(entry domain.Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.entries[entry.ID]; !ok {
		return ErrEntryNotFound
	}

	r.entries[entry.ID] = entry
	return nil
}

func (r *EntryRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.entries[id]; !ok {
		return ErrEntryNotFound
	}

	delete(r.entries, id)
	return nil
}
