# Running the bot as part of telegram-bot-suite

You only need this page if you run the bot together with the bot management
platform. To run the bot on its own, follow the [README](../README.md).

## Workspace layout

Source code and runtime files are kept separate:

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

## Settings

The platform gives each managed bot these values in its `.env`:

| Setting | Purpose |
|---|---|
| `BOT_CONFIG_API_URL` | Address of the platform's configuration API |
| `BOT_CONFIG_API_TOKEN` | Token of this bot for that API |
| `BOT_PLATFORM_BASE_URL` | Public platform address, used as a fallback for credential links |

Leave them empty when you run the bot on its own.

## Managed payment credentials

Managed instances fetch assigned Gift Card and Telegram Wallet credentials from
the platform's localhost configuration API using `BOT_CONFIG_API_URL` and
`BOT_CONFIG_API_TOKEN`. Complete local payment credentials remain supported as
a manual fallback when the API or an assignment is unavailable. A successful
API credential takes precedence over its local equivalent.

The API also supplies the public credential-management links. Set
`BOT_PLATFORM_BASE_URL` as a fallback for those links when the API cannot be
reached.

## Releases

Build versioned releases from `sources/main`:

```bash
./scripts/build-releases.sh             # real bot, into releases/
./scripts/build-releases.sh --app demo  # demo bot, into demo/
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
