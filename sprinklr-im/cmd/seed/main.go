package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/sprinklr/sprinklr-im/db"
	"github.com/sprinklr/sprinklr-im/internal/customer"
)

func main() {
	file := flag.String("file", "", "path to customers JSON file")
	flag.Parse()

	if *file == "" {
		log.Fatal("usage: seed --file <path/to/customers.json>")
	}

	_ = godotenv.Load(".env.local")
	if err := godotenv.Load(".env"); err != nil {
		log.Fatal(err)
	}

	dbConn := db.ConnectDB()

	store := customer.NewStore(dbConn)
	if err := store.Migrate(); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	raw, err := os.ReadFile(*file)
	if err != nil {
		log.Fatalf("read file: %v", err)
	}

	var customers []customer.Customer
	if err := json.Unmarshal(raw, &customers); err != nil {
		log.Fatalf("parse JSON: %v", err)
	}

	if err := store.BulkUpsert(customers); err != nil {
		log.Fatalf("upsert: %v", err)
	}

	log.Printf("seeded %d customers", len(customers))
}
