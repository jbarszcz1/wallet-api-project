package schema

import (
	"wallet-api/handlers"

	"github.com/graphql-go/graphql"
)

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

// NewSchema creates and returns the GraphQL schema
func NewSchema(resolver *handlers.Resolver) (graphql.Schema, error) {
	schemaConfig := graphql.SchemaConfig{
		Query:    createQueryType(resolver),
		Mutation: createMutationType(resolver),
	}

	return graphql.NewSchema(schemaConfig)
}
