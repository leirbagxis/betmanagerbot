package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"

	"betmanagerbot/internal/app"
	"betmanagerbot/internal/config"
	"betmanagerbot/internal/database"
	"betmanagerbot/internal/id"
	pgrepo "betmanagerbot/internal/repository/postgres/bet"
	tgbot "betmanagerbot/internal/telegram"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	if cfg.BotToken == "" {
		log.Fatal("BOT_TOKEN não definido")
	}

	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL não definida")
	}

	db := database.NewPostgresPool(cfg.DatabaseURL)
	defer db.Close()

	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("erro ao rodar migrations: %v", err)
	}

	folderRepo := pgrepo.NewFolderRepository(db)
	entryRepo := pgrepo.NewEntryRepository(db)

	idGen, err := id.NewSnowflake(1)
	if err != nil {
		log.Fatal(err)
	}

	a := app.NewWithRepositories(folderRepo, entryRepo, idGen)

	b, err := tgbot.New(cfg.BotToken, a)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("bot iniciado com postgres")
	b.Start(context.Background())
}
