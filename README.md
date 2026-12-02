# Transaction Processing Engine

A lightweight, thread-safe RESTful card transaction processing backend written in Go using only the Go standard library.

---

## Project Overview

The **Transaction Processing Engine** simulates a core card payment processing service. It stores fictional payment cards in memory, verifies PINs using SHA-256 hashing, validates card status and card range, processes withdrawals and top-ups safely under concurrent requests, and records every transaction attempt in an in-memory ledger.

## Project Objective

- Practice building clean, idiomatic Go REST APIs using only the Go standard library (`net/http`, `encoding/json`, `crypto/sha256`, `sync`, `time`, `testing`).
- Understand how card validation, PIN verification, balance updates, and transaction logging work together in a backend payment engine.
- Ensure thread safety under concurrent requests using `sync.RWMutex`.
- Verify all positive, negative, and concurrency scenarios through automated Go tests and manual Postman / `curl` testing.

## Features

- **In-Memory Card Storage**: Stores cards in a Go `map` protected by `sync.RWMutex`.
- **SHA-256 PIN Security**: Converts PINs to lowercase SHA-256 hex digests; plaintext PINs are never stored, logged, or returned.
- **Transaction Processing (`POST /api/transaction`)**: Supports `withdraw` and `topup` with full input, card, range, status, PIN, and balance validation.
- **Balance Inquiry (`GET /api/card/balance/{cardNumber}`)**: Returns current balance, cardholder name, and status without exposing PIN data.
- **Transaction History (`GET /api/card/transactions/{cardNumber}`)**: Returns all recorded transactions (both `SUCCESS` and `FAILED`) for a specific card.
- **Atomic Concurrency Control**: Prevents race conditions and double-spending when multiple requests hit the same card simultaneously.

## Technology Stack

| Component | Purpose |
| :--- | :--- |
| Go (`1.22+`) | Programming language & runtime |
| `net/http` | HTTP server and REST routing |
| `encoding/json` | JSON request parsing and response encoding |
| `crypto/sha256` & `crypto/subtle` | SHA-256 PIN hashing & constant-time hash comparison |
| `encoding/hex` | Converting SHA-256 bytes to hex strings |
| `sync.RWMutex` | Thread-safe concurrent map and ledger access |
| `time` | UTC transaction timestamps |
| `testing` & `net/http/httptest` | Unit, API, and concurrency tests |

*Zero third-party libraries or external databases are used.*

## Folder Structure

```text
.
├── main.go                     # Application entry point; starts HTTP server on :8080
├── go.mod                      # Go module definition
├── .gitignore                  # Git ignore rules
├── README.md                   # Project documentation
├── engine/
│   ├── models.go               # Data models (Card, Transaction, API requests/responses)
│   ├── security.go             # SHA-256 PIN hashing and verification
│   ├── storage.go              # Thread-safe in-memory Go maps & sample seed cards
│   ├── transaction.go          # Validation and atomic transaction processing logic
│   └── handlers.go             # HTTP REST handlers and JSON error handling
├── tests/
│   └── transaction_test.go     # Automated tests for all 16+ assessment scenarios
└── docs/
    └── api-examples.md         # Detailed Postman & curl testing guide
```

> **Why `engine/` package?** Keeping core logic in `engine/` lets both `main.go` (`go run main.go`) and `tests/transaction_test.go` import and test the engine cleanly without duplicating code.

## Card Storage Explanation

Cards are stored inside `MemoryStore` in `engine/storage.go` using a Go map (`map[string]*Card`) keyed by `cardNumber`:

- Each `Card` holds `cardNumber`, `cardHolder`, `pinHash`, `balance`, and `status` (`ACTIVE` or `BLOCKED`).
- `pinHash` uses the JSON tag `json:"-"` so Go's JSON encoder can never serialize it into any API response.
- All reads use `mu.RLock()` and all state-changing operations acquire `mu.Lock()` so concurrent requests cannot corrupt balances or maps.

## SHA-256 PIN Hashing Explanation

Implemented in `engine/security.go`:

1. `HashPIN(pin)` takes the plaintext PIN string, computes its `sha256.Sum256` digest, and encodes it to a 64-character lowercase hex string via `hex.EncodeToString`.
2. `VerifyPIN(inputPIN, storedHash)` hashes the incoming PIN and compares the result against the stored hash using `subtle.ConstantTimeCompare`.

> **Production Security Note:** This project uses plain SHA-256 because the assessment specifically requires it. In real production banking systems, plain SHA-256 is not sufficient—production systems use per-record random salts, slow key-derivation functions (Argon2id, bcrypt, or PBKDF2), Hardware Security Modules (HSMs) with encrypted PIN blocks, strict rate limiting, and automatic card lockout after repeated failed attempts.

## Transaction Processing Workflow

When `POST /api/transaction` receives a request:

1. **JSON Parsing**: Decodes the JSON body (`400 Bad Request` on invalid JSON).
2. **Field Validation**: Ensures `cardNumber`, `pin`, `amount > 0`, and `type` (`withdraw` or `topup`) are valid. If `cardNumber` is present, failed validations are logged as `FAILED`.
3. **Card Lookup**: Checks whether `cardNumber` exists in the in-memory map (`404 Not Found`, `respCode: "05"` if missing).
4. **Card Range Validation**: Checks if the card belongs to the supported `4...` range (`400 Bad Request`, `respCode: "05"`, `"Unsupported card range"` for cards like `5123456789012345`).
5. **Status Validation**: Ensures the card is `ACTIVE` (`403 Forbidden`, `respCode: "07"`, `"Card is blocked"` if `BLOCKED`).
6. **PIN Verification**: Hashes the submitted PIN and compares it with `PinHash` (`401 Unauthorized`, `respCode: "06"`, `"Invalid PIN"` on mismatch).
7. **Balance Update**:
   - `withdraw`: Rejects if `amount > balance` (`422 Unprocessable Entity`, `respCode: "99"`, `"Insufficient balance"`), otherwise deducts `amount`.
   - `topup`: Adds `amount` to `balance`.
8. **Transaction Logging**: Generates a unique `transactionId` and records the `SUCCESS` or `FAILED` entry with a UTC `timestamp` (never recording any PIN or PIN hash).

## Sample Card Numbers & Demo PINs

| Card Number | Card Holder | Demo PIN | Initial Balance | Status | Purpose |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `4123456789012345` | John Doe | `1234` | `1000` | `ACTIVE` | Normal withdrawals & top-ups |
| `4123456789012346` | Jane Smith | `5678` | `2000` | `ACTIVE` | Normal withdrawals & top-ups |
| `5123456789012345` | Robert | `1234` | `1500` | `ACTIVE` | Testing unsupported card range rejection |
| `4123456789012347` | Alice Brown | `9999` | `500` | `BLOCKED` | Testing blocked-card rejection |

## API Endpoints

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `POST` | `/api/transaction` | Process a `withdraw` or `topup` transaction |
| `GET` | `/api/card/balance/{cardNumber}` | Retrieve current card balance and status |
| `GET` | `/api/card/transactions/{cardNumber}` | Retrieve transaction history for a specific card |

### Request & Response Examples

#### 1. Successful Withdrawal (`POST /api/transaction`)

Request:
```json
{
  "cardNumber": "4123456789012345",
  "pin": "1234",
  "type": "withdraw",
  "amount": 200
}
```

Response (`200 OK`):
```json
{
  "status": "SUCCESS",
  "respCode": "00",
  "balance": 800
}
```

#### 2. Invalid Card (`404 Not Found`)
```json
{
  "status": "FAILED",
  "respCode": "05",
  "message": "Invalid card"
}
```

#### 3. Invalid PIN (`401 Unauthorized`)
```json
{
  "status": "FAILED",
  "respCode": "06",
  "message": "Invalid PIN"
}
```

#### 4. Insufficient Balance (`422 Unprocessable Entity`)
```json
{
  "status": "FAILED",
  "respCode": "99",
  "message": "Insufficient balance"
}
```

#### 5. Blocked Card (`403 Forbidden`)
```json
{
  "status": "FAILED",
  "respCode": "07",
  "message": "Card is blocked"
}
```

#### 6. Unsupported Card Range (`400 Bad Request`)
```json
{
  "status": "FAILED",
  "respCode": "05",
  "message": "Unsupported card range"
}
```

For full request/response payloads for every endpoint and error case, see [docs/api-examples.md](docs/api-examples.md).

## Setup Instructions

### Prerequisites

- **Go 1.22 or higher** installed on your system.
- Verify Go is installed:
  ```bash
  go version
  ```

### Run the Application

1. Open a terminal in the project root folder.
2. Start the server:
   ```bash
   go run main.go
   ```
3. You should see:
   ```text
   Transaction Processing Engine listening on http://localhost:8080
   ```
4. To stop the server, press `Ctrl + C` in the terminal.

### Build an Executable

```bash
go build -o transaction-engine.exe .
```
(On macOS/Linux, omit `.exe`.)

### Run Automated Tests

```bash
go test -v ./...
```

To run with Go's race detector (requires `CGO_ENABLED=1` and a C compiler such as `gcc` on your `PATH`):
```bash
go test -race ./...
```

## How to Test Using Postman

1. Start the Go server (`go run main.go`).
2. In Postman, create the following three requests:

### Request 1: Process Transaction (Withdrawal / Top-up)
- **Method**: `POST`
- **URL**: `http://localhost:8080/api/transaction`
- **Headers**: `Content-Type: application/json`
- **Body**: Select **raw** -> **JSON**:
  - Withdrawal example:
    ```json
    {
      "cardNumber": "4123456789012345",
      "pin": "1234",
      "type": "withdraw",
      "amount": 200
    }
    ```
  - Top-up example:
    ```json
    {
      "cardNumber": "4123456789012345",
      "pin": "1234",
      "type": "topup",
      "amount": 500
    }
    ```

### Request 2: Check Card Balance
- **Method**: `GET`
- **URL**: `http://localhost:8080/api/card/balance/4123456789012345`
- **Headers**: None required
- **Body**: None

### Request 3: Get Card Transaction History
- **Method**: `GET`
- **URL**: `http://localhost:8080/api/card/transactions/4123456789012345`
- **Headers**: None required
- **Body**: None

## How to Test Using `curl`

On Windows PowerShell, use `curl.exe` (since `curl` is an alias for `Invoke-WebRequest` in PowerShell):

```powershell
# 1. Withdraw 200 from John Doe's card (1000 -> 800)
curl.exe -X POST http://localhost:8080/api/transaction -H "Content-Type: application/json" -d "{\"cardNumber\":\"4123456789012345\",\"pin\":\"1234\",\"type\":\"withdraw\",\"amount\":200}"

# 2. Top up 300 on John Doe's card (800 -> 1100)
curl.exe -X POST http://localhost:8080/api/transaction -H "Content-Type: application/json" -d "{\"cardNumber\":\"4123456789012345\",\"pin\":\"1234\",\"type\":\"topup\",\"amount\":300}"

# 3. Check balance
curl.exe http://localhost:8080/api/card/balance/4123456789012345

# 4. Check transaction history
curl.exe http://localhost:8080/api/card/transactions/4123456789012345
```

## Expected Results

- Withdrawals subtract from the balance when valid and return `respCode: "00"`.
- Top-ups add to the balance and return `respCode: "00"`.
- Card `5123456789012345` is rejected with `Unsupported card range` (`respCode: "05"`).
- Card `4123456789012347` is rejected with `Card is blocked` (`respCode: "07"`).
- Wrong PIN returns `Invalid PIN` (`respCode: "06"`).
- Overdrawing returns `Insufficient balance` (`respCode: "99"`).
- All attempts with a `cardNumber` appear in `GET /api/card/transactions/{cardNumber}` without any PIN details.

## Known Limitations

- **In-Memory Only**: Data resets whenever the server restarts (no persistent database).
- **Fixed Seed Data**: Sample cards are loaded at startup; there is no endpoint to create or unblock cards at runtime.
- **Plain SHA-256 PIN Hashing**: Used strictly to satisfy assessment requirements; production systems must use salted KDFs / HSM PIN blocks and brute-force lockout.
- **No TLS / Auth Middleware**: Runs over plain HTTP on `localhost:8080` for local assessment testing.
