# API Testing Examples (Postman & `curl`)

Base URL: `http://localhost:8080`

---

## 1. `POST /api/transaction`

- **Method**: `POST`
- **URL**: `http://localhost:8080/api/transaction`
- **Headers**:
  - `Content-Type: application/json`

### Example A: Successful Withdrawal
**Body (`raw` -> `JSON`):**
```json
{
  "cardNumber": "4123456789012345",
  "pin": "1234",
  "type": "withdraw",
  "amount": 200
}
```
**Expected Response (`200 OK`):**
```json
{
  "status": "SUCCESS",
  "respCode": "00",
  "balance": 800
}
```
**curl:**
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":200}'
```

---

### Example B: Successful Top-Up
**Body (`raw` -> `JSON`):**
```json
{
  "cardNumber": "4123456789012346",
  "pin": "5678",
  "type": "topup",
  "amount": 500
}
```
**Expected Response (`200 OK`):**
```json
{
  "status": "SUCCESS",
  "respCode": "00",
  "balance": 2500
}
```

---

### Example C: Invalid Card
**Body (`raw` -> `JSON`):**
```json
{
  "cardNumber": "4999999999999999",
  "pin": "1234",
  "type": "withdraw",
  "amount": 100
}
```
**Expected Response (`404 Not Found`):**
```json
{
  "status": "FAILED",
  "respCode": "05",
  "message": "Invalid card"
}
```

---

### Example D: Unsupported Card Range (`5123456789012345`)
**Body (`raw` -> `JSON`):**
```json
{
  "cardNumber": "5123456789012345",
  "pin": "1234",
  "type": "withdraw",
  "amount": 100
}
```
**Expected Response (`400 Bad Request`):**
```json
{
  "status": "FAILED",
  "respCode": "05",
  "message": "Unsupported card range"
}
```

---

### Example E: Invalid PIN
**Body (`raw` -> `JSON`):**
```json
{
  "cardNumber": "4123456789012345",
  "pin": "0000",
  "type": "withdraw",
  "amount": 100
}
```
**Expected Response (`401 Unauthorized`):**
```json
{
  "status": "FAILED",
  "respCode": "06",
  "message": "Invalid PIN"
}
```

---

### Example F: Blocked Card (`4123456789012347`)
**Body (`raw` -> `JSON`):**
```json
{
  "cardNumber": "4123456789012347",
  "pin": "9999",
  "type": "withdraw",
  "amount": 100
}
```
**Expected Response (`403 Forbidden`):**
```json
{
  "status": "FAILED",
  "respCode": "07",
  "message": "Card is blocked"
}
```

---

### Example G: Insufficient Balance
**Body (`raw` -> `JSON`):**
```json
{
  "cardNumber": "4123456789012345",
  "pin": "1234",
  "type": "withdraw",
  "amount": 5000
}
```
**Expected Response (`422 Unprocessable Entity`):**
```json
{
  "status": "FAILED",
  "respCode": "99",
  "message": "Insufficient balance"
}
```

---

### Example H: Validation Errors (`400 Bad Request`)

- **Unsupported type**: `{"cardNumber":"4123456789012345","pin":"1234","type":"transfer","amount":100}` -> `respCode: "01"`
- **Zero / negative amount**: `{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":-10}` -> `respCode: "01"`
- **Missing card number**: `{"pin":"1234","type":"withdraw","amount":100}` -> `respCode: "01"`
- **Missing PIN**: `{"cardNumber":"4123456789012345","type":"withdraw","amount":100}` -> `respCode: "01"`
- **Invalid JSON**: `{invalid` -> `respCode: "01"`, `"message": "Invalid JSON request body"`

---

## 2. `GET /api/card/balance/{cardNumber}`

- **Method**: `GET`
- **URL**: `http://localhost:8080/api/card/balance/4123456789012345`
- **Headers**: None
- **Body**: None

**Expected Response (`200 OK`):**
```json
{
  "cardNumber": "4123456789012345",
  "cardHolder": "John Doe",
  "balance": 800,
  "status": "ACTIVE"
}
```

**Invalid Card (`404 Not Found`):**
```json
{
  "status": "FAILED",
  "respCode": "05",
  "message": "Invalid card"
}
```

**curl:**
```bash
curl http://localhost:8080/api/card/balance/4123456789012345
```

---

## 3. `GET /api/card/transactions/{cardNumber}`

- **Method**: `GET`
- **URL**: `http://localhost:8080/api/card/transactions/4123456789012345`
- **Headers**: None
- **Body**: None

**Expected Response (`200 OK`):**
```json
{
  "cardNumber": "4123456789012345",
  "transactions": [
    {
      "transactionId": "TXN-1733149000000000000-000001",
      "cardNumber": "4123456789012345",
      "type": "withdraw",
      "amount": 200,
      "status": "SUCCESS",
      "timestamp": "2026-12-02T14:20:00Z"
    }
  ]
}
```

**curl:**
```bash
curl http://localhost:8080/api/card/transactions/4123456789012345
```
