package main

import (
	"fmt"
	"log"
	"net/http"
	"wallet-api/config"
	"wallet-api/handlers"
	"wallet-api/models"
	"wallet-api/schema"
	"wallet-api/utils"

	"github.com/graphql-go/handler"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := utils.ConnectDB(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := models.Migrate(utils.DB); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	fmt.Println("Application started successfully!")

	resolver := &handlers.Resolver{DB: utils.DB}

	gqlSchema, err := schema.NewSchema(resolver)
	if err != nil {
		log.Fatalf("Failed to create GraphQL schema: %v", err)
	}

	h := handler.New(&handler.Config{
		Schema:   &gqlSchema,
		Pretty:   true,
		GraphiQL: true,
	})

	http.Handle("/graphql", h)

	port := ":8080"
	fmt.Printf("GraphQL server running at http://localhost%s/graphql\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
