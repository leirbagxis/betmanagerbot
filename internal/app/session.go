package app

import (
	"errors"
	"strings"
	"sync"
)

var (
	ErrSessionNotFound    = errors.New("session not found")
	ErrSessionAlreadyOpen = errors.New("session already open")
	ErrInvalidSessionStep = errors.New("invalid session step")
)

type SessionManager struct {
	mu sync.RWMutex

	entrySessions  map[string]CreateEntrySession
	folderSessions map[string]CreateFolderSession
	editEntry      map[string]EditEntrySession
}

func NewSessionManager() *SessionManager {
	return &SessionManager{
		entrySessions:  make(map[string]CreateEntrySession),
		folderSessions: make(map[string]CreateFolderSession),
		editEntry:      make(map[string]EditEntrySession),
	}
}

type CreateEntryStep string

const (
	CreateEntryStepName        CreateEntryStep = "name"
	CreateEntryStepDescription CreateEntryStep = "description"
	CreateEntryStepStake       CreateEntryStep = "stake"
	CreateEntryStepOdd         CreateEntryStep = "odd"
)

type CreateEntrySession struct {
	UserID      string
	FolderID    string
	EntryID     string
	Step        CreateEntryStep
	Name        string
	Description string
	Stake       float64
}

func (m *SessionManager) StartCreateEntry(userID, folderID, entryID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.entrySessions[userID]; exists {
		return ErrSessionAlreadyOpen
	}

	m.entrySessions[userID] = CreateEntrySession{
		UserID:   userID,
		FolderID: folderID,
		EntryID:  entryID,
		Step:     CreateEntryStepName,
	}

	return nil
}

func (m *SessionManager) GetCreateEntry(userID string) (CreateEntrySession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	session, ok := m.entrySessions[userID]
	if !ok {
		return CreateEntrySession{}, ErrSessionNotFound
	}

	return session, nil
}

func (m *SessionManager) SaveCreateEntry(session CreateEntrySession) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.entrySessions[session.UserID]; !ok {
		return ErrSessionNotFound
	}

	m.entrySessions[session.UserID] = session
	return nil
}

func (m *SessionManager) DeleteCreateEntry(userID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.entrySessions, userID)
}

func (s CreateEntrySession) NextStep() (CreateEntryStep, error) {
	switch s.Step {
	case CreateEntryStepName:
		return CreateEntryStepDescription, nil
	case CreateEntryStepDescription:
		return CreateEntryStepStake, nil
	case CreateEntryStepStake:
		return CreateEntryStepOdd, nil
	case CreateEntryStepOdd:
		return "", ErrInvalidSessionStep
	default:
		return "", ErrInvalidSessionStep
	}
}

type CreateFolderStep string

const (
	CreateFolderStepName     CreateFolderStep = "name"
	CreateFolderStepBankroll CreateFolderStep = "bankroll"
)

type CreateFolderSession struct {
	UserID string
	Step   CreateFolderStep
	Name   string
}

func (m *SessionManager) StartCreateFolder(userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.folderSessions[userID]; exists {
		return ErrSessionAlreadyOpen
	}

	m.folderSessions[userID] = CreateFolderSession{
		UserID: userID,
		Step:   CreateFolderStepName,
	}

	return nil
}

func (m *SessionManager) GetCreateFolder(userID string) (CreateFolderSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	session, ok := m.folderSessions[userID]
	if !ok {
		return CreateFolderSession{}, ErrSessionNotFound
	}

	return session, nil
}

func (m *SessionManager) SaveCreateFolder(session CreateFolderSession) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.folderSessions[session.UserID]; !ok {
		return ErrSessionNotFound
	}

	m.folderSessions[session.UserID] = session
	return nil
}

func (m *SessionManager) DeleteCreateFolder(userID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.folderSessions, userID)
}

type EditEntrySession struct {
	UserID   string
	EntryID  string
	FolderID string
	Field    string
	Buffer   string
}

func (m *SessionManager) StartEditEntry(userID, folderID, entryID, field string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.editEntry[userID] = EditEntrySession{
		UserID:   userID,
		EntryID:  entryID,
		FolderID: folderID,
		Field:    field,
		Buffer:   "",
	}

	return nil
}

func (m *SessionManager) GetEditEntry(userID string) (EditEntrySession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	session, ok := m.editEntry[userID]
	if !ok {
		return EditEntrySession{}, ErrSessionNotFound
	}

	return session, nil
}

func (m *SessionManager) SaveEditEntry(session EditEntrySession) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.editEntry[session.UserID]; !ok {
		return ErrSessionNotFound
	}

	m.editEntry[session.UserID] = session
	return nil
}

func (m *SessionManager) DeleteEditEntry(userID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.editEntry, userID)
}

func normalizeInput(v string) string {
	return strings.TrimSpace(v)
}
