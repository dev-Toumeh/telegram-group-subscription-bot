# Development

The repository builds two programs from the same code: the real bot in
`./cmd/bot` and the demo in `./cmd/demo`.

```text
.
├── .env                  # Real bot settings
├── .env.demo             # Demo bot settings
├── env.example
├── env.demo.example
└── devtools/
    ├── .air.toml         # Real bot
    ├── .air.demo.toml    # Demo bot
    └── tmp/
```

Install [Air](https://github.com/air-verse/air) to rebuild and restart a program
whenever its source changes, then start it from the repository root:

```bash
go install github.com/air-verse/air@latest
air -c ./devtools/.air.toml       # real bot
air -c ./devtools/.air.demo.toml  # demo bot
```

Run the tests:

```bash
go test ./...
```

See also [logging](logging.md) and [payment tutorial videos](payment-videos.md).
