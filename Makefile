postgres:
	docker run --name timesense_pg -p 5432:5432 -e POSTGRES_USER=root -e POSTGRES_PASSWORD=secret -d postgres:17-alpine3.21

createdb:
	docker exec -it timesense_pg createdb --username=root --owner=root timesense

redis:
	docker run --name timesense_redis -p 6379:6379 -d redis:7.2.4-alpine

dropdb:
	docker exec -it timesense_pg dropdb timesense

migrate_create:
	migrate create -ext sql -dir db/migrations -seq ${name}

migrate_up:
	migrate -path db/migrations -database "postgresql://root:secret@localhost:5432/timesense?sslmode=disable" -verbose up

migrate_down:
	migrate -path db/migrations -database "postgresql://root:secret@localhost:5432/timesense?sslmode=disable" -verbose down

migrate_up_next:
	migrate -path db/migrations -database "postgresql://root:secret@localhost:5432/timesense?sslmode=disable" -verbose up 1

migrate_down_next:
	migrate -path db/migrations -database "postgresql://root:secret@localhost:5432/timesense?sslmode=disable" -verbose down 1

sqlc:
	sqlc generate

mock:
	mockgen -destination db/mock/store.go -package mockdb github.com/MaraSystems/timesense/db/sqlc Store

test:
	go test -v -cover ./...

test_wait:
	CompileDaemon -polling -build="go build -o exe ." -command="make test"

proto:
	@echo "Removing old files"
	rm -f pb/*.go
	rm -f docs/*.json
	
	@echo "🔄 Updating dependencies..."
	buf dep update

	@echo "🧹 Formatting..."
	buf format -w

	@echo "🔍 Linting..."
	buf lint

	@echo "⚙️ Generating code..."
	rm -rf gen
	buf generate

	@echo "✅ Done."

evans:
	evans --port 8080 -r repl --host localhost --package pb

build:
	make postgres & make redis & make sqlc & make mock & make proto & make createdb & make migrate_up

run:
	CompileDaemon -polling -build="go build -o main ." -command="./main"

.PHONY: postgres proto