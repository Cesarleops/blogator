# Blogator

A command-line RSS aggregator written in Go. Blogator lets several users register,
follow RSS feeds, periodically scrape new posts into a Postgres database, and browse
the posts from the feeds they follow.

## Requirements

- [Go](https://go.dev/dl/) 1.27 or newer
- [PostgreSQL](https://www.postgresql.org/) running locally (or reachable over the network)
- [goose](https://github.com/pressly/goose) for running database migrations
- [sqlc](https://sqlc.dev/) only if you want to regenerate the database code

```sh
go install github.com/pressly/goose/v3/cmd/goose@latest
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

## Setup

### 1. Create the database

```sh
createdb blogator
```

### 2. Configure the migration connection

Migrations are driven by goose and read their connection info from `.env` in the
project root:

```sh
GOOSE_DRIVER=postgres
GOOSE_DBSTRING="postgres://<user>:<password>@localhost:5432/blogator?sslmode=disable"
GOOSE_MIGRATION_DIR=./db/sql/schema/migrations
```

Adjust `GOOSE_DBSTRING` to match your local Postgres credentials.

### 3. Run the migrations

```sh
goose up
```

This creates the `users`, `feeds`, `feed_follows`, and `posts` tables. To undo them:

```sh
goose down
```

### 4. Create the application config file

Blogator reads its own config from `~/.gatorconfig.json` in your home directory.
It expects a `db_url` field; the `username` field is filled in later by the
`register`/`login` commands.

```sh
cat > ~/.gatorconfig.json <<'EOF'
{
  "db_url": "postgres://<user>:<password>@localhost:5432/blogator?sslmode=disable"
}
EOF
```

> The `db_url` here must point at the same database you migrated above.

### 5. Build

```sh
go build -o blogator ./cmd/blogator
```

## Usage

All commands have the form:

```sh
./blogator <command> [args...]
```

### Commands

| Command | Arguments | Description |
| --- | --- | --- |
| `register <username>` | username | Create a user and log in as them |
| `login <username>` | username | Log in as an existing user (case-insensitive) |
| `users` | – | List all users; the current user is marked `(current)` |
| `reset` | – | Delete **all** users and their data (development only) |
| `addfeed <name> <url>` | name, URL | Add a feed and automatically follow it |
| `feeds` | – | List every feed, with its URL and owner |
| `follow <url>` | feed URL | Follow an existing feed |
| `following` | – | List the feeds the current user follows |
| `unfollow <url>` | feed URL | Stop following a feed |
| `agg <duration>` | duration, e.g. `30s`, `5m` | Continuously scrape the next due feed on an interval |
| `browse [limit]` | optional limit (default `2`) | Show the titles of the latest posts from your feeds |
| `config` | – | Print the contents of `~/.gatorconfig.json` |

Commands marked as requiring a user (`addfeed`, `follow`, `following`, `unfollow`,
`browse`) fail unless you are registered or logged in.

### Example workflow

```sh
# Create a user (also logs you in)
./blogator register alice

# Add an RSS feed; you automatically follow it
./blogator addfeed "Go Blog" https://go.dev/blog/feed.atom

# See all known feeds
./blogator feeds

# Follow a feed someone else added
./blogator follow https://blog.boot.dev/index.xml

# List what you follow
./blogator following

# Start the aggregator; it picks the least-recently-fetched feed each tick.
# Leave it running in its own terminal.
./blogator agg 30s

# In another terminal, browse the newest post titles
./blogator browse 10

# Stop following a feed
./blogator unfollow https://blog.boot.dev/index.xml
```

`agg` runs until interrupted (`Ctrl+C`). Each tick it fetches the feed that has gone
the longest without being scraped, marks it as fetched, and stores its items as posts.
Duplicate post URLs are ignored.

## Project structure

```text
cmd/blogator/          Entrypoint: parses args, opens the DB, runs the command
internal/cli/          Registers commands and their middlewares
internal/commands/     Command registry and dispatch
internal/handlers/     Implementations of each command
internal/middlewares/  Auth middleware that resolves the logged-in user
internal/config/       Reads/writes ~/.gatorconfig.json
internal/rss/          RSS fetching and scraping logic
internal/database/     sqlc-generated queries and models
db/sql/queries/        SQL query definitions used by sqlc
db/sql/schema/         goose migrations
```

## Development

After changing SQL queries in `db/sql/queries/` or the schema, regenerate the
database code:

```sh
sqlc generate
```

Run the code without building a binary:

```sh
go run ./cmd/blogator register alice
```
