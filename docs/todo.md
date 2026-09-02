# TODO

## Support partial USDT payments

- Detect USDT transfers below the required order amount when the receiving address, token, and payment comment match.
- Store every processed transaction hash and received amount so repeated checks cannot count a transfer twice.
- Accumulate multiple matching transfers for the pending order.
- Tell the user how much was received and how much remains.
- Generate a new Telegram Wallet transfer link for the remaining amount using the same payment comment.
- Confirm the subscription when the accumulated amount reaches or exceeds the required amount.
- Preserve the existing handling for overpayments; extra funds are not automatically refunded or credited.
- Add tests for one partial transfer, multiple partial transfers, duplicate transactions, exact completion, overpayment, expired orders, and concurrent payment checks.
