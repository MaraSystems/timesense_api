postgres:
	docker run --name timesense_pg -p 5432:5432 -e POSTGRES_USER=root -e POSTGRES_PASSWORD=secret -d postgres:17-alpine3.21

createdb:
	docker exec -it timesense_pg createdb --username=root --owner=root timesense

cache:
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

dev:
	CompileDaemon -polling -build="go build -o exe ." -command="./main"

mock:
	mockgen -destination db/mock/store.go -package mockdb github.com/MaraSystems/timesense/db/sqlc Store

test:
	go test -v -cover ./...

test_wait:
	CompileDaemon -polling -build="go build -o exe ." -command="make test"

proto:
	rm -f pb/*.go
	rm -f docs/*.json

	protoc --proto_path=proto --go_out=pb --go_opt=paths=source_relative \
    --go-grpc_out=pb --go-grpc_opt=paths=source_relative \
	--grpc-gateway_out=pb --grpc-gateway_opt=paths=source_relative \
	--openapiv2_out=docs \
	--openapiv2_opt logtostderr=true \
    proto/*.proto

evans:
	evans --port 8080 -r repl --host localhost --package pb

.PHONY: postgres proto