# Telegram Subscription Bot

Production and demo are separate binaries and databases. Copy the matching
`.env.*.example` file to `.env.production` or `.env.demo`, then set its values.

## Build

```bash
make build-prod
make build-demo
```

## Demo deployment

Copy `bot-demo` and `.env.demo` to the host. Set the absolute server paths for
`DEMO_TEMPLATE_DB_PATH` and `DEMO_SESSIONS_DIR` in `.env.demo`. The bot creates
the empty demo template database automatically on its first start.

The demo bot needs its own bot token and its own private channel. Make it a
channel admin with permission to create invite links and ban members.

Every user receives an isolated SQLite session. A fake Gift Card or Telegram
Stars confirmation grants a one-use link to the demo channel. After
`DEMO_SESSION_TTL` (five minutes by default), the link is revoked, the user is
removed from the demo channel, and the session database is deleted.

TON is development-only. It is hidden unless `DEV_ENABLE_TON=true`, and it
must remain false in production and demo configuration.
