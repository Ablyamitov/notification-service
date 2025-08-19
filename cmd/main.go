package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/Ablyamitov/notification-service/config"
	"github.com/Ablyamitov/notification-service/database"
	grpchandler "github.com/Ablyamitov/notification-service/internal/grpc"
	"github.com/Ablyamitov/notification-service/internal/kafka"
	"github.com/Ablyamitov/notification-service/internal/repository"
	"github.com/Ablyamitov/notification-service/internal/service"
	"github.com/jmoiron/sqlx"
	grpcTransport "google.golang.org/grpc"
)

func main() {

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	err = applyMigrations(cfg)
	if err != nil {
		log.Fatal(err)
	}

	notificationDB, err := mustSetupDatabase(cfg.DB.NotificationUrl, cfg.DB.MaxOpenConns, cfg.DB.MaxIdleConns, cfg.DB.ConnMaxLifetime)
	if err != nil {
		log.Fatal(err)
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	upr := repository.NewUserProfileRepository(notificationDB)

	srv := service.NewEmailService(upr, cfg.Notification.From,
		cfg.Notification.Password,
		cfg.Notification.Smtp.Host,
		cfg.Notification.Smtp.Port,
		cfg.Notification.PasswordKey,
		cfg.Jwt.ConfirmEmailLinkKey)

	kafkaConsumer, err := kafka.NewEventNotificationConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.EventNotificationsTopic,
		cfg.Kafka.EventNotificationsGroupID,
		srv, // EmailService реализует интерфейс
	)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	wg := &sync.WaitGroup{}

	// Запускаем Kafka consumer
	wg.Add(1)
	go func() {
		defer wg.Done()
		kafkaConsumer.Consume(ctx)
	}()

	grpcServer := grpcTransport.NewServer()
	grpchandler.RegisterServices(grpcServer, srv)
	go func() {
		lis, err := net.Listen(cfg.GRPCServer.Network, cfg.GRPCServer.Address)
		if err != nil {
			panic(err)
		}
		err = grpcServer.Serve(lis)
		if err != nil {
			return
		}
	}()

	<-signals
	cancel()
	log.Println("Shutdown signal")

}

// mustSetupDatabase — connection to database
func mustSetupDatabase(dsn string, maxOpenConns, maxIdleConns, connMaxLifetime int) (*sqlx.DB, error) {
	db, err := database.SetupConnection(dsn, maxOpenConns, maxIdleConns, connMaxLifetime)
	if err != nil {
		return nil, fmt.Errorf("error to connect db: %v", err)
	}
	return db, nil
}

// applyMigrations — applying migration
func applyMigrations(config *config.Config) error {

	err := database.ApplyMigrations(config.Migration.NotificationPath, config.DB.NotificationUrl)
	if err != nil {
		return err
	}

	return nil
}
