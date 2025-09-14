package main

import (
	"base-project/pkg/logrus"
	"base-project/pkg/wire"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
)

func main() {
	logrus.Log.Info("Starting User service...")

	// Initialize app
	app, err := wire.InitializeApp()
	if err != nil {
		logrus.Log.Fatalf("Failed to initialize app: %v", err)
	}

	// Setup Gin
	app.Router.Use(gin.Recovery())
	app.Router.Use(gin.Logger())

	// Start server in goroutine
	go func() {
		if err := app.Router.Run(":" + app.Env.Server.Port); err != nil {
			logrus.Log.Fatalf("Failed to start server: %v", err)
		}
	}()

	logrus.Log.Infof("API service started on port %s", app.Env.Server.Port)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	logrus.Log.Info("Shutting down server...")

	logrus.Log.Info("Server exited properly")
}
