package main

import (
	"context"
	"log"

	"wiki-subscription/internal/bot"
)

func main() {
	ctx := context.Background()

	app, err := bot.NewApp(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if err := app.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
