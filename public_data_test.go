package okx

import (
	"strconv"
	"testing"
	"time"
)

// TestPublicData exercises every /api/v5/public/* market-reference endpoint
// implemented in public_data.go against the live OKX REST API. For each endpoint
// it (a) calls the typed Service to prove the request works and deserializes,
// then (b) re-fetches the raw "data" array and asserts the struct covers every
// real JSON key.
func TestPublicData(t *testing.T) {
	c := testPublicClient()
	cx := ctx(t)

	// instruments (SPOT)
	{
		params := map[string]string{"instType": string(InstTypeSpot)}
		resp, err := c.NewGetInstrumentsService(InstTypeSpot).Do(cx)
		if err != nil {
			t.Fatalf("instruments: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/instruments", params, false)
		assertCovers(t, "instruments", raw, resp)
	}

	// instruments (EVENTS) — exercises the event-contract settlement fields
	// (method/capStrike/hitDir). EVENTS requires a seriesId; tolerate 50014
	// (seriesId omitted) and 51001 (no event contracts listed) when none is
	// available in this environment.
	{
		params := map[string]string{"instType": string(InstTypeEvents)}
		resp, err := c.NewGetInstrumentsService(InstTypeEvents).Do(cx)
		if err != nil && !tolerable(t, "instruments EVENTS", err, "50014", "51001") {
			t.Fatalf("instruments EVENTS: %v", err)
		} else if err == nil && len(resp) > 0 {
			raw := fetchRawGet(t, c, cx, "/api/v5/public/instruments", params, false)
			assertCovers(t, "instruments EVENTS", raw, resp)
		}
	}

	// estimated-price — fetch a live FUTURES instId, tolerate 51001 (not yet
	// within the estimation window / not found).
	{
		futs, err := c.NewGetInstrumentsService(InstTypeFutures).Do(cx)
		if err != nil {
			t.Fatalf("instruments FUTURES for estimated-price: %v", err)
		}
		if len(futs) == 0 {
			t.Fatal("estimated-price: no FUTURES instruments available")
		}
		instId := futs[0].InstrumentID
		params := map[string]string{"instId": instId}
		resp, err := c.NewGetEstimatedPriceService(instId).Do(cx)
		if err != nil && !tolerable(t, "estimated-price", err, "51001") {
			t.Fatalf("estimated-price: %v", err)
		} else if err == nil {
			raw := fetchRawGet(t, c, cx, "/api/v5/public/estimated-price", params, false)
			assertCovers(t, "estimated-price", raw, resp)
		}
	}

	// delivery-exercise-history (FUTURES, uly=BTC-USD)
	{
		params := map[string]string{"instType": string(InstTypeFutures), "uly": "BTC-USD"}
		resp, err := c.NewGetDeliveryExerciseHistoryService(InstTypeFutures).SetUly("BTC-USD").Do(cx)
		if err != nil {
			t.Fatalf("delivery-exercise-history: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/delivery-exercise-history", params, false)
		assertCovers(t, "delivery-exercise-history", raw, resp)
	}

	// settlement-history (FUTURES, instFamily=BTC-USD)
	{
		params := map[string]string{"instType": string(InstTypeFutures), "instFamily": "BTC-USD"}
		resp, err := c.NewGetSettlementHistoryService(InstTypeFutures, "BTC-USD").Do(cx)
		if err != nil {
			t.Fatalf("settlement-history: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/settlement-history", params, false)
		assertCovers(t, "settlement-history", raw, resp)
	}

	// funding-rate (SWAP)
	{
		params := map[string]string{"instId": "BTC-USDT-SWAP"}
		resp, err := c.NewGetFundingRateService("BTC-USDT-SWAP").Do(cx)
		if err != nil {
			t.Fatalf("funding-rate: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/funding-rate", params, false)
		assertCovers(t, "funding-rate", raw, resp)
	}

	// funding-rate-history (SWAP)
	{
		params := map[string]string{"instId": "BTC-USDT-SWAP"}
		resp, err := c.NewGetFundingRateHistoryService("BTC-USDT-SWAP").Do(cx)
		if err != nil {
			t.Fatalf("funding-rate-history: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/funding-rate-history", params, false)
		assertCovers(t, "funding-rate-history", raw, resp)
	}

	// open-interest (SWAP, BTC-USDT-SWAP)
	{
		params := map[string]string{"instType": string(InstTypeSwap), "instId": "BTC-USDT-SWAP"}
		resp, err := c.NewGetOpenInterestService(InstTypeSwap).SetInstId("BTC-USDT-SWAP").Do(cx)
		if err != nil {
			t.Fatalf("open-interest: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/open-interest", params, false)
		assertCovers(t, "open-interest", raw, resp)
	}

	// price-limit
	{
		params := map[string]string{"instId": "BTC-USDT-SWAP"}
		resp, err := c.NewGetPriceLimitService("BTC-USDT-SWAP").Do(cx)
		if err != nil {
			t.Fatalf("price-limit: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/price-limit", params, false)
		assertCovers(t, "price-limit", raw, resp)
	}

	// opt-summary (uly=BTC-USD)
	{
		params := map[string]string{"uly": "BTC-USD"}
		resp, err := c.NewGetOptSummaryService().SetUly("BTC-USD").Do(cx)
		if err != nil {
			t.Fatalf("opt-summary: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/opt-summary", params, false)
		assertCovers(t, "opt-summary", raw, resp)
	}

	// discount-rate-interest-free-quota (no params)
	{
		params := map[string]string{}
		resp, err := c.NewGetDiscountRateInterestFreeQuotaService().Do(cx)
		if err != nil {
			t.Fatalf("discount-rate-interest-free-quota: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/discount-rate-interest-free-quota", params, false)
		assertCovers(t, "discount-rate-interest-free-quota", raw, resp)
	}

	// mark-price (SWAP)
	{
		params := map[string]string{"instType": string(InstTypeSwap)}
		resp, err := c.NewGetMarkPriceService(InstTypeSwap).Do(cx)
		if err != nil {
			t.Fatalf("mark-price: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/mark-price", params, false)
		assertCovers(t, "mark-price", raw, resp)
	}

	// position-tiers (SWAP, cross, uly=BTC-USDT)
	{
		params := map[string]string{"instType": string(InstTypeSwap), "tdMode": string(TdModeCross), "uly": "BTC-USDT"}
		resp, err := c.NewGetPositionTiersService(InstTypeSwap, TdModeCross).SetUly("BTC-USDT").Do(cx)
		if err != nil {
			t.Fatalf("position-tiers: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/position-tiers", params, false)
		assertCovers(t, "position-tiers", raw, resp)
	}

	// interest-rate-loan-quota (no params)
	{
		resp, err := c.NewGetInterestRateLoanQuotaService().Do(cx)
		if err != nil {
			t.Fatalf("interest-rate-loan-quota: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/interest-rate-loan-quota", nil, false)
		assertCovers(t, "interest-rate-loan-quota", raw, resp)
	}

	// underlying (SWAP) — data is [][]string; assert non-empty.
	{
		resp, err := c.NewGetUnderlyingService(InstTypeSwap).Do(cx)
		if err != nil {
			t.Fatalf("underlying: %v", err)
		}
		if len(resp) == 0 || len(resp[0]) == 0 {
			t.Fatalf("underlying: empty result %v", resp)
		}
		t.Logf("underlying: OK, %d underlyings (e.g. %s)", len(resp[0]), resp[0][0])
	}

	// insurance-fund (SWAP, instFamily=BTC-USDT)
	{
		params := map[string]string{"instType": string(InstTypeSwap), "instFamily": "BTC-USDT"}
		resp, err := c.NewGetInsuranceFundService(InstTypeSwap).SetInstFamily("BTC-USDT").Do(cx)
		if err != nil {
			t.Fatalf("insurance-fund: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/insurance-fund", params, false)
		assertCovers(t, "insurance-fund", raw, resp)
	}

	// convert-contract-coin (type=1, BTC-USD-SWAP, sz=1) — inverse contract
	// requires px, so supply one.
	{
		params := map[string]string{"type": "1", "instId": "BTC-USD-SWAP", "sz": "1", "px": "60000"}
		resp, err := c.NewGetConvertContractCoinService("1", "BTC-USD-SWAP", "1").SetPx("60000").Do(cx)
		if err != nil {
			t.Fatalf("convert-contract-coin: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/convert-contract-coin", params, false)
		assertCovers(t, "convert-contract-coin", raw, resp)
	}

	// instrument-tick-bands (OPTION)
	{
		params := map[string]string{"instType": string(InstTypeOption)}
		resp, err := c.NewGetInstrumentTickBandsService(InstTypeOption).Do(cx)
		if err != nil {
			t.Fatalf("instrument-tick-bands: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/instrument-tick-bands", params, false)
		assertCovers(t, "instrument-tick-bands", raw, resp)
	}

	// premium-history
	{
		params := map[string]string{"instId": "BTC-USDT-SWAP"}
		resp, err := c.NewGetPremiumHistoryService("BTC-USDT-SWAP").Do(cx)
		if err != nil {
			t.Fatalf("premium-history: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/premium-history", params, false)
		assertCovers(t, "premium-history", raw, resp)
	}

	// mm-instrument-types (SWAP)
	{
		params := map[string]string{"instType": string(InstTypeSwap)}
		resp, err := c.NewGetMMInstrumentTypesService().SetInstType(InstTypeSwap).Do(cx)
		if err != nil {
			t.Fatalf("mm-instrument-types: %v", err)
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/mm-instrument-types", params, false)
		assertCovers(t, "mm-instrument-types", raw, resp)
	}

	// market-data-history (trade archives for BTC-USDT-SWAP). Archives are
	// published at T+2, so query a window that ends three days back.
	{
		end := time.Now().AddDate(0, 0, -3)
		begin := end.AddDate(0, 0, -2)
		params := map[string]string{
			"module":         string(MarketDataModuleTrades),
			"instType":       string(InstTypeSwap),
			"dateAggrType":   string(MarketDataAggrDaily),
			"begin":          strconv.FormatInt(begin.UnixMilli(), 10),
			"end":            strconv.FormatInt(end.UnixMilli(), 10),
			"instFamilyList": "BTC-USDT",
		}
		resp, err := c.NewGetMarketDataHistoryService(MarketDataModuleTrades, InstTypeSwap, MarketDataAggrDaily, begin, end).
			SetInstFamilyList("BTC-USDT").Do(cx)
		if err != nil {
			t.Fatalf("market-data-history: %v", err)
		}
		if resp == nil || len(resp.Details) == 0 {
			t.Fatal("market-data-history: no archive groups returned")
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/market-data-history", params, false)
		assertCovers(t, "market-data-history", raw, resp)
	}

	// delta-hedge-currencies (full mapping, then filtered by underlying)
	{
		params := map[string]string{}
		resp, err := c.NewGetDeltaHedgeCurrenciesService().Do(cx)
		if err != nil {
			t.Fatalf("delta-hedge-currencies: %v", err)
		}
		if len(resp) == 0 {
			t.Fatal("delta-hedge-currencies: no mappings returned")
		}
		raw := fetchRawGet(t, c, cx, "/api/v5/public/delta-hedge-currencies", params, false)
		assertCovers(t, "delta-hedge-currencies", raw, resp)

		filtered, err := c.NewGetDeltaHedgeCurrenciesService().SetCcy("ETH").Do(cx)
		if err != nil {
			t.Fatalf("delta-hedge-currencies (ccy=ETH): %v", err)
		}
		for _, m := range filtered {
			if m.Currency != "ETH" {
				t.Fatalf("delta-hedge-currencies (ccy=ETH): got ccy %q", m.Currency)
			}
			if len(m.HedgeCurrencies) == 0 {
				t.Fatalf("delta-hedge-currencies (ccy=ETH): empty hedgeCcy for %q", m.Currency)
			}
		}
	}
}

// TestCorporateActions exercises GET /api/v5/public/corporate-actions against
// the live API: the unfiltered page (typed decode + key coverage), cursor
// pagination through NextAfter, and the instId filter. The endpoint allows one
// request per 2 seconds per IP, so the calls are spaced out.
func TestCorporateActions(t *testing.T) {
	c := testPublicClient()
	cx := ctx(t)
	pace := func() { time.Sleep(2100 * time.Millisecond) }

	resp, err := c.NewGetCorporateActionsService().SetLimit(100).Do(cx)
	if err != nil {
		t.Fatalf("corporate-actions: %v", err)
	}
	if resp.DataStatus == "" || resp.DataAsOf.IsZero() {
		t.Fatalf("corporate-actions: empty envelope %+v", resp)
	}
	pace()
	raw := fetchRawGet(t, c, cx, "/api/v5/public/corporate-actions", map[string]string{"limit": "100"}, false)
	assertCovers(t, "corporate-actions", raw, resp)
	if len(resp.Events) == 0 {
		t.Skip("corporate-actions: no events listed; pagination and instId filter not exercised")
	}

	// limit=1 then follow the NextAfter cursor.
	if len(resp.Events) > 1 {
		pace()
		first, err := c.NewGetCorporateActionsService().SetLimit(1).Do(cx)
		if err != nil {
			t.Fatalf("corporate-actions limit=1: %v", err)
		}
		if len(first.Events) != 1 || first.NextAfter == "" {
			t.Fatalf("corporate-actions limit=1: got %d events, nextAfter %q", len(first.Events), first.NextAfter)
		}
		pace()
		second, err := c.NewGetCorporateActionsService().SetLimit(1).SetAfter(first.NextAfter).Do(cx)
		if err != nil {
			t.Fatalf("corporate-actions after cursor: %v", err)
		}
		if len(second.Events) != 1 || second.Events[0].EventID == first.Events[0].EventID {
			t.Fatalf("corporate-actions after cursor: did not advance (%+v)", second.Events)
		}
	}

	// instId filter resolves the instrument's underlying stock.
	ev := resp.Events[0]
	if len(ev.Instruments) == 0 {
		t.Fatalf("corporate-actions: event %s has no instruments", ev.EventID)
	}
	pace()
	byInst, err := c.NewGetCorporateActionsService().SetInstId(ev.Instruments[0].InstrumentID).Do(cx)
	if err != nil {
		t.Fatalf("corporate-actions instId=%s: %v", ev.Instruments[0].InstrumentID, err)
	}
	if len(byInst.Events) == 0 {
		t.Fatalf("corporate-actions instId=%s: no events", ev.Instruments[0].InstrumentID)
	}
	for _, e := range byInst.Events {
		if e.Underlying != ev.Underlying {
			t.Fatalf("corporate-actions instId=%s: got underlying %q, want %q", ev.Instruments[0].InstrumentID, e.Underlying, ev.Underlying)
		}
	}
}
