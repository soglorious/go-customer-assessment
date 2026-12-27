package main

import (
	"context"
	"log"

	sdk "github.com/soglorious/go-sdk"
)

func main() {
	if err := sdk.RunAgent(context.Background()); err != nil {
		log.Fatal(err)
	}
}
