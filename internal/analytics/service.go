package analytics

import (
	"context"
	"strings"

	"wiki-subscription/internal/db"
	"wiki-subscription/internal/text"
)

type Service struct {
	db *db.DB
}

func (s *Service) SubscriptionOverview(ctx context.Context, lang string) (string, error) {
	active, expired, err := s.db.SubscriptionStats(ctx)
	if err != nil {
		return "", err
	}
	return text.Message(lang, text.MessageStatusOverview, active, expired), nil
}

func (s *Service) RevenueOverview(ctx context.Context, lang string) (string, error) {
	summary, err := s.db.RevenueStats(ctx)
	if err != nil {
		return "", err
	}
	return text.Message(lang, text.MessageRevenueOverview, summary.DollarTotal, summary.StarsTotal, summary.StarsDollarEquivalent, summary.PaymentCount), nil
}

func (s *Service) PurchasesOverview(ctx context.Context, lang string) (string, error) {
	rows, err := s.db.RecentPurchases(ctx, 20)
	if err != nil {
		return "", err
	}
	joined := "-"
	if len(rows) > 0 {
		joined = strings.Join(rows, "\n")
	}
	return text.Message(lang, text.MessagePurchasesOverview, joined), nil
}

func NewService(database *db.DB) *Service {
	return &Service{db: database}
}

func (s *Service) VisitsReport(ctx context.Context, lang string) (string, error) {
	total, unique, err := s.db.VisitStats(ctx)
	if err != nil {
		return "", err
	}

	users, err := s.db.StartedUsers(ctx, 20)
	if err != nil {
		return "", err
	}

	report := text.Message(lang, text.MessageVisitsTitle, total, unique)
	if len(users) == 0 {
		return report, nil
	}

	return report + "\n\n" + strings.Join(users, "\n"), nil
}
