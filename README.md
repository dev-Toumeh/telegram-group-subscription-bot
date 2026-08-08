# Group Subscription Telegram Bot

Telegram bot for managing paid group subscriptions, payment verification, invite links, translations, and administrative settings.

## Workspace layout

The source worktrees and runtime files are kept separate:

```text
group-subscription-bot/
├── sources/
│   ├── main/       # Production source on the main branch
│   └── demo/       # Demo source on the demo branch
├── demo/           # Compiled demo runtime
├── instances/      # Deployed development/customer instances
└── releases/       # Immutable production release binaries
    ├── v-1.0.0/
    ├── v-1.0.1/
    └── latest -> v-1.0.1
```

Run source commands from the appropriate directory under `sources`. The
top-level `demo`, `instances`, and `releases` directories are runtime storage
and must not contain Git worktrees. The build-release script creates each
versioned release and updates the `latest` symbolic link after a successful
build.

### Build a release

Run the release script from the source worktree:

```bash
./scripts/build-releases.sh
```

The script detects the current branch. The `main` branch builds `./cmd/bot`
under `releases/`; the `demo` branch builds `./cmd/demo` under `demo/`. An
`update` increments the patch version, while an `upgrade` increments the minor
version. The displayed default path is calculated from the checkout location,
not hardcoded. A standalone clone uses the ignored `.runtime/` directory unless
another path is entered.

## Requirements

### Software

- Go 1.22.1 or newer
- Git
- Air for development

Check the installed Go version:

```bash
go version
```

Install Air:

```bash
go install github.com/air-verse/air@latest
```

Check the Air installation:

```bash
air -v
```

### Telegram

The application requires:

- A Telegram bot token from BotFather
- The Telegram user ID of the bot owner
- The private channel ID
- The bot added as an administrator of the private channel

### Google Cloud Translation

Google Cloud Translation is used to translate descriptions managed through the bot's administration interface.

The application requires:

- A Google Cloud project
- The Cloud Translation API enabled in that project
- A service account with translation access
- A downloaded service-account JSON credential file

### Environment configuration

The `.env` file contains application and external-service configuration:

```env
# Telegram
BOT_TOKEN=
OWNER_ID=
PRIVATE_CHANNEL_ID=

# Application
DATABASE_PATH=./data/bot.db
DEFAULT_LANGUAGE=en
DEBUG_LOG=false

# Binance API
BINANCE_API_KEY=
BINANCE_API_SECRET=

# Google Cloud Translation
GOOGLE_CLOUD_PROJECT=
GOOGLE_APPLICATION_CREDENTIALS=
```

`GOOGLE_APPLICATION_CREDENTIALS` must contain the absolute path to the Google service-account JSON file.


## Development

Development uses the files under `devtools`:

```text
devtools/
├── .air.toml
├── .env
├── .env.example
├── data/
└── tmp/
```

Download the Go dependencies from the repository root:

```bash
go mod download
```

Create the development environment file:

```bash
cp devtools/.env.example devtools/.env
```

Add the development configuration to `devtools/.env`, then enter the development directory:

```bash
cd devtools
```

Start the application with Air:

```bash
air
```

Air reads `devtools/.air.toml`, loads `devtools/.env`, watches the Go source files, recompiles the application, and restarts it after source changes. The temporary development executable is stored under `devtools/tmp`.

### Development without Air

The application can also be run directly with Go. From the `devtools` directory, load the development environment and start the application:

```bash
set -a
source .env
set +a
go run ../cmd/bot
```

Running from `devtools` keeps the relative database and log paths under `devtools/data`.

Without Air, stop the application with `Ctrl+C` and run the command again after changing the source code.

Run the tests from the repository root:

```bash
go test ./...
```

## Production

### Compile the application

Run the tests from the repository root:

```bash
go test ./...
```

Compile the production executable:

```bash
CGO_ENABLED=0 go build \
  -trimpath \
  -ldflags="-s -w" \
  -o group-subscription-bot \
  ./cmd/bot
```

This creates the executable:

```text
group-subscription-bot
```

### Production directory

The production directory must contain:

```text
group-subscription-bot/
├── group-subscription-bot
├── .env
└── data/
    └── bot.db
```

Place the compiled executable and production `.env` in this directory. Place the populated SQLite database at the location configured by `DATABASE_PATH`.

The executable, `.env`, and SQLite database are separate files. Compiling the application does not include the configuration or database inside the executable.

### Run the compiled application manually

Enter the production directory, load `.env`, and start the executable:

```bash
cd <production-directory>
set -a
source .env
set +a
./group-subscription-bot
```

### Run with systemd

Create `/etc/systemd/system/group-subscription-bot.service` and replace `<USER>`, `<GROUP>`, and `<APP_DIR>` with the production values:

```ini
[Unit]
Description=Group Subscription Telegram Bot
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=<USER>
Group=<GROUP>
WorkingDirectory=<APP_DIR>
EnvironmentFile=<APP_DIR>/.env
ExecStart=<APP_DIR>/group-subscription-bot
Restart=always
RestartSec=5
KillSignal=SIGINT
TimeoutStopSec=20
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

Load systemd and start the application:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now group-subscription-bot.service
```

Check the service status:

```bash
systemctl status group-subscription-bot.service
```

Follow the application logs:

```bash
journalctl -u group-subscription-bot.service -f
```

Restart the service after installing a newly compiled executable:

```bash
sudo systemctl restart group-subscription-bot.service
```
