# Gator — RSS Feed Aggregator

Gator is a command-line RSS feed aggregator written in Go. It allows users to discover, follow, collect, and browse RSS feeds directly from their terminal.

Gator uses PostgreSQL to store users, feeds, follow relationships, and articles.

## Features

- Register and switch between users
- Add and list RSS feeds
- Follow and unfollow feeds
- Automatically collect RSS posts at configurable intervals
- Store articles in PostgreSQL
- Browse recent articles from followed feeds
- Prevent duplicate feed and post records
- Manage database schemas through migrations


## Prerequisites

Make sure you have the following tools installed:

- Go
- PostgreSQL
- Git
- Goose (for database migrations)

Install Goose:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Make sure your Go binary directory is included in your PATH.

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Installation

Install Gator using:

```bash
go install github.com/egvist/gator@latest
```

Alternatively, clone and build the project:

```bash
git clone https://github.com/egvist/gator.git
cd gator
go build -o gator .
```

You can also install it directly from the cloned repository:

```bash
go install .
```

Once installed, run the application using the `gator` command.

## Database Setup

Start PostgreSQL and connect to the server.

On Linux:

```bash
sudo -u postgres psql
```

Create a database:

```sql
CREATE DATABASE gator;
```

Exit PostgreSQL:

```sql
\q
```

Clone the repository if you have not already done so:

```bash
git clone https://github.com/egvist/gator.git
cd gator
```

Run the database migrations from the project root:

```bash
goose -dir sql/schema postgres \
  "postgres://postgres:PASSWORD@localhost:5432/gator?sslmode=disable" up
```

Replace `PASSWORD` with your PostgreSQL user's password.

The migrations create the following tables:

- `users`
- `feeds`
- `feed_follows`
- `posts`

## Configuration

Create a configuration file named `.gatorconfig.json` in your home directory.

```bash
nano ~/.gatorconfig.json
```

Add the following configuration:

```json
{
  "db_url": "postgres://postgres:PASSWORD@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

Replace the database credentials with your own.

The `current_user_name` field is automatically updated when you register or log in.

Keep this configuration file private because it contains database credentials. Do not commit it to Git.

## Usage

### User Management

Register a new user:

```bash
gator register alice
```

Switch to an existing user:

```bash
gator login alice
```

List all registered users:

```bash
gator users
```

### Feed Management

Add a new RSS feed:

```bash
gator addfeed "Hacker News" "https://hnrss.org/newest"
```

Adding a feed automatically follows it for the current user.

List all available feeds:

```bash
gator feeds
```

Follow an existing feed:

```bash
gator follow "https://hnrss.org/newest"
```

List followed feeds:

```bash
gator following
```

Unfollow a feed:

```bash
gator unfollow "https://hnrss.org/newest"
```

### Feed Aggregation

Start the RSS aggregator:

```bash
gator agg 1m
```

The aggregator runs continuously and fetches one feed per interval, prioritizing feeds that have never been fetched or were fetched least recently.

Articles are parsed and stored in PostgreSQL.

Use a reasonable fetching interval to avoid overwhelming external servers.

Press `Ctrl+C` to stop the aggregator.

### Browse Articles

Display the two most recent articles from your followed feeds:

```bash
gator browse
```

Display up to ten articles:

```bash
gator browse 10
```

The aggregator must have collected articles before they can be browsed.

### Reset Database

```bash
gator reset
```

**Warning:** This command deletes all users, feeds, follow relationships, and stored posts. It is intended for development purposes only.

## Command Reference

| Command | Description |
|---|---|
| `gator register <username>` | Register a new user |
| `gator login <username>` | Switch the current user |
| `gator users` | List registered users |
| `gator addfeed <name> <url>` | Add and follow an RSS feed |
| `gator feeds` | List all feeds |
| `gator follow <url>` | Follow an existing feed |
| `gator following` | List followed feeds |
| `gator unfollow <url>` | Unfollow a feed |
| `gator agg <duration>` | Start continuous feed aggregation |
| `gator browse [limit]` | Browse recent articles |
| `gator reset` | Delete all application records |

## Running the Aggregator

Gator is designed to work with two terminal sessions.

Terminal 1:

```bash
gator agg 1m
```

Terminal 2:

```bash
gator following
gator browse 10
```

The first process collects articles while the second allows users to interact with the stored data.

## Development

Install SQLC:

```bash
go install github.com/sqlc-dev/sqlc/c