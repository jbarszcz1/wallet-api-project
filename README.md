# BTP Token Transfer API

GraphQL API for transferring BTP tokens between wallets, built with Go and PostgreSQL.

## 📋 Requirements

- **Go 1.22.5** or newer
- **Docker** and **Docker Compose**

## 🚀 Installation and Setup

### 1. Clone the project

```bash
git clone <repository-url>
cd wallet-api-project
```

### 2. Create `.env` file

Create a `.env` file in the project root directory with the following content:

```env
# Production database
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=wallet_api

# Test database
DB_TEST_HOST=localhost
DB_TEST_PORT=5433
DB_TEST_USER=postgres
DB_TEST_PASSWORD=postgres
DB_TEST_NAME=wallet_api_test
```

### 3. Install Go dependencies

```bash
go mod download
go mod tidy
```

### 4. Start the application

```bash
docker compose up -d
```

Wait a few seconds for PostgreSQL to be ready. The application will start on port `8080`.

### 5. Open GraphiQL Playground

Open your browser and navigate to:
```
http://localhost:8080/graphql
```

## 📝 API Usage Examples

### Successful token transfer

```graphql
mutation {
  transfer(
    from_address: "0x0000000000000000000000000000000000000000"
    to_address: "0x1111111111111111111111111111111111111111"
    amount: 1000
  ) {
    balance
    error
  }
}
```

**Response:**
```json
{
  "data": {
    "transfer": {
      "balance": 999000,
      "error": null
    }
  }
}
```

### Transfer with insufficient balance

```graphql
mutation {
  transfer(
    from_address: "0x1111111111111111111111111111111111111111"
    to_address: "0x2222222222222222222222222222222222222222"
    amount: 5000000
  ) {
    balance
    error
  }
}
```

**Response:**
```json
{
  "data": {
    "transfer": {
      "balance": 0,
      "error": "insufficient balance"
    }
  }
}
```

### Check wallet balance

```graphql
query {
  wallet(address: "0x0000000000000000000000000000000000000000") {
    address
    balance
  }
}
```

**Response:**
```json
{
  "data": {
    "wallet": {
      "address": "0x0000000000000000000000000000000000000000",
      "balance": 999000
    }
  }
}
```

## 🧪 Running Tests

### Run all tests (after starting the application)

```bash
cd handlers
go test
```

**Expected output:**
```
PASS
ok      wallet-api/handlers     0.7s
```

### Run tests with verbose output

```bash
go test -v
```

### Run specific test

```bash
go test -v -run TestRaceCondition
```

### Available Tests

1. **TestBasicTransfer** - Basic transfer functionality
   - Successful transfer
   - Insufficient balance error

2. **TestRaceCondition** - Race condition test (main requirement test)
   - Wallet with 10 tokens
   - 3 simultaneous transfers: +1, -4, -7 tokens
   - Verifies balance never goes negative

3. **TestConcurrentTransfers** - Load test
   - 50 concurrent transfers
   - Verifies final balance accuracy

4. **TestDeadlock** - Deadlock detection test
   - Tests circular transfers (A→B, B→C, C→D, D→A)
   - Runs 20 iterations to detect potential deadlocks
   - Verifies alphabetical locking prevents deadlocks

5. **TestConcurrentTransfersToNewWallet** - Concurrent inserts test
   - 3 simultaneous transfers to the same new wallet
   - Runs 10 iterations to detect race conditions
   - Verifies UPSERT handles concurrent wallet creation

## 🛠️ Project Structure

```
wallet-api-project/
├── config/
│   └── config.go           # Application configuration
├── handlers/
│   ├── wallet_handlers.go  # GraphQL handlers
│   └── wallet_handlers_test.go # Tests
├── models/
│   └── wallet.go           # Wallet model
├── schema/
│   └── schema.go           # GraphQL schema
├── utils/
│   └── db.go               # Database connection
├── .env                    # Environment variables
├── .gitignore
├── docker-compose.yml      # Docker configuration
├── Dockerfile
├── go.mod
├── go.sum
├── init.sql                # Database initialization script
├── main.go                 # Application entry point
└── README.md
```

## 🔧 Stopping the Application

### Stop the application

```bash
docker compose down
```

### Remove database data (reset)

```bash
docker compose down -v
```

## ✨ Features

- ✅ Transfer BTP tokens between wallets
- ✅ Automatic wallet creation on first transfer
- ✅ Negative balance prevention
- ✅ Race condition handling for concurrent transfers
- ✅ Amount and address validation
- ✅ GraphiQL Playground for API testing
- ✅ Initial wallet with 1,000,000 BTP tokens
- ✅ Deadlock prevention using alphabetical lock ordering
- ✅ UPSERT mechanism for concurrent wallet creation

##  Security & Concurrency

The application uses PostgreSQL transactions with advanced concurrency control:

### Race Condition Prevention
- **SELECT FOR UPDATE** with alphabetical lock ordering prevents deadlocks
- Locks are always acquired in consistent order (alphabetically by address)
- Prevents circular wait conditions in bidirectional transfers (A→B and B→A)

### Concurrent Wallet Creation
- **UPSERT (ON CONFLICT)** handles multiple simultaneous transfers to new wallets
- Eliminates duplicate key constraint violations
- Ensures no tokens are lost during concurrent operations

### Guarantees
- ✅ Atomicity of operations
- ✅ Protection against race conditions
- ✅ Serializability of concurrent transfers
- ✅ Impossible to achieve negative balance
- ✅ No deadlocks in bidirectional transfers
- ✅ Safe concurrent wallet creation

## Technologies

- **Go 1.22.5** - Programming language
- **GraphQL** - API query language
- **PostgreSQL 14** - Database
- **GORM** - ORM for Go
- **Docker** - Containerization

