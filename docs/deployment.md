# Running the bot on a server

These steps keep the bot running on a Linux server with systemd.

## Build and install

```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o group-subscription-bot ./cmd/bot
```

Copy the program and your `.env` into a directory on the server and create a
`logs` directory next to them. The bot creates `data` itself:

```text
group-subscription-bot/
├── group-subscription-bot
├── .env
├── data/
│   └── database.db
└── logs/
    └── application.log
```

Back up `data/database.db` regularly. It holds your customers, payments, and
settings.

## Run with systemd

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

## Run the demo with systemd

Install the demo in its own directory, with its own bot token and channel. Use
the same service file under the name `group-subscription-bot-demo.service`, with
these lines changed:

```ini
Description=Group Subscription Telegram Bot Demo
EnvironmentFile=<APP_DIR>/.env.demo
ExecStart=<APP_DIR>/group-subscription-bot-demo
```

To compile the demo:

```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o group-subscription-bot-demo ./cmd/demo
```
