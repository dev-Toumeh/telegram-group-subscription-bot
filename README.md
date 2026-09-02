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

The demo branch builds `./cmd/demo` as `group-subscription-bot-demo` under the
top-level `demo/` runtime directory. An `update` increments the patch version,
while an `upgrade` increments the minor version. The displayed default path is
calculated from the checkout location, not hardcoded. A standalone clone uses
the ignored `.runtime/` directory unless another path is entered.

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

The demo uses one root `.env` file. Create it from the tracked template:

```bash
cp env.example .env
```

Set the Telegram bot token, owner ID, and private demo channel ID. Demo session
paths, lifetime, and simulated plan prices have usable defaults in the template.
`GOOGLE_APPLICATION_CREDENTIALS`, when configured, must contain an absolute path.


## Development

The demo runtime loads `.env`; Air configuration remains under `devtools`:

```text
├── .env
├── env.example
├── devtools/
│   └── .air.toml
└── tmp/
```

Download the Go dependencies from the repository root:

```bash
go mod download
```

Create and configure the environment file:

```bash
cp env.example .env
```

Start Air from the repository root:

```bash
air -c devtools/.air.toml
```

Air watches the Go source files, rebuilds `./cmd/demo`, and restarts the demo runtime. The temporary executable is stored at `tmp/group-subscription-bot-demo`.

### Development without Air

The application can also be run directly from the repository root:

```bash
go run ./cmd/demo
```

Without Air, stop the application with `Ctrl+C` and run the command again after changing the source code.

Run the tests from the repository root:

```bash
go test ./...
```

## Demo deployment

Use `./scripts/build-releases.sh` for versioned deployments. To compile the
demo executable directly:

```bash
CGO_ENABLED=0 go build \
  -buildvcs=false \
  -trimpath \
  -ldflags="-s -w" \
  -o group-subscription-bot-demo \
  ./cmd/demo
```

Deploy `group-subscription-bot-demo` together with one `.env` file created from
`env.example`. Runtime databases and temporary session databases are created
under the configured `data` paths and are not embedded in the executable.
