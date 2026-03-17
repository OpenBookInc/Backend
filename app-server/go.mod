module github.com/openbook/app-server

go 1.25.4

require (
	github.com/MicahParks/keyfunc/v3 v3.8.0
	github.com/go-chi/chi/v5 v5.2.1
	github.com/go-chi/cors v1.2.2
	github.com/golang-jwt/jwt/v5 v5.2.2
	github.com/gorilla/websocket v1.5.3
	github.com/jackc/pgx/v5 v5.7.6
	github.com/openbook/shared v0.0.0
	github.com/shopspring/decimal v1.4.0
)

require (
	github.com/MicahParks/jwkset v0.11.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	golang.org/x/crypto v0.47.0 // indirect
	golang.org/x/sync v0.19.0 // indirect
	golang.org/x/text v0.34.0 // indirect
	golang.org/x/time v0.9.0 // indirect
)

replace github.com/openbook/shared => ../shared
