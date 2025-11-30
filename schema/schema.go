package schema

const SchemaDefinition = `
type Query {
  wallet(address: String!): Wallet
}

type Mutation {
  transfer(from_address: String!, to_address: String!, amount: Int!): TransferResponse!
}

type Wallet {
  address: String!
  balance: Int!
}

type TransferResponse {
  balance: Int!
  error: String
}

schema {
  query: Query
  mutation: Mutation
}
`
