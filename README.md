# Group Subscription Telegram Bot

Sell access to your private Telegram channel. Customers choose a plan and pay in
the chat, and the bot lets them in. When their subscription ends, it removes
them again.

<p align="center">Click a picture to watch the video:</p>

<p align="center">
  <a href="docs/videos/create-your-bot.mp4"><img src="docs/videos/create-your-bot.jpg" width="32%" alt="Watch: Create your bot (4:47)"></a>
  <a href="docs/videos/how-it-works.mp4"><img src="docs/videos/how-it-works.jpg" width="32%" alt="Watch: How it works (3:05)"></a>
  <a href="docs/videos/admin-menu.mp4"><img src="docs/videos/admin-menu.jpg" width="32%" alt="Watch: Admin menu (3:38)"></a>
  <br>
  <a href="docs/videos/pay-with-stars.mp4"><img src="docs/videos/pay-with-stars.jpg" width="32%" alt="Watch: Pay with Stars (1:00)"></a>
  <a href="docs/videos/pay-with-gift-cards.mp4"><img src="docs/videos/pay-with-gift-cards.jpg" width="32%" alt="Watch: Pay with gift cards (1:36)"></a>
  <a href="docs/videos/pay-with-usdt.mp4"><img src="docs/videos/pay-with-usdt.jpg" width="32%" alt="Watch: Pay with USDT (6:03)"></a>
</p>

## What it does

- Offers subscriptions for 1, 3, or 6 months at prices you set
- Accepts Telegram Stars, USDT on the TON network, and Binance gift cards
- Gives each customer a personal invite link that nobody else can use
- Adds early renewals to the remaining time
- Shows your customers, revenue, and purchases in an admin menu inside Telegram
- Speaks English, German, Arabic, Spanish, and French

## Get started

### 1. Prepare Telegram

1. Create a bot with [@BotFather](https://t.me/BotFather) and copy its token.
2. Create a private channel, or use the one you have.
3. Add the bot to the channel as an administrator, and allow it to invite users
   and to ban users.
4. Find your own Telegram user ID and the ID of the channel. The channel ID
   starts with `-100`.

### 2. Download the bot

You need [Git](https://git-scm.com) and [Go](https://go.dev/dl/) 1.21 or newer.
Go downloads the exact version it needs by itself.

```bash
git clone https://github.com/dev-Toumeh/telegram-group-subscription-bot.git
cd telegram-group-subscription-bot
cp env.example .env
```

### 3. Fill in the settings

Open `.env` and set these three values:

| Setting | What to enter |
|---|---|
| `BOT_TOKEN` | The token from BotFather |
| `PRIVATE_CHANNEL_ID` | The ID of your private channel |
| `OWNER_ID` | Your own Telegram user ID, which makes you the admin |

Keep `.env` private, because anyone who has the token controls your bot.

### 4. Start it

```bash
go run ./cmd/bot
```

The bot works as long as this program is running. To keep it running all the
time, see [Running the bot on a server](docs/deployment.md).

### 5. Set your prices and texts

Send `/admin` to your bot in Telegram:

- **Update Subscription Options:** set the price of each plan.
- **Update Landing Page:** add your own description and promotional video.
- **Manual Sale Links:** create an invite link for someone who paid you directly.

Send `/user` to see the bot as your customers do.

## Payment methods

Telegram Stars work without any extra accounts. For the other methods, add their
credentials to `.env` and restart the bot:

| Method | Settings |
|---|---|
| Telegram Stars | None |
| USDT on TON | `TON_RECEIVE_ADDRESS` (your wallet address) and `TON_API_KEY` (from [toncenter.com](https://toncenter.com)) |
| Binance gift cards | `BINANCE_API_KEY` and `BINANCE_API_SECRET` |

Customers always see Telegram Stars, so set a Stars price for every plan. USDT and
gift cards appear once their credentials are set. Give those a price too.

## Google Cloud Translation (optional)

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

## Try the demo

The demo lets people test the whole process without paying. Everyone gets a
temporary session with simulated payments and access to the admin menu.

```bash
cp env.demo.example .env.demo
go run ./cmd/demo
```

Give it its own bot and its own channel in `.env.demo`, because it removes its
users from the channel when their session ends.

## More information

- [Running the bot on a server](docs/deployment.md)
- [Payment tutorial videos](docs/payment-videos.md)
- [Logging](docs/logging.md)
- [Development](docs/development.md)

## License

[MIT](LICENSE)
