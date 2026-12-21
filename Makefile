ifneq (,$(wildcard ./.env))
	include .env
	export
endif

build_dir = ./bin
binary_name = library-api
main_package_path = ./
postgres_url="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable"

run:
	go run .

build:
	@mkdir -p ${build_dir}
	GOARCH=amd64 GOOS=linux CGO_ENABLED=0 go build -o ${build_dir}/${binary_name}-linux ${main_package_path}
	GOARCH=amd64 GOOS=windows CGO_ENABLED=0 go build -o ${build_dir}/${binary_name}-windows.exe ${main_package_path}

test:
	go test ./... -count=1 -v

migrate_up:
	migrate -database ${postgres_url} -path db/migrations up

migrate_down:
	migrate -path ./db/migrations -database ${postgres_url} down


docker-up:
	docker compose up --build

