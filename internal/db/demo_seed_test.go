package db

import (
	"context"
	"path/filepath"
	"testing"
)

func TestSeedDemoDataPopulatesDashboardsAndIsIdempotent(t *testing.T) {
	ctx := context.Background()
	database, err := Open(filepath.Join(t.TempDir(), "demo.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	for run := 0; run < 2; run++ {
		if err := database.SeedDemoData(ctx); err != nil {
			t.Fatal(err)
		}
	}
	totalStarts, uniqueUsers, err := database.VisitStats(ctx)
	if err != nil || totalStarts != 21 || uniqueUsers != 8 {
		t.Fatalf("visits = (%d, %d), err=%v", totalStarts, uniqueUsers, err)
	}
	active, expired, err := database.SubscriptionStats(ctx)
	if err != nil || active != 5 || expired != 3 {
		t.Fatalf("subscriptions = (%d, %d), err=%v", active, expired, err)
	}
	revenue, err := database.RevenueStats(ctx)
	if err != nil || revenue.DollarTotal != "310.00" || revenue.StarsTotal != 5000 || revenue.StarsDollarEquivalent != "65.00" || revenue.PaymentCount != 12 {
		t.Fatalf("revenue = %+v, err=%v", revenue, err)
	}
	purchases, err := database.RecentPurchases(ctx, 20)
	if err != nil || len(purchases) != 12 {
		t.Fatalf("purchases = %d, err=%v", len(purchases), err)
	}
}
