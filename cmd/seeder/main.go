package main

import (
	"OnionArch/internal/infrastructure/database/csv"
	"fmt"
	"log"
	"os"

	"github.com/gocarina/gocsv"
	"github.com/google/uuid"
)

func main() {
	filePath := "data/tasks.csv"

	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatal(err)
	}

	initialTasks := []csv.TaskModel{
		{
			ID:          uuid.NewString(),
			Title:       "Setup Onion Architecture",
			Description: "Define domain, application, and infra layers",
			Status:      "DONE",
		},
		{
			ID:          uuid.NewString(),
			Title:       "Implement CSV Persistence",
			Description: "Use gocsv to save data to flat files",
			Status:      "IN_PROGRESS",
		},
		{
			ID:          uuid.NewString(),
			Title:       "Build Next.js Frontend",
			Description: "Create a beautiful dashboard for tasks",
			Status:      "TODO",
		},
	}

	file, err := os.Create(filePath)
	if err != nil {
		log.Fatalf("Could not create seed file: %v", err)
	}
	defer file.Close()

	if err := gocsv.MarshalFile(&initialTasks, file); err != nil {
		log.Fatalf("Could not marshal seed data: %v", err)
	}

	fmt.Printf("Successfully seeded %d tasks into %s\n", len(initialTasks), filePath)
}
