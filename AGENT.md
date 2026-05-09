# Project Notes

## Goal

Build a Go-based Telegram subscription bot from scratch.

The bot should:
- manage paid access to a private Telegram channel or group
- grant access after payment is confirmed
- keep access active for 30 days
- remove the user automatically when the subscription expires

## What We Decided

- The extracted `LibreBot` binary is not needed for this project.
- The binary appears to be a packaged native Linux executable, likely wrapping another app stack, and is not useful for direct reuse here.
- The correct approach is a fresh Go implementation, not modifying or converting that binary.
- We can continue work from a different clean folder if desired.

## Payment Context

- The user already has a Binance-based payment flow that works operationally.
- The main unresolved question is how the bot will map a Telegram user to a successful payment.
- Two possible approaches were identified:
  - automatic verification, if the current Binance flow exposes a reliable machine-readable payment reference per user
  - manual approval, where the user pays first and an admin approves access in the bot

- For a first version, manual approval plus automatic expiry handling is the simplest reliable implementation.

## Telegram Access Model

- The bot will not directly force-add users to a private channel in the usual flow.
- After payment approval, the bot should send the user a private invite link, or approve a join request if that mode is used.
- The bot must be an admin in the private channel/group with permission to:
  - create invite links or approve join requests
  - remove or ban users

- On expiry, the bot should remove the user from the private channel/group.
- A common pattern is to ban and immediately unban the expired user so they can rejoin later only with a fresh valid subscription.

## Minimal First Version

Recommended initial scope:
- `/start`
- `/subscribe`
- `/status`
- admin approval command
- subscription storage in SQLite
- expiration timestamp per user
- scheduled expiry checker
- automatic removal of expired users

## Suggested Data Model

Tables or equivalents:
- `users`: telegram user id, username, names, timestamps
- `subscriptions`: user id, status, starts at, expires at
- `payments`: user id, amount, payment reference, status, paid at, notes

## Tech Direction

Suggested Go stack:
- Go
- Telegram Bot API client library
- SQLite for first version
- background job or ticker for expiry checks

## Open Questions

These still need to be confirmed before implementation:
- is the paid destination a private channel or a private group
- should access be granted via invite link or join-request approval
- is payment approval manual for v1, or can the existing Binance flow be verified automatically
- should the bot manage one chat target or more than one

## Next Step

Create a new Go project for the Telegram subscription bot in a clean folder and implement the minimal first version around the existing payment flow.
