package main

import (
	"log"

	"github.com/LuccChagas/clean-scaffold/config"
	"go.uber.org/zap"
)

func main() {

	var err error
	environment, err := config.SetupEnv()
	if err != nil {
		panic(err)
	}

	// Initialize zap logger
	logger, err := config.InitLogger(environment)
	if err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}
	defer logger.Sync() // Flush buffered logs before exit

	logger.Info("application starting",
		zap.String("environment", environment),
	)

	// Connect to database
	sqlDB, err := config.ConnDB()
	if err != nil {
		logger.Fatal("cannot connect to database", zap.Error(err))
	}
	logger.Info("database connection established")

	// Initialize application
	app := config.NewApp(sqlDB, logger)
	logger.Info("application initialized successfully")

	// Start server
	app.Server.Serve()

}
