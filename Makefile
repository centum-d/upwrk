run:
	npm run dev --prefix ./ui/ & go run --tags "fts5" ./cmd/server/.
run-app:
	go run --tags "fts5" ./cmd/server/.
run-ui:
	npm run dev --prefix ./ui/
build-app:
	go build -v -o ./server -ldflags="-s -w" --tags "fts5" ./cmd/server/.
build-ui:
	npm run build --prefix ./ui/
run-preview:
	npm run preview --prefix ./ui/
migrate/up:
	migrate -path database/migrations -database "sqlite3://data/database.sqlite" -verbose up
migrate/down:
	migrate -path database/migrations -database "sqlite3://data/database.sqlite" -verbose down