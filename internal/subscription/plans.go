package subscription

import "sync"

type Plan struct {
	Slug        string
	Duration    string
	Months      int
	AmountUSDC  string
	AmountTON   string
	AmountUSDT  string
	AmountStars string
}

type Catalog struct {
	mu    sync.RWMutex
	plans map[string]Plan
}

func NewCatalog(oneMonth, threeMonths, sixMonths string) *Catalog {
	return NewCatalogWithTON(oneMonth, threeMonths, sixMonths, "", "", "")
}

func NewCatalogWithTON(oneMonth, threeMonths, sixMonths, oneMonthTON, threeMonthsTON, sixMonthsTON string) *Catalog {
	return NewCatalogWithPayments(oneMonth, threeMonths, sixMonths, oneMonthTON, threeMonthsTON, sixMonthsTON, "", "", "")
}

func NewCatalogWithPayments(oneMonth, threeMonths, sixMonths, oneMonthTON, threeMonthsTON, sixMonthsTON, oneMonthStars, threeMonthsStars, sixMonthsStars string) *Catalog {
	return NewCatalogWithAllPayments(oneMonth, threeMonths, sixMonths, oneMonthTON, threeMonthsTON, sixMonthsTON, "", "", "", oneMonthStars, threeMonthsStars, sixMonthsStars)
}

func NewCatalogWithAllPayments(oneMonth, threeMonths, sixMonths, oneMonthTON, threeMonthsTON, sixMonthsTON, oneMonthUSDT, threeMonthsUSDT, sixMonthsUSDT, oneMonthStars, threeMonthsStars, sixMonthsStars string) *Catalog {
	return &Catalog{
		plans: map[string]Plan{
			"1m": {Slug: "1m", Duration: "1_month", Months: 1, AmountUSDC: oneMonth, AmountTON: oneMonthTON, AmountUSDT: oneMonthUSDT, AmountStars: oneMonthStars},
			"3m": {Slug: "3m", Duration: "3_months", Months: 3, AmountUSDC: threeMonths, AmountTON: threeMonthsTON, AmountUSDT: threeMonthsUSDT, AmountStars: threeMonthsStars},
			"6m": {Slug: "6m", Duration: "6_months", Months: 6, AmountUSDC: sixMonths, AmountTON: sixMonthsTON, AmountUSDT: sixMonthsUSDT, AmountStars: sixMonthsStars},
		},
	}
}

func (c *Catalog) SetUSDTAmount(slug, amountUSDT string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	plan, ok := c.plans[slug]
	if !ok {
		return false
	}
	plan.AmountUSDT = amountUSDT
	c.plans[slug] = plan
	return true
}

func (c *Catalog) Get(slug string) (Plan, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	plan, ok := c.plans[slug]
	return plan, ok
}

func (c *Catalog) SetAmount(slug, amountUSDC string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	plan, ok := c.plans[slug]
	if !ok {
		return false
	}
	plan.AmountUSDC = amountUSDC
	c.plans[slug] = plan
	return true
}

func (c *Catalog) SetTONAmount(slug, amountTON string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	plan, ok := c.plans[slug]
	if !ok {
		return false
	}
	plan.AmountTON = amountTON
	c.plans[slug] = plan
	return true
}

func (c *Catalog) SetStarsAmount(slug, amountStars string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	plan, ok := c.plans[slug]
	if !ok {
		return false
	}
	plan.AmountStars = amountStars
	c.plans[slug] = plan
	return true
}
