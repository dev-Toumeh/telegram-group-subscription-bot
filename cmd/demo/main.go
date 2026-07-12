package main

import (
	"context"
	"log"

	"wiki-subscription/internal/demobot"
)

func main() {
	app, err := demobot.NewApp(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
