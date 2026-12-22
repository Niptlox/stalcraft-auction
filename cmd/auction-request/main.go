package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/Niptlox/stalcraft-auction/config"
	"github.com/Niptlox/stalcraft-auction/internal/bootstrap"
	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/Niptlox/stalcraft-auction/internal/producer"
	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"log"
	"time"
)

func main() {
	seed := flag.String("seed", "1k4q", "item seed")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cfg, err := config.LoadConfig(config.Path())
	if err != nil {
		log.Fatal(err)
	}
	if err := bootstrap.PrepareTopics(ctx, cfg); err != nil {
		log.Fatal(err)
	}
	k := cfg.Kafka
	reader, err := kafka.DialLeader(ctx, "tcp", k.Brokers[0], k.ResultTopic, 0)
	if err != nil {
		log.Fatal(err)
	}
	defer reader.Close()
	deadline, _ := ctx.Deadline()
	if err = reader.SetDeadline(deadline); err != nil {
		log.Fatal(err)
	}
	if _, err = reader.Seek(0, kafka.SeekEnd); err != nil {
		log.Fatal(err)
	}
	writer := producer.NewWriter(k.Brokers, k.HistoryTopic)
	defer writer.Close()
	id := uuid.NewString()
	err = producer.New(writer).Publish(ctx, id, []models.HistoryRequest{{ID: *seed, Limit: 5}})
	if err != nil {
		log.Fatal(err)
	}
	for {
		msg, err := reader.ReadMessage(16 * 1024 * 1024)
		if err != nil {
			log.Fatal(err)
		}
		if string(msg.Key) != id {
			continue
		}
		var results []models.HistoryResult
		if err = json.Unmarshal(msg.Value, &results); err != nil {
			log.Fatal(err)
		}
		for _, r := range results {
			if r.ID != *seed {
				continue
			}
			if r.History == nil {
				log.Fatal(r.Error)
			}
			fmt.Println(id, r.ID, len(*r.History))
			return
		}
	}
}
