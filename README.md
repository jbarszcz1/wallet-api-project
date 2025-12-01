# BTP Token Transfer API

GraphQL API do transferowania tokenów BTP pomiędzy portfelami, zbudowane w Go z wykorzystaniem PostgreSQL.

##  Wymagania

- **Go 1.22.5** lub nowszy
- **Docker** i **Docker Compose**


##  Instalacja i uruchomienie

### 1. Sklonuj projekt

```bash
git clone <repository-url>
cd wallet-api-project
```

### 2. Utwórz plik `.env`

W głównym katalogu projektu utwórz plik `.env` z następującą zawartością:

```env
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=wallet_api
```

### 3. Zainstaluj zależności Go

```bash
go mod download
go mod tidy
```

### 4. Uruchom aplikację

```bash
docker compose up -d
```

Poczekaj kilka sekund, aż PostgreSQL będzie gotowy.

Aplikacja uruchomi się na porcie `8080`.


### 5. Otwórz GraphiQL Playground

Przejdź do przeglądarki i otwórz:
```
http://localhost:8080/graphql
```

## Przykłady użycia API

### Transfer tokenów (sukces)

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

**Odpowiedź:**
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

### Transfer tokenów (niewystarczające środki)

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

**Odpowiedź:**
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

### Sprawdzenie salda portfela

```graphql
query {
  wallet(address: "0x0000000000000000000000000000000000000000") {
    address
    balance
  }
}
```

**Odpowiedź:**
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

## Uruchamianie testów

### Uruchom wszystkie testy(Po uruchomieniu aplikacji)

```bash
cd handlers
go test
```

**Oczekiwany wynik:**
```
PASS
ok      wallet-api/handlers     0.5s
```

### Uruchom testy z szczegółami

```bash
go test -v
```

### Uruchom konkretny test

```bash
go test -v -run TestRaceCondition
```

### Dostępne testy

1. **TestBasicTransfer** - podstawowe testy transferu
   - Sukces transferu
   - Niewystarczające saldo

2. **TestRaceCondition** - test race conditions (główny test z wymagań)
   - Portfel z 10 tokenami
   - 3 jednoczesne transfery: +1, -4, -7 tokenów
   - Sprawdza czy balans nigdy nie jest ujemny

3. **TestConcurrentTransfers** - test obciążeniowy
   - 50 jednoczesnych transferów
   - Weryfikuje poprawność sumy końcowej

## Struktura projektu

```
wallet-api-project/
├── config/
│   └── config.go           # Konfiguracja aplikacji
├── handlers/
│   ├── wallet_handlers.go  # Handlery GraphQL
│   └── wallet_handlers_test.go # Testy
├── models/
│   └── wallet.go           # Model portfela
├── schema/
│   └── schema.go           # Schemat GraphQL
├── utils/
│   └── db.go               # Połączenie z bazą danych
├── .env                    # Zmienne środowiskowe
├── .gitignore
├── docker-compose.yml      # Konfiguracja Docker
├── Dockerfile
├── go.mod
├── go.sum
├── main.go                 # Punkt wejścia aplikacji
└── README.md
```

##  Zatrzymanie aplikacji



### Zatrzymaj aplikację

```bash
docker compose down
```

### Usuń dane bazy danych (reset)

```bash
docker compose down -v
```

## Funkcjonalności

- ✅ Transfer tokenów BTP między portfelami
- ✅ Automatyczne tworzenie nowych portfeli przy pierwszym transferze
- ✅ Ochrona przed ujemnym saldem
- ✅ Obsługa race conditions przy jednoczesnych transferach
- ✅ Walidacja kwot i adresów
- ✅ GraphiQL Playground do testowania API
- ✅ Inicjalny portfel z 1,000,000 BTP tokenów

##  Bezpieczeństwo

Aplikacja wykorzystuje transakcje PostgreSQL z `SELECT FOR UPDATE` do zapewnienia:
- Atomowości operacji
- Ochrony przed race conditions
- Serialowalności jednoczesnych transferów
- Niemożności uzyskania ujemnego salda

