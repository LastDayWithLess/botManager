package main

import (
	"server/configs"
	"server/internal/logger"
	"server/internal/repository"
	"server/internal/service"
	"server/internal/transport"
)

func main() {
	configs.Init()

	logger, err := logger.NewLogger()

	dbConfig, err := configs.LoadConfigDB()
	if err != nil {
		logger.Error(err.Error())
		return
	}
	poolConfig := configs.NewConfigPool()

	pool, err := repository.NewPoolConection(dbConfig, poolConfig)
	if err != nil {
		logger.Error(err.Error())
		return
	}

	repo := repository.NewRepository(pool)

	service := service.NewService(repo, logger)

	hand := transport.NewHandler(service)

	server := transport.NewServer(hand)

	err = server.StartServer()
	if err != nil {
		logger.Error(err.Error())
		return
	}
}
