# Foizlarni hisoblash

Turli valyutalar uchun foiz kalkulyatori / Percentage calculator for different currencies

## Tech Stack

- **Backend**: Go 1.21+ with Fiber framework
- **Frontend**: HTML5, Bootstrap 5.3.3, Vanilla JavaScript

## Installation

```bash
# Install Go dependencies
go mod download

# Run the server
go run main.go
```

Server will start at `http://localhost:3000`

## Build

```bash
# Build binary
go build -o foizlarni-hisoblash main.go

# Run binary
./foizlarni-hisoblash
```

## Build All Devices

```bash
go tool dist list
```

## Build for Docker

```bash
# Build Docker image
docker build -t foizlarni-hisoblash .
```

## Features

- Calculate percentages for multiple currencies
- Supported currencies: UZS, RUB, USD, EUR, JPY, NZD, AUD, CHF, GBP
- Real-time calculation
- Responsive design with Bootstrap

## License

See LICENSE file

## Author

[asaKew](https://t.me/asaKew)
