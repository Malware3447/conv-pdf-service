package main

import (
	"context"
	"conv-pdf-service/internal/config"
	"conv-pdf-service/internal/endpoint"
	"os"
	"os/signal"
	"syscall"

	"github.com/Malware3447/configo"
	"github.com/sirupsen/logrus"
)

var TemporaryStorage = "C:/Users/salam/QuattroProject/containers/temporary_storage/"

func main() {
	cfg, _ := configo.MustLoad[config.Config]()

	ctx := context.Background()

	srv := endpoint.NewServer(cfg.Port, cfg, TemporaryStorage)
	go srv.Run()

	logrus.Info("сервис запущен")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-ctx.Done():
	case <-quit:
		logrus.Info("Завершение работы сервиса")
	}

	logrus.Info("Сервис успешно завершил работу")
}
