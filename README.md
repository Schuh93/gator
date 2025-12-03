# Gator

Gator is an RSS feed aggregator, a CLI tool that allows you to:
- Add RSS feeds from across the internet to be collected
- Store the collected posts in a PostgreSQL database
- Follow and unfollow RSS feeds that other users have added
- View summaries of the aggregated posts in the terminal, with a link to the full post

## Setup
For gator to work, Go, goose and Postgres are needed:

1. [Go toolchain v1.25 or later](https://go.dev/doc/install)

2. goose
```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```
3. Postgres v15 or later
- macOS with [brew](https://brew.sh/):
```bash
brew install postgresql@15
```
- Linux / WSL (Debian) ([docs](https://learn.microsoft.com/en-us/windows/wsl/tutorials/wsl-database#install-postgresql)):
```bash
sudo apt update
sudo apt install postgresql postgresql-contrib
```
4. sqlc (optional)
```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

On Linux, the password for Postgres can be changed by:
```bash
sudo passwd postgres
```
Then, start the Postgres server:
- macOS:
```bash
brew services start postgresql@15
```
- Linux:
```bash
sudo service postgresql start
```
The format of the connection string is:
```
protocol://username:password@host:port/database
```
E.g.:
```
"postgres://postgres:postgres@localhost:5432/gator"
```
Without a password, this becomes:
```
"postgres://postgres:@localhost:5432/gator"
```
From sql/schema, run
```bash
# goose postgres <connection_string> up

# example:
goose postgres "postgres://postgres:postgres@localhost:5432/gator" up
```

## Build and Run
From the root of the repository:
```bash
go build -o gator
./gator <command_name> [arguments]
```

## Commands:
Possible commands are:
- `login [user_name]`: logs in the current user
- `register [user_name]`: adds a new user
- `users`: lists all users
- `reset`: deletes all entries from all tables
- `addfeed [feed_name] [feed_url]`: adds a feed connected to the current user and creates a feed follow record
- `feeds`: lists all feeds
- `follow [url]`: creates a new feed follow record for the current user
- `following`: lists names of the feeds the current user is following
- `unfollow [url]`: deletes the feed follow record for the current user
- `agg [time_between_requests] (e.g. 5s or 10m)`: periodically fetches RSS feeds and stores new posts in the database
- `browse [limit] (optional)`: lists the most recent posts for the current user’s followed feeds (default limit: 2)

## Example Usage

With PostgreSQL running and migrations applied:
```bash
go build -o gator
# register a user:
./gator register alice
# log in as that user: 
./gator login alice
# add a feed and follow it:
./gator addfeed "Blog Name" "https://example.com/rss"
# start the aggregator to fetch posts every minute:
./gator agg 1m
# in another terminal:
./gator browse
```