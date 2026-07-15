package main

import (
	"context"
	"fudr/config"
	"fudr/db"
	"fudr/routes"
	"log/slog"
	"net/http"
)

func main() {
	config.LoadEnv()
	slog.Info("Starting Fengo Application")

	mongoClient := db.ConnectMongo()
	defer mongoClient.Disconnect(context.Background())

	r := routes.SetupRoutes(mongoClient)

	slog.Info("Fengo Application server started successfully")
	http.ListenAndServe(config.GetPort(), r)
}
