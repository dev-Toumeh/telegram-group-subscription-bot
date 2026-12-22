# Group Subscription Telegram Bot

Telegram bot for managing paid group subscriptions, payment verification, invite links, translations, and administrative settings.

## Requirements

### Software

- Go 1.27.5 or newer (Go 1.21+ downloads it automatically)
```bash
go version
```
- Git
- Air for development
```bash
go install github.com/air-verse/air@latest
```
### Telegram Bot

The application requires:
- A Telegram bot token from BotFather
- The Telegram user ID of the bot owner
- The private channel ID

### Google Cloud Translation (optional)

The bot works without Google Cloud Translation. Its built-in texts and buttons
are already available in English, German, Arabic, Spanish, and French, and each
user sees them in their Telegram language. Users can change it in the bot's
settings; other languages fall back to English.

Add Google Cloud Translation to do the same for the descriptions you write
yourself in the administration menu: the bot translates them into all five
languages and shows each user the matching one. Without it, or if a translation
request fails, every user sees the description as you wrote it.

To enable it, you need:

- A Google Cloud project with the Cloud Translation API enabled
- A service account with translation access
- Its downloaded JSON credential file

Then set `GOOGLE_CLOUD_PROJECT` to the project ID and
`GOOGLE_APPLICATION_CREDENTIALS` to the absolute path of the credential file.

### Managed payment credentials

Managed instances fetch assigned Gift Card and Telegram Wallet credentials from
the platform's localhost configuration API using `BOT_CONFIG_API_URL` and
`BOT_CONFIG_API_TOKEN`. Complete local payment credentials remain supported as
a manual fallback when the API or an assignment is unavailable. A successful
API credential takes precedence over its local equivalent.

The API also supplies the public credential-management links. Set
`BOT_PLATFORM_BASE_URL` as a fallback for those links when the API cannot be
reached.


## Workspace layout
The source worktrees and runtime files are kept separate:

```text
 telegram-bot-suite/   
   ├── bot-management-platform
   └── bots/  
        ├── group-subscription-bot/
        │   ├── sources/
        │   │   └── main/       # Source of the real bot and the demo
        │   ├── demo/           # Compiled demo runtime
        │   ├── instances/      # Deployed development/customer instances
        │   └── releases/       # Immutable production release binaries
        │       ├── v-1.0.0/
        │       ├── v-1.0.1/
        │       └── latest -> v-1.0.1
        ├── bot-2/
        ├── bot-3/
        ├── ....
```

### Build a release

Run the release script from the source worktree:

```bash
./scripts/build-releases.sh
```

### Environment configuration
Use [`env.example`](env.example) as the template and place it in the root directory.
Create the development environment file:

```bash
cp env.example .env
```

### Demo bot

The repository builds two programs from the same code:

| Program | Start | Settings |
|---|---|---|
| Real bot | `./cmd/bot` | `.env` |
| Demo bot | `./cmd/demo` | `.env.demo` |

The demo gives every user a temporary session with simulated payments and admin
access. Nothing in `.env` can turn the real bot into a demo.

```bash
cp env.demo.example .env.demo
go run ./cmd/demo                      # or: air -c devtools/.air.demo.toml
./scripts/build-releases.sh --app demo # build a demo release
```

Use a separate bot token and channel for the demo, because it removes its users
from the channel when their session ends. The demo reads only `.env.demo` and
the process environment, never `.env`. Its owner can edit the content of new
sessions with `/superadmin`.

## Development
Development uses the settings files in the repository root and the Air
configurations under `devtools`:

```text
sources/main/
├── .env                  # Real bot settings
├── .env.demo             # Demo bot settings
├── env.example
├── env.demo.example
└── devtools/
    ├── .air.toml         # Real bot
    ├── .air.demo.toml    # Demo bot
    └── tmp/
```

Add the development configuration to the root `.env`, then start Air from
the repository root:

```bash
air -c ./devtools/.air.toml
```

Air reads `devtools/.air.toml`, watches the Go source files, recompiles the
application, and restarts it after source changes. The application loads the
root `.env` using `godotenv`. The temporary development executable is stored
under `devtools/tmp`.

### Development without Air

The application can also be run directly from `sources/main`:

```bash
go run ./cmd/bot
```

Run the tests from the repository root:

```bash
go test ./...
```

### Logging

The bot uses structured logging for startup, shutdown, Telegram operations,
payments, subscriptions, and recovered process failures. See
[`docs/logging.md`](docs/logging.md).

## Production

### Compile the application using the build-releases.sh:

Run the script from `sources/main`:

```bash
./scripts/build-releases.sh
```

The script builds the real bot by default, displays the default `releases/`
path, and allows another path to be entered. The first build creates `v-1.0.0`.
For later builds, choose `update` to increment the patch version or `upgrade`
to increment the minor version.

Before creating a release, the script runs the complete test suite. A
successful build produces:

```text
releases/
├── v-1.0.0/
│   ├── group-subscription-bot
│   └── RELEASE
└── latest -> v-1.0.0
```

The `latest` symbolic link is changed only after a successful build. Runtime
files such as `.env`, databases, and logs are not copied into a release.

### Compile the application manually

Run the tests from the repository root:

```bash
go test ./...
```

Compile the production executable:

```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o group-subscription-bot ./cmd/bot
```

This creates the executable:

```text
group-subscription-bot
```

### Production directory
try to follow the directory structure in the Workspace layout
the directory /data and the database.db will be created if they don't exist

```text
group-subscription-bot/
├── group-subscription-bot
├── .env
├── data/
│   └── database.db
└── logs/
	└── application.log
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
StandardOutput=append:<APP_DIR>/logs/application.log
StandardError=append:<APP_DIR>/logs/application.log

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
tail -f <APP_DIR>/logs/application.log
```

Restart the service after installing a newly compiled executable:

```bash
sudo systemctl restart group-subscription-bot.service
```

### Run the demo with systemd

Install the demo in its own directory, with its own bot token and channel. Use
the same service file under the name `group-subscription-bot-demo.service`, with
these lines changed:

```ini
Description=Group Subscription Telegram Bot Demo
EnvironmentFile=<APP_DIR>/.env.demo
ExecStart=<APP_DIR>/group-subscription-bot-demo
```

To compile the demo manually:

```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o group-subscription-bot-demo ./cmd/demo
```
