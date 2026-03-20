module github.com/openbook/dev-tools

go 1.25.4

require (
	github.com/jackc/pgx/v5 v5.7.6
	github.com/openbook/shared v0.0.0
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/stretchr/testify v1.8.4 // indirect
	golang.org/x/crypto v0.47.0 // indirect
	golang.org/x/text v0.34.0 // indirect
)

replace github.com/openbook/shared => ../shared
