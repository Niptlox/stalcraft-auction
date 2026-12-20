package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/Niptlox/stalcraft-auction/config"
	"github.com/Niptlox/stalcraft-auction/internal/bootstrap"
	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/Niptlox/stalcraft-auction/internal/services/collector"
	"github.com/Niptlox/stalcraft-auction/internal/stalcraft"
	"github.com/Niptlox/stalcraft-auction/internal/storage/redisstorage"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	_ = godotenv.Load()
	seed := flag.String("seed", "1k4q", "item seed")
	limit := flag.Int("limit", 5, "sales to collect")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	client := &http.Client{Timeout: 30 * time.Second}
	id, secret := os.Getenv("CLIENT_ID"), os.Getenv("CLIENT_SECRET")
	if id == "" || secret == "" {
		log.Fatal("CLIENT_ID and CLIENT_SECRET are required")
	}
	tokens := stalcraft.NewTokenManager(id, secret, "https://exbo.net/oauth/token", client)
	cfg, err := config.LoadConfig(config.Path())
	if err != nil {
		log.Fatal(err)
	}
	cache := redis.NewClient(&redis.Options{Addr: cfg.Redis.Addr})
	defer cache.Close()
	limiter, err := redisstorage.New(cache, cfg.Redis.RateKey, cfg.Stalcraft.RequestsPerMinute)
	if err != nil {
		log.Fatal(err)
	}
	source := stalcraft.NewClient("https://eapi.stalcraft.net", cfg.Stalcraft.Region, client, tokens, limiter)
	if *limit < 1 || *limit > models.MaxRows {
		log.Fatal("invalid limit")
	}
	sales, err := collector.New(source).Download(ctx, models.HistoryRequest{ID: *seed, Limit: int32(*limit)})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("downloaded", *seed, len(sales))
	db, err := bootstrap.InitPGStorage(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.SaveHistory(ctx, *seed, sales); err != nil {
		log.Fatal(err)
	}
	item, err := db.GetItemBySeed(ctx, *seed)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := db.GetHistory(ctx, models.HistoryFilter{ItemID: item.ID, Limit: int32(*limit)})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("stored", item.ID, len(rows))
}
