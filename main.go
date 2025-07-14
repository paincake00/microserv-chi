package main

import (
	"context"
	"fmt"

	"github.com/paincake00/microserv-chi/application"
)

func main() {
	app := application.New()

	err := app.Start(context.TODO())
	if err != nil {
		fmt.Println("Error starting application:", err)
	}
}
