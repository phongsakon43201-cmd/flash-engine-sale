package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	productID    = "6b0eb3ffc058d6f5e4452156"
	productTitle = "iPhone 18 Pro Max 1TB"
	imageURL     = "/iphone-18-pro-max.jpg"
)

func main() {
	if envFile := os.Getenv("FLASHSALE_ENV_FILE"); envFile != "" {
		if err := godotenv.Load(envFile); err != nil {
			log.Fatalf("load environment file: %v", err)
		}
	}
	uri := os.Getenv("MONGO_URI")
	databaseName := os.Getenv("MONGO_DB_NAME")
	if uri == "" || databaseName != "flashsale_demo" {
		log.Fatal("MONGO_URI and MONGO_DB_NAME=flashsale_demo are required; no database was changed")
	}
	if os.Getenv("CONFIRM_DEMO_DB_UPDATE") != "1" {
		log.Fatal("set CONFIRM_DEMO_DB_UPDATE=1 after verifying this is the isolated demo database; no database was changed")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatalf("connect to MongoDB: %v", err)
	}
	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Printf("disconnect MongoDB: %v", err)
		}
	}()
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("ping MongoDB: %v", err)
	}

	collection := client.Database(databaseName).Collection("products")
	objectID, err := primitive.ObjectIDFromHex(productID)
	if err != nil {
		log.Fatalf("invalid configured product ID: %v", err)
	}
	filter := bson.M{"_id": objectID, "title": productTitle, "is_flash_sale": true}
	count, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		log.Fatalf("find demo product: %v", err)
	}
	if count != 1 {
		log.Fatal(errors.New("expected exactly one matching flash-sale product; no database changes were made"))
	}
	if os.Getenv("PREVIEW_ONLY") == "1" {
		log.Printf("Verified one matching product %s in database %s; no database changes were made", productID, databaseName)
		return
	}
	result, err := collection.UpdateOne(ctx, filter, bson.M{"$set": bson.M{
		"image_url":  imageURL,
		"updated_at": time.Now().UTC(),
	}})
	if err != nil {
		log.Fatalf("update demo product: %v", err)
	}
	if result.MatchedCount != 1 || result.ModifiedCount != 1 {
		log.Fatal(fmt.Errorf("expected to update one product; matched=%d modified=%d", result.MatchedCount, result.ModifiedCount))
	}
	log.Printf("Updated the image URL for demo product %s; title, price, and stock were left unchanged", productID)
}
