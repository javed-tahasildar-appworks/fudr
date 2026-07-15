package db

import (
	"context"
	"fmt"
	"os"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func ConnectMongo() *mongo.Client {
	opts := options.Client().ApplyURI(os.Getenv("MONGO_URI")).SetServerAPIOptions(
		options.ServerAPI(options.ServerAPIVersion1),
	)

	client, err := mongo.Connect(context.TODO(), opts)
	if err != nil {
		panic(err)
	}

	if err := client.Database(os.Getenv("MONGO_DBNAME")).RunCommand(
		context.TODO(), map[string]interface{}{"ping": 1},
	).Err(); err != nil {
		panic(err)
	}

	fmt.Println("Pinged your deployment. Connected to MongoDB!")
	return client
}
