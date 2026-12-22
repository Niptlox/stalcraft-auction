package bootstrap

import (
	"github.com/Niptlox/stalcraft-auction/internal/producer"
	"github.com/Niptlox/stalcraft-auction/internal/services/auction"
)

func InitAuctionService(storage auction.Storage, cache auction.CatalogCache, writer producer.MessageWriter) *auction.Service {
	return auction.New(storage, cache, producer.New(writer))
}
