package database

import (
	"base-project/pkg/env"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func NewMongoDB(env *env.Env) (*mongo.Database, error) {
	uri := env.MongoDB.URI
	databaseName := env.MongoDB.Database

	if uri == "" {
		return nil, fmt.Errorf("missing MongoDB URI environment variable")
	}

	if databaseName == "" {
		databaseName = "ecommerce" // default database name
	}

	// Set client options
	clientOptions := options.Client().ApplyURI(uri)

	// Set connection timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Connect to MongoDB
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Test the connection
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	// Return the database instance
	database := client.Database(databaseName)
	return database, nil
}

// func NewMongoClient(env *env.Env) (*mongo.Client, error) {
// 	uri := env.MongoDB.URI

// 	if uri == "" {
// 		return nil, fmt.Errorf("missing MongoDB URI environment variable")
// 	}

// 	// Set client options
// 	clientOptions := options.Client().ApplyURI(uri)

// 	// Set connection timeout
// 	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
// 	defer cancel()

// 	// Connect to MongoDB
// 	client, err := mongo.Connect(ctx, clientOptions)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
// 	}

// 	// Test the connection
// 	err = client.Ping(ctx, nil)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
// 	}

// 	return client, nil
// }
