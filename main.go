package main

import (
	"fmt"
	"log"
	"net/http"
	"wallet-api/config"
	"wallet-api/handlers"
	"wallet-api/models"
	"wallet-api/utils"

	"github.com/graphql-go/graphql"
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

	initialWallet := models.Wallet{
		Address: "0x0000000000000000000000000000000000000000",
		Balance: 1000000,
	}

	result := utils.DB.FirstOrCreate(&initialWallet, models.Wallet{Address: initialWallet.Address})
	if result.Error != nil {
		log.Fatalf("Failed to create initial wallet: %v", result.Error)
	}

	fmt.Println("Application started successfully!")

	resolver := &handlers.Resolver{DB: utils.DB}

	schemaConfig := graphql.SchemaConfig{
		Query:    createQueryType(resolver),
		Mutation: createMutationType(resolver),
	}

	gqlSchema, err := graphql.NewSchema(schemaConfig)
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

func createQueryType(resolver *handlers.Resolver) *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"wallet": &graphql.Field{
				Type: walletType,
				Args: graphql.FieldConfigArgument{
					"address": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					address := p.Args["address"].(string)
					return resolver.GetWallet(p.Context, address)
				},
			},
		},
	})
}

func createMutationType(resolver *handlers.Resolver) *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{
		Name: "Mutation",
		Fields: graphql.Fields{
			"transfer": &graphql.Field{
				Type: transferResponseType,
				Args: graphql.FieldConfigArgument{
					"from_address": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"to_address": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.String),
					},
					"amount": &graphql.ArgumentConfig{
						Type: graphql.NewNonNull(graphql.Int),
					},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					fromAddress := p.Args["from_address"].(string)
					toAddress := p.Args["to_address"].(string)
					amount := int64(p.Args["amount"].(int))
					return resolver.Transfer(p.Context, fromAddress, toAddress, amount)
				},
			},
		},
	})
}

var walletType = graphql.NewObject(graphql.ObjectConfig{
	Name: "Wallet",
	Fields: graphql.Fields{
		"address": &graphql.Field{
			Type: graphql.String,
		},
		"balance": &graphql.Field{
			Type: graphql.Int,
		},
	},
})

var transferResponseType = graphql.NewObject(graphql.ObjectConfig{
	Name: "TransferResponse",
	Fields: graphql.Fields{
		"balance": &graphql.Field{
			Type: graphql.Int,
		},
		"error": &graphql.Field{
			Type: graphql.String,
		},
	},
})
