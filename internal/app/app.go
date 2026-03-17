package app

import (
	"fmt"

	"betmanagerbot/internal/id"
	memory "betmanagerbot/internal/repository/memory/bet"
	service "betmanagerbot/internal/service/bet"
)

type IDGenerator interface {
	NextID() (int64, error)
}

type App struct {
	createFolder *service.CreateFolderService
	listFolders  *service.ListFoldersService
	createEntry  *service.CreateEntryService
	settleEntry  *service.SettleEntryService
	deleteEntry  *service.DeleteEntryService
	getDetails   *service.GetFolderDetailsService
	sessions     *SessionManager
	ids          IDGenerator
}

func New() *App {
	folderRepo := memory.NewFolderRepository()
	entryRepo := memory.NewEntryRepository()

	idGen, _ := id.NewSnowflake(1)

	return NewWithRepositories(folderRepo, entryRepo, idGen)
}

func NewWithRepositories(
	folderRepo service.FolderRepository,
	entryRepo service.EntryRepository,
	idGen IDGenerator,
) *App {
	return &App{
		createFolder: service.NewCreateFolderService(folderRepo),
		listFolders:  service.NewListFoldersService(folderRepo),
		createEntry:  service.NewCreateEntryService(folderRepo, entryRepo),
		settleEntry:  service.NewSettleEntryService(folderRepo, entryRepo),
		deleteEntry:  service.NewDeleteEntryService(folderRepo, entryRepo),
		getDetails:   service.NewGetFolderDetailsService(folderRepo, entryRepo),
		sessions:     NewSessionManager(),
		ids:          idGen,
	}
}

func (a *App) CreateFolder(input CreateFolderInput) (FolderView, error) {
	if err := validateRequired(input.ID, ErrInvalidFolderID); err != nil {
		return FolderView{}, err
	}
	if err := validateRequired(input.UserID, ErrInvalidUserID); err != nil {
		return FolderView{}, err
	}

	folder, err := a.createFolder.Execute(service.CreateFolderInput{
		ID:              input.ID,
		UserID:          input.UserID,
		Name:            input.Name,
		InitialBankroll: input.InitialBankroll,
		Now:             now(),
	})
	if err != nil {
		return FolderView{}, err
	}

	return FolderView{
		ID:              folder.ID,
		Name:            folder.Name,
		InitialBankroll: folder.InitialBankroll,
	}, nil
}

func (a *App) CreateFolderAutoID(userID, name string, bankroll float64) (FolderView, error) {
	if err := validateRequired(userID, ErrInvalidUserID); err != nil {
		return FolderView{}, err
	}

	nextID, err := a.ids.NextID()
	if err != nil {
		return FolderView{}, err
	}

	return a.CreateFolder(CreateFolderInput{
		ID:              fmt.Sprintf("%d", nextID),
		UserID:          userID,
		Name:            name,
		InitialBankroll: bankroll,
	})
}

func (a *App) ListFolders(userID string) ([]FolderView, error) {
	if err := validateRequired(userID, ErrInvalidUserID); err != nil {
		return nil, err
	}

	folders, err := a.listFolders.Execute(userID)
	if err != nil {
		return nil, err
	}

	result := make([]FolderView, 0, len(folders))
	for _, folder := range folders {
		result = append(result, FolderView{
			ID:              folder.ID,
			Name:            folder.Name,
			InitialBankroll: folder.InitialBankroll,
		})
	}

	return result, nil
}

func (a *App) ShowFolder(userID, folderID string) (FolderDetailsView, error) {
	if err := validateRequired(userID, ErrInvalidUserID); err != nil {
		return FolderDetailsView{}, err
	}
	if err := validateRequired(folderID, ErrInvalidFolderID); err != nil {
		return FolderDetailsView{}, err
	}

	details, err := a.getDetails.Execute(userID, folderID)
	if err != nil {
		return FolderDetailsView{}, err
	}

	return mapFolderDetailsView(details), nil
}

func (a *App) SettleEntry(input SettleEntryInput) (EntryView, error) {
	if err := validateRequired(input.UserID, ErrInvalidUserID); err != nil {
		return EntryView{}, err
	}
	if err := validateRequired(input.EntryID, ErrInvalidEntryID); err != nil {
		return EntryView{}, err
	}

	entry, err := a.settleEntry.Execute(service.SettleEntryInput{
		UserID:  input.UserID,
		EntryID: input.EntryID,
		Status:  input.Status,
		Now:     now(),
	})
	if err != nil {
		return EntryView{}, err
	}

	return mapEntryView(entry), nil
}

func (a *App) DeleteEntry(input DeleteEntryInput) error {
	if err := validateRequired(input.UserID, ErrInvalidUserID); err != nil {
		return err
	}
	if err := validateRequired(input.EntryID, ErrInvalidEntryID); err != nil {
		return err
	}

	return a.deleteEntry.Execute(service.DeleteEntryInput{
		UserID:  input.UserID,
		EntryID: input.EntryID,
	})
}

func (a *App) StartCreateEntry(input StartCreateEntryInput) (string, error) {
	if err := validateRequired(input.UserID, ErrInvalidUserID); err != nil {
		return "", err
	}
	if err := validateRequired(input.FolderID, ErrInvalidFolderID); err != nil {
		return "", err
	}

	_, err := a.getDetails.Execute(input.UserID, input.FolderID)
	if err != nil {
		return "", err
	}

	nextID, err := a.ids.NextID()
	if err != nil {
		return "", err
	}

	if err := a.sessions.StartCreateEntry(
		input.UserID,
		input.FolderID,
		fmt.Sprintf("%d", nextID),
	); err != nil {
		return "", err
	}

	return "Digite o nome da entrada.", nil
}

func (a *App) GetCreateEntryDraft(userID string) (CreateEntryDraftView, error) {
	if err := validateRequired(userID, ErrInvalidUserID); err != nil {
		return CreateEntryDraftView{}, err
	}

	session, err := a.sessions.GetCreateEntry(userID)
	if err != nil {
		return CreateEntryDraftView{}, err
	}

	return CreateEntryDraftView{
		FolderID:    session.FolderID,
		EntryID:     session.EntryID,
		Step:        session.Step,
		Name:        session.Name,
		Description: session.Description,
		Stake:       session.Stake,
	}, nil
}

func (a *App) CancelCreateEntry(userID string) error {
	if err := validateRequired(userID, ErrInvalidUserID); err != nil {
		return err
	}

	a.sessions.DeleteCreateEntry(userID)
	return nil
}

func (a *App) ContinueCreateEntry(input ContinueCreateEntryInput) (ContinueCreateEntryResult, error) {
	if err := validateRequired(input.UserID, ErrInvalidUserID); err != nil {
		return ContinueCreateEntryResult{}, err
	}

	session, err := a.sessions.GetCreateEntry(input.UserID)
	if err != nil {
		return ContinueCreateEntryResult{}, err
	}

	value := normalizeInput(input.Value)

	switch session.Step {
	case CreateEntryStepName:
		if value == "" {
			return ContinueCreateEntryResult{}, ErrInvalidEntryID
		}

		session.Name = value
		nextStep, _ := session.NextStep()
		session.Step = nextStep

		if err := a.sessions.SaveCreateEntry(session); err != nil {
			return ContinueCreateEntryResult{}, err
		}

		return ContinueCreateEntryResult{
			Done:          false,
			CurrentStep:   CreateEntryStepName,
			NextStep:      nextStep,
			PromptMessage: "Digite a descrição da entrada.",
		}, nil

	case CreateEntryStepDescription:
		session.Description = value
		nextStep, _ := session.NextStep()
		session.Step = nextStep

		if err := a.sessions.SaveCreateEntry(session); err != nil {
			return ContinueCreateEntryResult{}, err
		}

		return ContinueCreateEntryResult{
			Done:          false,
			CurrentStep:   CreateEntryStepDescription,
			NextStep:      nextStep,
			PromptMessage: "Digite a stake da entrada.",
		}, nil

	case CreateEntryStepStake:
		stake, err := parseStake(value)
		if err != nil {
			return ContinueCreateEntryResult{}, err
		}

		session.Stake = stake
		nextStep, _ := session.NextStep()
		session.Step = nextStep

		if err := a.sessions.SaveCreateEntry(session); err != nil {
			return ContinueCreateEntryResult{}, err
		}

		return ContinueCreateEntryResult{
			Done:          false,
			CurrentStep:   CreateEntryStepStake,
			NextStep:      nextStep,
			PromptMessage: "Digite a odd da entrada.",
		}, nil

	case CreateEntryStepOdd:
		odd, err := parseOdd(value)
		if err != nil {
			return ContinueCreateEntryResult{}, err
		}

		entry, err := a.createEntry.Execute(service.CreateEntryInput{
			ID:          session.EntryID,
			UserID:      session.UserID,
			FolderID:    session.FolderID,
			Name:        session.Name,
			Description: session.Description,
			Stake:       session.Stake,
			Odd:         odd,
			Now:         now(),
		})
		if err != nil {
			return ContinueCreateEntryResult{}, err
		}

		a.sessions.DeleteCreateEntry(session.UserID)

		view := mapEntryView(entry)

		return ContinueCreateEntryResult{
			Done:         true,
			CurrentStep:  CreateEntryStepOdd,
			CreatedEntry: &view,
			PromptMessage: fmt.Sprintf(
				"Entrada criada com sucesso: %s (stake %.2f, odd %.2f).",
				view.Name,
				view.Stake,
				view.Odd,
			),
		}, nil

	default:
		return ContinueCreateEntryResult{}, ErrInvalidSessionStep
	}
}

func (a *App) StartCreateFolderFlow(userID string) error {
	if err := validateRequired(userID, ErrInvalidUserID); err != nil {
		return err
	}

	return a.sessions.StartCreateFolder(userID)
}

func (a *App) ContinueCreateFolderFlow(input ContinueCreateFolderInput) (ContinueCreateFolderResult, error) {
	if err := validateRequired(input.UserID, ErrInvalidUserID); err != nil {
		return ContinueCreateFolderResult{}, err
	}

	session, err := a.sessions.GetCreateFolder(input.UserID)
	if err != nil {
		return ContinueCreateFolderResult{}, err
	}

	value := normalizeInput(input.Value)

	switch session.Step {
	case CreateFolderStepName:
		if value == "" {
			return ContinueCreateFolderResult{}, ErrInvalidFolderID
		}

		session.Name = value
		session.Step = CreateFolderStepBankroll

		if err := a.sessions.SaveCreateFolder(session); err != nil {
			return ContinueCreateFolderResult{}, err
		}

		return ContinueCreateFolderResult{
			Done:          false,
			PromptMessage: "Agora digite a banca inicial.",
		}, nil

	case CreateFolderStepBankroll:
		bankroll, err := parseStake(value)
		if err != nil {
			return ContinueCreateFolderResult{}, err
		}

		folder, err := a.CreateFolderAutoID(
			input.UserID,
			session.Name,
			bankroll,
		)
		if err != nil {
			return ContinueCreateFolderResult{}, err
		}

		a.sessions.DeleteCreateFolder(input.UserID)

		return ContinueCreateFolderResult{
			Done:          true,
			PromptMessage: fmt.Sprintf("📂 Pasta criada\n\n%s\nBanca inicial: %.2f", folder.Name, folder.InitialBankroll),
			CreatedFolder: &folder,
		}, nil

	default:
		return ContinueCreateFolderResult{}, ErrInvalidSessionStep
	}
}
