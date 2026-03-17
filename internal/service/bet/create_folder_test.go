package bet

import (
	"testing"
	"time"

	memory "betmanagerbot/internal/repository/memory/bet"
)

func TestCreateFolderService(t *testing.T) {
	folderRepo := memory.NewFolderRepository()
	service := NewCreateFolderService(folderRepo)

	now := time.Date(2026, 3, 16, 12, 0, 0, 0, time.UTC)

	folder, err := service.Execute(CreateFolderInput{
		ID:              "f1",
		UserID:          "u1",
		Name:            "NBA",
		InitialBankroll: 100,
		Now:             now,
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if folder.ID != "f1" {
		t.Fatalf("expected folder id f1, got %s", folder.ID)
	}

	stored, err := folderRepo.GetByID("f1")
	if err != nil {
		t.Fatalf("expected stored folder, got %v", err)
	}

	if stored.Name != "NBA" {
		t.Fatalf("expected stored name NBA, got %s", stored.Name)
	}
}
