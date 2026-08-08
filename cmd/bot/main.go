package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"

	"wiki-subscription/internal/bot"
)

func main() {
	_ = godotenv.Load(".env")

	ctx := context.Background()

	app, err := bot.NewApp(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if err := app.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
