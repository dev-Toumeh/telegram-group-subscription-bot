package payment

import (
	"context"

	"wiki-subscription/internal/db"
)

var seededBlockedCodes = []db.PaymentCodeCache{
	{Code: "1234567890123456", CodeType: "verification", Status: "example", ErrorText: "example verification code"},
	{Code: "0033000118882638", CodeType: "verification", Status: "example", Token: "USDC", Amount: "10", ErrorText: "test verification code"},
	{Code: "A1B2C3D4E5F6G7H8", CodeType: "gift_code", Status: "example", ErrorText: "example gift code"},
	{Code: "A1BC23D4EFG78H56", CodeType: "gift_code", Status: "example", ErrorText: "public documentation example gift code"},
	{Code: "ABCDEGHIGKLMNOB", CodeType: "gift_code", Status: "example", ErrorText: "example gift code"},
	{Code: "ABCDEFGHIGKLMNOB", CodeType: "gift_code", Status: "example", ErrorText: "example gift code"},
}

func SeedBlockedCodes(ctx context.Context, database *db.DB) error {
	for _, code := range seededBlockedCodes {
		if err := database.SavePaymentCodeCache(ctx, code); err != nil {
			return err
		}
	}
	return nil
}
