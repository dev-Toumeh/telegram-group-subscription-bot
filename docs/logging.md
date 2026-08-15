# Logging

Configure logging in the instance `.env`:

```env
APP_ENV=development
LOG_LEVEL=info
LOG_FORMAT=text
```

`LOG_LEVEL` accepts `debug`, `info`, `warn`, or `error`. Use `debug` only while
diagnosing a problem; it also enables verbose Telegram and payment diagnostics.

`LOG_FORMAT` accepts `text` or `json`. Development normally uses `text`.
Production defaults to `json` when `LOG_FORMAT` is empty and
`APP_ENV=production`.

The bot writes logs only to standard output. The process manager is responsible
for capturing that output in the instance `logs/application.log` file.

Errors include an event, component, reason, and source location. Process panics
are recovered and logged before exit. Full panic stacks are included only at
the `debug` level.

The logger redacts the bot token, Bot Configuration API token, Binance keys,
and Telegram Wallet API key. Do not add credentials to log messages.
