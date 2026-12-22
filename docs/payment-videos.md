# Payment tutorial videos

Gift Card and USDT tutorials are optional shared assets. Both production bots
and both demos read them from the directory set in `PAYMENT_VIDEOS_DIR` in
`.env`. When it is empty, the bot searches the parent directories of its
executable and working directory for `dependencies/payment-videos`.

Use these filenames:

```text
gift-card-en.mp4  gift-card-ar.mp4  gift-card-de.mp4  gift-card-es.mp4  gift-card-fr.mp4
usdt-en.mp4       usdt-ar.mp4       usdt-de.mp4       usdt-es.mp4       usdt-fr.mp4
```

The bot checks the directory when a payment page opens. A missing requested
language falls back to English. If neither file is usable, the existing text
and buttons are displayed and the failure is logged. Adding or replacing a
file takes effect without rebuilding or restarting instances. The first use
with each production bot token uploads the file to Telegram and caches its
file ID in that instance's SQLite settings; demos share an in-process cache.

These files are deployment dependencies, not release artifacts. They cannot
be replaced through bot administration.
