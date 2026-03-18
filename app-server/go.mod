module github.com/openbook/app-server

go 1.25.4

require (
	github.com/MicahParks/keyfunc/v3 v3.8.0
	github.com/go-chi/chi/v5 v5.2.1
	github.com/go-chi/cors v1.2.2
	github.com/go-playground/validator/v10 v10.30.1
	github.com/golang-jwt/jwt/v5 v5.2.2
	github.com/gorilla/websocket v1.5.3
	github.com/jackc/pgx/v5 v5.7.6
	github.com/openbook/protocols v0.0.0
	github.com/openbook/shared v0.0.0
	github.com/shopspring/decimal v1.4.0
	google.golang.org/grpc v1.64.0
	matching-clients v0.0.0
)

require (
	github.com/MicahParks/jwkset v0.11.0 // indirect
	github.com/gabriel-vasile/mimetype v1.4.12 // indirect
	github.com/go-playground/locales v0.14.1 // indirect
	github.com/go-playground/universal-translator v0.18.1 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/leodido/go-urn v1.4.0 // indirect
	golang.org/x/crypto v0.47.0 // indirect
	golang.org/x/net v0.49.0 // indirect
	golang.org/x/sync v0.19.0 // indirect
	golang.org/x/sys v0.40.0 // indirect
	golang.org/x/text v0.34.0 // indirect
	golang.org/x/time v0.9.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240318140521-94a12d6c2237 // indirect
	google.golang.org/protobuf v1.34.1 // indirect
)

replace github.com/openbook/protocols => ../shared/protocols

replace github.com/openbook/shared => ../shared

replace matching-clients => ../matching-clients
