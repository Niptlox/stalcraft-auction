package bootstrap

import (
	historyconsumer "github.com/Niptlox/stalcraft-auction/internal/consumer/history_consumer"
	resultconsumer "github.com/Niptlox/stalcraft-auction/internal/consumer/result_consumer"
	"github.com/Niptlox/stalcraft-auction/internal/services/auction"
	historyprocessor "github.com/Niptlox/stalcraft-auction/internal/services/processors/history_processor"
	resultprocessor "github.com/Niptlox/stalcraft-auction/internal/services/processors/result_processor"
)

func InitHistoryConsumer(service historyprocessor.Service) *historyconsumer.Consumer {
	return historyconsumer.New(historyprocessor.New(service))
}

func InitResultConsumer(storage auction.ResultStorage) *resultconsumer.Consumer {
	service := auction.NewResultService(storage)
	return resultconsumer.New(resultprocessor.New(service))
}
