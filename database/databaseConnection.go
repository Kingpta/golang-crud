package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var TodoCollection *mongo.Collection
// var Client *mongo.Client

var Client *mongo.Client

func ConnectDB() *mongo.Client {
	MongoURI := "mongodb+srv://kingpeteradeniji1:08184594823kpa@firstcluster.zgmfp.mongodb.net/?appName=firstCluster"

	client, err := mongo.NewClient(options.Client().ApplyURI(MongoURI))
	if err != nil {
		log.Fatal("error creating mongo client:", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = client.Connect(ctx)
	if err != nil {
		log.Fatal("error connecting to mongo:", err)
	}

	fmt.Println("Connected to MongoDB!")

	Client = client
	return client
}

// Open any collection easily
func OpenCollection(client *mongo.Client, collectionName string) *mongo.Collection {
	return client.Database("todo_db").Collection(collectionName)
}
