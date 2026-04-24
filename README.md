# Trading Journal API (Go + PostgreSQL)

## Features
- User Signup/Login
- Add Trades
- View Trades with Profit Calculation

## Tech
- Golang (net/http)
- PostgreSQL (pgx)

## Endpoints

POST /signup  
POST /login  
POST /trades  
GET /trades  

## Sample Trade JSON
{
  "symbol": "BTC",
  "buyPrice": 100,
  "sellPrice": 120,
  "quantity": 1
}