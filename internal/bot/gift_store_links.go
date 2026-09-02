package bot

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"wiki-subscription/internal/text"
)

const maxGiftStoreLinks = 8

type giftStoreLink struct {
	Label string
	URL   string
}

func isGiftStoreLinksKey(key string) bool {
	if _, ok := giftStoreLinkAddSlug(key); ok {
		return true
	}
	return key == "plan_1m_gift_store_link" || key == "plan_3m_gift_store_link" || key == "plan_6m_gift_store_link"
}

func giftStoreLinkAddKey(slug string) string {
	return planSettingKey(slug, "gift_store_link_add")
}

func giftStoreLinkAddSlug(key string) (string, bool) {
	for _, slug := range []string{"1m", "3m", "6m"} {
		if key == giftStoreLinkAddKey(slug) {
			return slug, true
		}
	}
	return "", false
}

func isGiftStoreLinkPlan(slug string) bool {
	return slug == "1m" || slug == "3m" || slug == "6m"
}

func (a *App) giftStoreLinks(slug string) []giftStoreLink {
	stores, _ := parseGiftStoreLinks(a.planGiftStoreLink(slug))
	return stores
}

func (a *App) giftStoreLinksManagementText(lang, slug string) string {
	links := giftStoreLinksForDisplay(a.planGiftStoreLink(slug))
	if links == "" {
		links = "-"
	}
	return text.Message(lang, text.MessageManageGiftStoreLinks, planLabel(lang, slug), links)
}

func (a *App) addGiftStoreLink(ctx context.Context, slug, value string) error {
	added, err := parseGiftStoreLinks(value)
	if err != nil || len(added) != 1 {
		return fmt.Errorf("one valid store link is required")
	}
	stores := append(a.giftStoreLinks(slug), added[0])
	serialized := serializeGiftStoreLinks(stores)
	if _, err := parseGiftStoreLinks(serialized); err != nil {
		return err
	}
	return a.setSubscriptionOption(ctx, planSettingKey(slug, "gift_store_link"), serialized)
}

func (a *App) deleteGiftStoreLink(ctx context.Context, slug string, index int) ([]giftStoreLink, error) {
	if !isGiftStoreLinkPlan(slug) {
		return nil, fmt.Errorf("invalid subscription plan")
	}
	stores := a.giftStoreLinks(slug)
	if index < 0 || index >= len(stores) {
		return nil, fmt.Errorf("invalid store link index")
	}
	stores = append(stores[:index], stores[index+1:]...)
	if err := a.setSubscriptionOption(ctx, planSettingKey(slug, "gift_store_link"), serializeGiftStoreLinks(stores)); err != nil {
		return nil, err
	}
	return stores, nil
}

func serializeGiftStoreLinks(stores []giftStoreLink) string {
	lines := make([]string, 0, len(stores))
	for _, store := range stores {
		if store.Label == "" {
			lines = append(lines, store.URL)
		} else {
			lines = append(lines, store.Label+" | "+store.URL)
		}
	}
	return strings.Join(lines, "\n")
}

func giftStoreLinksForDisplay(value string) string {
	stores, err := parseGiftStoreLinks(value)
	if err != nil {
		return ""
	}
	lines := make([]string, 0, len(stores))
	for _, store := range stores {
		if store.Label == "" {
			lines = append(lines, store.URL)
		} else {
			lines = append(lines, store.Label+": "+store.URL)
		}
	}
	return strings.Join(lines, "\n")
}

func parseGiftStoreLinks(value string) ([]giftStoreLink, error) {
	lines := strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n")
	stores := make([]giftStoreLink, 0, len(lines))
	seen := make(map[string]bool)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		label := ""
		link := line
		if before, after, found := strings.Cut(line, "|"); found {
			label = strings.TrimSpace(before)
			link = strings.TrimSpace(after)
			if label == "" || len([]rune(label)) > 48 {
				return nil, fmt.Errorf("store name must contain 1 to 48 characters")
			}
		}
		parsed, err := url.ParseRequestURI(link)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
			return nil, fmt.Errorf("invalid store link: %s", link)
		}
		if seen[link] {
			return nil, fmt.Errorf("duplicate store link: %s", link)
		}
		seen[link] = true
		stores = append(stores, giftStoreLink{Label: label, URL: link})
		if len(stores) > maxGiftStoreLinks {
			return nil, fmt.Errorf("a maximum of %d store links is allowed", maxGiftStoreLinks)
		}
	}
	if len(stores) == 0 {
		return nil, fmt.Errorf("at least one store link is required")
	}
	return stores, nil
}
