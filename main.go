package main

import (
	"fmt"
	"log"

	"github.com/GTMdr/storage-factory-pattern/storage"
)

func main() {
	// Тестируем In-Memory
	fmt.Println("=== Testing Memory Storage ===")
	store1, err := storage.NewStorage("memory")
	if err != nil {
		log.Fatal(err)
	}
	store1.Save("name", "John")
	store1.Get("name")

	// Тестируем PostgreSQL
	fmt.Println("\n=== Testing Postgres Storage ===")
	store2, err := storage.NewStorage("postgres")
	if err != nil {
		log.Fatal(err)
	}
	store2.Save("email", "john@example.com")
	store2.Get("email")
}
