# UpWrk

## Database

### Create new migration
```bash
migrate create -ext sql -dir database/migrations -seq create_users_table
```

### Run migrations
```bash
migrate -path database/migrations -database "sqlite3://data/database.sqlite" force 1
```

