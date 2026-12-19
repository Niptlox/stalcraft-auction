package main

import (
	"context"
	"fmt"
	"github.com/Niptlox/stalcraft-auction/config"
	"github.com/Niptlox/stalcraft-auction/internal/bootstrap"
	"log"
)

func main() {
	ctx := context.Background()
	cfg, err := config.LoadConfig(config.Path())
	if err != nil {
		log.Fatal(err)
	}
	db, err := bootstrap.InitPGStorage(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	items, err := db.GetItems(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("catalog", len(items))
	for _, item := range items {
		fmt.Println(item.ID, item.Seed, item.Name)
	}
}
