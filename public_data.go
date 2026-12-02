package okx

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/UnipayFI/go-okx/request"
	"github.com/shopspring/decimal"
)

// publicOpenType is an instrument's pre-market opening mechanism (auction vs
// fixed-price), reported by the instruments endpoint.
type publicOpenType string

const (
	publicOpenTypeFixPrice    publicOpenType = "fix_price"
	publicOpenTypePreQuote    publicOpenType = "pre_quote"
	publicOpenTypeCallAuction publicOpenType = "call_auction"
)

// publicSettState is the funding-rate settlement state reported by the
// funding-rate endpoint.
type publicSettState string

const (
	publicSettStateProcessing publicSettState = "processing"
	publicSettStateSettled    publicSettState = "settled"
)

// GetInstrumentsService -- GET /api/v5/public/instruments (public)
//
// Returns the tradable instruments for a product line, including their lot/tick
// sizes, contract specs and listing state.
type GetInstrumentsService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetInstrumentsService(instType InstType) *GetInstrumentsService {
	return &GetInstrumentsService{c: c, params: map[string]string{"instType": string(instType)}}
}

// SetUly filters by underlying (applicable to FUTURES/SWAP/OPTION).
func (s *GetInstrumentsService) SetUly(uly string) *GetInstrumentsService {
	s.params["uly"] = uly
	return s
}

// SetInstFamily filters by instrument family (applicable to FUTURES/SWAP/OPTION).
func (s *GetInstrumentsService) SetInstFamily(instFamily string) *GetInstrumentsService {
	s.params["instFamily"] = instFamily
	return s
}

// SetInstId filters by a single instrument id.
func (s *GetInstrumentsService) SetInstId(instId string) *GetInstrumentsService {
	s.params["instId"] = instId
	return s
}

// SetSeriesID filters by event-contract series id (required when instType is
// EVENTS), e.g. "BTC-ABOVE-DAILY".
func (s *GetInstrumentsService) SetSeriesID(seriesId string) *GetInstrumentsService {
	s.params["seriesId"] = seriesId
	return s
}

func (s *GetInstrumentsService) Do(ctx context.Context) ([]Instrument, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/instruments", s.params)
	return request.DoList[Instrument](req)
}

// Instrument is a single tradable instrument.
type Instrument struct {
	InstrumentType            InstType        `json:"instType"`
	InstrumentID              string          `json:"instId"`
	InstrumentIDCode          int64           `json:"instIdCode"`
	Underlying                string          `json:"uly"`
	InstrumentFamily          string          `json:"instFamily"`
	Category                  string          `json:"category"`
	InstrumentCategory        string          `json:"instCategory"`
	BaseCurrency              string          `json:"baseCcy"`
	QuoteCurrency             string          `json:"quoteCcy"`
	SettleCurrency            string          `json:"settleCcy"`
	ContractValue             decimal.Decimal `json:"ctVal"`
	ContractMultiplier        decimal.Decimal `json:"ctMult"`
	ContractValueCurrency     string          `json:"ctValCcy"`
	OptionType                OptType         `json:"optType"`
	Strike                    decimal.Decimal `json:"stk"`
	ListTime                  time.Time       `json:"listTime,format:unixmilli"`
	AuctionEndTime            time.Time       `json:"auctionEndTime,format:unixmilli"`
	ContinuousTradeSwitchTime time.Time       `json:"contTdSwTime,format:unixmilli"`
	OpenType                  publicOpenType  `json:"openType"`
	ExpiryTime                time.Time       `json:"expTime,format:unixmilli"`
	Leverage                  decimal.Decimal `json:"lever"`
	TickSize                  decimal.Decimal `json:"tickSz"`
	LotSize                   decimal.Decimal `json:"lotSz"`
	MinSize                   decimal.Decimal `json:"minSz"`
	ContractType              CtType          `json:"ctType"`
	Alias                     string          `json:"alias"`
	State                     InstState       `json:"state"`
	// RuleType is the trading rule type: "normal" (normal trading),
	// "pre_market" (pre-market trading, including pre-market X-Perp FUTURES),
	// "rebase_contract" (pre-market rebase contract) and "xperp"
	// (perpetual-style FUTURES; a pre-market X-Perp changes from "pre_market"
	// to "xperp" once it converts to a normal X-Perp).
	RuleType                         string             `json:"ruleType"`
	MaxLimitSize                     decimal.Decimal    `json:"maxLmtSz"`
	MaxMarketSize                    decimal.Decimal    `json:"maxMktSz"`
	MaxLimitAmount                   decimal.Decimal    `json:"maxLmtAmt"`
	MaxMarketAmount                  decimal.Decimal    `json:"maxMktAmt"`
	MaxTWAPSize                      decimal.Decimal    `json:"maxTwapSz"`
	MaxIcebergSize                   decimal.Decimal    `json:"maxIcebergSz"`
	MaxTriggerSize                   decimal.Decimal    `json:"maxTriggerSz"`
	MaxStopSize                      decimal.Decimal    `json:"maxStopSz"`
	MaxPlatformOpenInterestLimit     decimal.Decimal    `json:"maxPlatOILmt"`
	MaxPlatformOpenInterestCoinLimit decimal.Decimal    `json:"maxPlatOICoinLmt"`
	FutureSettlement                 bool               `json:"futureSettlement"`
	TradeQuoteCurrencyList           []string           `json:"tradeQuoteCcyList"`
	UpcomingChange                   []InstrumentUpcChg `json:"upcChg"`
	Freq                             string             `json:"freq"`
	GroupID                          string             `json:"groupId"`
	SeriesID                         string             `json:"seriesId"`
	// Method is the settlement method for EVENTS. Values include "hit" (price
	// touches the strike, settles immediately) and "between" (settle price
	// within a range).
	Method                      string          `json:"method"`
	LongPositionRemainingQuota  decimal.Decimal `json:"longPosRemainingQuota"`
	ShortPositionRemainingQuota decimal.Decimal `json:"shortPosRemainingQuota"`
	PositionLimitAmount         decimal.Decimal `json:"posLmtAmt"`
	PositionLimitPercent        decimal.Decimal `json:"posLmtPct"`
	// PreMarketSwitchTime is the time a pre-market instrument switched to normal
	// trading. Only applicable to pre-market SWAP and pre-market X-Perp FUTURES;
	// populated when a pre-market X-Perp converts to a normal X-Perp.
	PreMarketSwitchTime time.Time `json:"preMktSwTime,format:unixmilli"`
	// InitialPriceLimitPercent is the initial price-limit band applied during the
	// first 10 minutes after contract listing. Empty for OPTION and EVENTS.
	InitialPriceLimitPercent decimal.Decimal `json:"initPxLmtPct"`
	// FloatingPriceLimitPercent is the floating price-limit band during normal
	// trading. Empty for OPTION and EVENTS.
	FloatingPriceLimitPercent decimal.Decimal `json:"floatPxLmtPct"`
	// MaxPriceLimitPercent is the maximum price-limit cap (hard ceiling). Empty
	// for OPTION and EVENTS.
	MaxPriceLimitPercent decimal.Decimal `json:"maxPxLmtPct"`
	// CapStrike is the maximum expiration value that leads to a YES outcome for
	// the "between" settlement method (EVENTS only). "INF" means no upper bound
	// (the topmost bracket); empty for non-"between" methods.
	CapStrike string `json:"capStrike"`
	// HitDirection is the hit direction, applicable only when the settlement
	// method is "hit" (EVENTS only). "up": price hit from below; "dn": price hit
	// from above; empty for non-"hit" methods.
	HitDirection string `json:"hitDir"`
	// Rpi is the RPI (Retail Price Improvement) maker permission, returned only
	// by the private GET /api/v5/account/instruments variant (empty on the public
	// endpoint): "0" RPI not enabled for this instrument; "1" enabled but the
	// current user lacks permission to place RPI orders; "2" enabled and
	// permitted. A "1"/"2" value does not imply RPI liquidity is present.
	// Replaces the former "elp" key, retired after 2026-10-31.
	Rpi string `json:"rpi"`
	// RpiMinLevel is the minimum spacing between the RPI bid and RPI ask, in
	// organic price levels. Default "4"; "0" for Event Contracts. Part of the
	// ELP->RPI rebranding.
	RpiMinLevel string `json:"rpiMinLevel"`
	// RpiMinPxBand is the minimum distance from the opposite-side organic best
	// price required to satisfy the RPI spacing rule, in basis points.
	RpiMinPxBand string `json:"rpiMinPxBand"`
}

// InstrumentUpcChg is a scheduled upcoming change to one of an instrument's
// trading rules (e.g. a tickSz adjustment).
type InstrumentUpcChg struct {
	EffectiveTime time.Time `json:"effTime,format:unixmilli"`
	NewValue      string    `json:"newValue"`
	Param         string    `json:"param"`
}

// GetEstimatedPriceService -- GET /api/v5/public/estimated-price (public)
//
// Returns the estimated delivery/exercise price of a FUTURES or OPTION
// instrument (only available within the hour before delivery/exercise).
type GetEstimatedPriceService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetEstimatedPriceService(instId string) *GetEstimatedPriceService {
	return &GetEstimatedPriceService{c: c, params: map[string]string{"instId": instId}}
}

func (s *GetEstimatedPriceService) Do(ctx context.Context) (*EstimatedPrice, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/estimated-price", s.params)
	return request.DoOne[EstimatedPrice](req)
}

// EstimatedPrice is the estimated delivery/exercise price of an instrument.
type EstimatedPrice struct {
	InstrumentType InstType        `json:"instType"`
	InstrumentID   string          `json:"instId"`
	SettlePrice    decimal.Decimal `json:"settlePx"`
	Timestamp      time.Time       `json:"ts,format:unixmilli"`
}

// GetDeliveryExerciseHistoryService -- GET /api/v5/public/delivery-exercise-history (public)
//
// Returns the delivery (FUTURES) / exercise (OPTION) records of an underlying or
// instrument family over the last three months.
type GetDeliveryExerciseHistoryService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetDeliveryExerciseHistoryService(instType InstType) *GetDeliveryExerciseHistoryService {
	return &GetDeliveryExerciseHistoryService{c: c, params: map[string]string{"instType": string(instType)}}
}

// SetUly filters by underlying.
func (s *GetDeliveryExerciseHistoryService) SetUly(uly string) *GetDeliveryExerciseHistoryService {
	s.params["uly"] = uly
	return s
}

// SetInstFamily filters by instrument family.
func (s *GetDeliveryExerciseHistoryService) SetInstFamily(instFamily string) *GetDeliveryExerciseHistoryService {
	s.params["instFamily"] = instFamily
	return s
}

// SetAfter paginates to records earlier than the given time (older).
func (s *GetDeliveryExerciseHistoryService) SetAfter(t time.Time) *GetDeliveryExerciseHistoryService {
	s.params["after"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetBefore paginates to records later than the given time (newer).
func (s *GetDeliveryExerciseHistoryService) SetBefore(t time.Time) *GetDeliveryExerciseHistoryService {
	s.params["before"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetLimit caps the number of records returned (max 100).
func (s *GetDeliveryExerciseHistoryService) SetLimit(limit int) *GetDeliveryExerciseHistoryService {
	s.params["limit"] = strconv.Itoa(limit)
	return s
}

func (s *GetDeliveryExerciseHistoryService) Do(ctx context.Context) ([]DeliveryExerciseHistory, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/delivery-exercise-history", s.params)
	return request.DoList[DeliveryExerciseHistory](req)
}

// DeliveryExerciseHistory is one delivery/exercise event and its per-instrument
// details.
type DeliveryExerciseHistory struct {
	Timestamp time.Time                       `json:"ts,format:unixmilli"`
	Details   []DeliveryExerciseHistoryDetail `json:"details"`
}

// DeliveryExerciseHistoryDetail is a single instrument's delivery/exercise
// record.
type DeliveryExerciseHistoryDetail struct {
	InstrumentID string          `json:"insId"`
	Price        decimal.Decimal `json:"px"`
	Type         string          `json:"type"`
}

// GetSettlementHistoryService -- GET /api/v5/public/settlement-history (public)
//
// Returns the futures settlement history of an instrument family.
type GetSettlementHistoryService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetSettlementHistoryService(instType InstType, instFamily string) *GetSettlementHistoryService {
	return &GetSettlementHistoryService{c: c, params: map[string]string{
		"instType":   string(instType),
		"instFamily": instFamily,
	}}
}

// SetAfter paginates to records earlier than the given time (older).
func (s *GetSettlementHistoryService) SetAfter(t time.Time) *GetSettlementHistoryService {
	s.params["after"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetBefore paginates to records later than the given time (newer).
func (s *GetSettlementHistoryService) SetBefore(t time.Time) *GetSettlementHistoryService {
	s.params["before"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetLimit caps the number of records returned (max 100).
func (s *GetSettlementHistoryService) SetLimit(limit int) *GetSettlementHistoryService {
	s.params["limit"] = strconv.Itoa(limit)
	return s
}

func (s *GetSettlementHistoryService) Do(ctx context.Context) ([]SettlementHistory, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/settlement-history", s.params)
	return request.DoList[SettlementHistory](req)
}

// SettlementHistory is one settlement event and its per-instrument prices.
type SettlementHistory struct {
	Timestamp time.Time                 `json:"ts,format:unixmilli"`
	Details   []SettlementHistoryDetail `json:"details"`
}

// SettlementHistoryDetail is a single instrument's settlement price.
type SettlementHistoryDetail struct {
	InstrumentID string          `json:"instId"`
	SettlePrice  decimal.Decimal `json:"settlePx"`
}

// GetFundingRateService -- GET /api/v5/public/funding-rate (public)
//
// Returns the current funding rate of a perpetual swap.
type GetFundingRateService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetFundingRateService(instId string) *GetFundingRateService {
	return &GetFundingRateService{c: c, params: map[string]string{"instId": instId}}
}

func (s *GetFundingRateService) Do(ctx context.Context) (*FundingRate, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/funding-rate", s.params)
	return request.DoOne[FundingRate](req)
}

// FundingRate is a perpetual swap's current funding rate.
type FundingRate struct {
	InstrumentType        InstType        `json:"instType"`
	InstrumentID          string          `json:"instId"`
	Method                string          `json:"method"`
	FormulaType           string          `json:"formulaType"`
	FundingRate           decimal.Decimal `json:"fundingRate"`
	NextFundingRate       decimal.Decimal `json:"nextFundingRate"`
	FundingTime           time.Time       `json:"fundingTime,format:unixmilli"`
	NextFundingTime       time.Time       `json:"nextFundingTime,format:unixmilli"`
	MinFundingRate        decimal.Decimal `json:"minFundingRate"`
	MaxFundingRate        decimal.Decimal `json:"maxFundingRate"`
	InterestRate          decimal.Decimal `json:"interestRate"`
	ImpactValue           decimal.Decimal `json:"impactValue"`
	SettlementState       publicSettState `json:"settState"`
	SettlementFundingRate decimal.Decimal `json:"settFundingRate"`
	Premium               decimal.Decimal `json:"premium"`
	PreviousFundingTime   time.Time       `json:"prevFundingTime,format:unixmilli"`
	Timestamp             time.Time       `json:"ts,format:unixmilli"`
}

// GetFundingRateHistoryService -- GET /api/v5/public/funding-rate-history (public)
//
// Returns the historical (realized) funding rates of a perpetual swap.
type GetFundingRateHistoryService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetFundingRateHistoryService(instId string) *GetFundingRateHistoryService {
	return &GetFundingRateHistoryService{c: c, params: map[string]string{"instId": instId}}
}

// SetAfter paginates to records earlier than the given time (older).
func (s *GetFundingRateHistoryService) SetAfter(t time.Time) *GetFundingRateHistoryService {
	s.params["after"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetBefore paginates to records later than the given time (newer).
func (s *GetFundingRateHistoryService) SetBefore(t time.Time) *GetFundingRateHistoryService {
	s.params["before"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetLimit caps the number of records returned (max 100).
func (s *GetFundingRateHistoryService) SetLimit(limit int) *GetFundingRateHistoryService {
	s.params["limit"] = strconv.Itoa(limit)
	return s
}

func (s *GetFundingRateHistoryService) Do(ctx context.Context) ([]FundingRateHistory, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/funding-rate-history", s.params)
	return request.DoList[FundingRateHistory](req)
}

// FundingRateHistory is one realized funding-rate record.
type FundingRateHistory struct {
	InstrumentType InstType        `json:"instType"`
	InstrumentID   string          `json:"instId"`
	Method         string          `json:"method"`
	FormulaType    string          `json:"formulaType"`
	FundingRate    decimal.Decimal `json:"fundingRate"`
	RealizedRate   decimal.Decimal `json:"realizedRate"`
	FundingTime    time.Time       `json:"fundingTime,format:unixmilli"`
}

// GetOpenInterestService -- GET /api/v5/public/open-interest (public)
//
// Returns the open interest of derivatives (SWAP/FUTURES/OPTION).
type GetOpenInterestService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetOpenInterestService(instType InstType) *GetOpenInterestService {
	return &GetOpenInterestService{c: c, params: map[string]string{"instType": string(instType)}}
}

// SetUly filters by underlying.
func (s *GetOpenInterestService) SetUly(uly string) *GetOpenInterestService {
	s.params["uly"] = uly
	return s
}

// SetInstFamily filters by instrument family.
func (s *GetOpenInterestService) SetInstFamily(instFamily string) *GetOpenInterestService {
	s.params["instFamily"] = instFamily
	return s
}

// SetInstId filters by a single instrument id.
func (s *GetOpenInterestService) SetInstId(instId string) *GetOpenInterestService {
	s.params["instId"] = instId
	return s
}

func (s *GetOpenInterestService) Do(ctx context.Context) ([]OpenInterest, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/open-interest", s.params)
	return request.DoList[OpenInterest](req)
}

// OpenInterest is an instrument's open interest.
type OpenInterest struct {
	InstrumentType       InstType        `json:"instType"`
	InstrumentID         string          `json:"instId"`
	OpenInterest         decimal.Decimal `json:"oi"`
	OpenInterestCurrency decimal.Decimal `json:"oiCcy"`
	OpenInterestUSD      decimal.Decimal `json:"oiUsd"`
	Timestamp            time.Time       `json:"ts,format:unixmilli"`
}

// GetPriceLimitService -- GET /api/v5/public/price-limit (public)
//
// Returns the highest buy and lowest sell limit prices of an instrument.
type GetPriceLimitService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetPriceLimitService(instId string) *GetPriceLimitService {
	return &GetPriceLimitService{c: c, params: map[string]string{"instId": instId}}
}

func (s *GetPriceLimitService) Do(ctx context.Context) (*PriceLimit, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/price-limit", s.params)
	return request.DoOne[PriceLimit](req)
}

// PriceLimit is an instrument's buy/sell price limits.
type PriceLimit struct {
	InstrumentType InstType        `json:"instType"`
	InstrumentID   string          `json:"instId"`
	BuyLimit       decimal.Decimal `json:"buyLmt"`
	SellLimit      decimal.Decimal `json:"sellLmt"`
	Enabled        bool            `json:"enabled"`
	Timestamp      time.Time       `json:"ts,format:unixmilli"`
}

// GetOptSummaryService -- GET /api/v5/public/opt-summary (public)
//
// Returns the option market-data summary (greeks and implied volatilities) for
// an underlying or instrument family.
type GetOptSummaryService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetOptSummaryService() *GetOptSummaryService {
	return &GetOptSummaryService{c: c, params: map[string]string{}}
}

// SetUly filters by underlying.
func (s *GetOptSummaryService) SetUly(uly string) *GetOptSummaryService {
	s.params["uly"] = uly
	return s
}

// SetInstFamily filters by instrument family.
func (s *GetOptSummaryService) SetInstFamily(instFamily string) *GetOptSummaryService {
	s.params["instFamily"] = instFamily
	return s
}

// SetExpTime filters by an option expiry (YYYYMMdd).
func (s *GetOptSummaryService) SetExpTime(expTime string) *GetOptSummaryService {
	s.params["expTime"] = expTime
	return s
}

func (s *GetOptSummaryService) Do(ctx context.Context) ([]OptSummary, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/opt-summary", s.params)
	return request.DoList[OptSummary](req)
}

// OptSummary is the greeks/IV summary of a single option instrument.
type OptSummary struct {
	InstrumentType     InstType        `json:"instType"`
	InstrumentID       string          `json:"instId"`
	Underlying         string          `json:"uly"`
	Delta              decimal.Decimal `json:"delta"`
	Gamma              decimal.Decimal `json:"gamma"`
	Theta              decimal.Decimal `json:"theta"`
	Vega               decimal.Decimal `json:"vega"`
	DeltaBS            decimal.Decimal `json:"deltaBS"`
	GammaBS            decimal.Decimal `json:"gammaBS"`
	ThetaBS            decimal.Decimal `json:"thetaBS"`
	VegaBS             decimal.Decimal `json:"vegaBS"`
	RealizedVolatility decimal.Decimal `json:"realVol"`
	BidVolatility      decimal.Decimal `json:"bidVol"`
	AskVolatility      decimal.Decimal `json:"askVol"`
	MarkVolatility     decimal.Decimal `json:"markVol"`
	Leverage           decimal.Decimal `json:"lever"`
	VolatilityLevel    decimal.Decimal `json:"volLv"`
	ForwardPrice       decimal.Decimal `json:"fwdPx"`
	Distance           decimal.Decimal `json:"distance"`
	BuyAPR             decimal.Decimal `json:"buyApr"`
	SellAPR            decimal.Decimal `json:"sellApr"`
	Timestamp          time.Time       `json:"ts,format:unixmilli"`
}

// GetDiscountRateInterestFreeQuotaService -- GET /api/v5/public/discount-rate-interest-free-quota (public)
//
// Returns the discount-rate tiers and interest-free quota per currency.
type GetDiscountRateInterestFreeQuotaService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetDiscountRateInterestFreeQuotaService() *GetDiscountRateInterestFreeQuotaService {
	return &GetDiscountRateInterestFreeQuotaService{c: c, params: map[string]string{}}
}

// SetCcy filters by currency.
func (s *GetDiscountRateInterestFreeQuotaService) SetCcy(ccy string) *GetDiscountRateInterestFreeQuotaService {
	s.params["ccy"] = ccy
	return s
}

// SetDiscountLv filters by discount level.
func (s *GetDiscountRateInterestFreeQuotaService) SetDiscountLv(discountLv string) *GetDiscountRateInterestFreeQuotaService {
	s.params["discountLv"] = discountLv
	return s
}

func (s *GetDiscountRateInterestFreeQuotaService) Do(ctx context.Context) ([]DiscountRateInterestFreeQuota, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/discount-rate-interest-free-quota", s.params)
	return request.DoList[DiscountRateInterestFreeQuota](req)
}

// DiscountRateInterestFreeQuota is a currency's interest-free quota and its
// tiered discount-rate schedule.
type DiscountRateInterestFreeQuota struct {
	Currency           string             `json:"ccy"`
	Amount             decimal.Decimal    `json:"amt"`
	DiscountLevel      string             `json:"discountLv"`
	MinDiscountRate    decimal.Decimal    `json:"minDiscountRate"`
	CollateralRestrict bool               `json:"collateralRestrict"`
	ColRes             string             `json:"colRes"`
	Details            []DiscountRateTier `json:"details"`
	// EffectiveTime is when an upcoming discount-rate schedule takes effect. The
	// live API returns it empty (zero time) while no change is pending.
	EffectiveTime time.Time `json:"effTime,format:unixmilli"`
}

// DiscountRateTier is one tier of a currency's discount-rate schedule.
type DiscountRateTier struct {
	DiscountRate           decimal.Decimal `json:"discountRate"`
	LiquidationPenaltyRate decimal.Decimal `json:"liqPenaltyRate"`
	DiscountCurrencyEquity decimal.Decimal `json:"disCcyEq"`
	MinAmount              decimal.Decimal `json:"minAmt"`
	MaxAmount              decimal.Decimal `json:"maxAmt"`
	Tier                   string          `json:"tier"`
}

// GetMarkPriceService -- GET /api/v5/public/mark-price (public)
//
// Returns the mark prices of instruments in a product line.
type GetMarkPriceService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetMarkPriceService(instType InstType) *GetMarkPriceService {
	return &GetMarkPriceService{c: c, params: map[string]string{"instType": string(instType)}}
}

// SetUly filters by underlying.
func (s *GetMarkPriceService) SetUly(uly string) *GetMarkPriceService {
	s.params["uly"] = uly
	return s
}

// SetInstFamily filters by instrument family.
func (s *GetMarkPriceService) SetInstFamily(instFamily string) *GetMarkPriceService {
	s.params["instFamily"] = instFamily
	return s
}

// SetInstId filters by a single instrument id.
func (s *GetMarkPriceService) SetInstId(instId string) *GetMarkPriceService {
	s.params["instId"] = instId
	return s
}

func (s *GetMarkPriceService) Do(ctx context.Context) ([]MarkPrice, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/mark-price", s.params)
	return request.DoList[MarkPrice](req)
}

// MarkPrice is an instrument's mark price.
type MarkPrice struct {
	InstrumentType InstType        `json:"instType"`
	InstrumentID   string          `json:"instId"`
	MarkPrice      decimal.Decimal `json:"markPx"`
	Timestamp      time.Time       `json:"ts,format:unixmilli"`
}

// GetPositionTiersService -- GET /api/v5/public/position-tiers (public)
//
// Returns the position-tier (leverage / margin requirement) schedule for an
// instrument family or underlying.
type GetPositionTiersService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetPositionTiersService(instType InstType, tdMode TdMode) *GetPositionTiersService {
	return &GetPositionTiersService{c: c, params: map[string]string{
		"instType": string(instType),
		"tdMode":   string(tdMode),
	}}
}

// SetUly filters by underlying (comma-separated for multiple).
func (s *GetPositionTiersService) SetUly(uly string) *GetPositionTiersService {
	s.params["uly"] = uly
	return s
}

// SetInstFamily filters by instrument family (comma-separated for multiple).
func (s *GetPositionTiersService) SetInstFamily(instFamily string) *GetPositionTiersService {
	s.params["instFamily"] = instFamily
	return s
}

// SetInstId filters by a single instrument id (SPOT/MARGIN).
func (s *GetPositionTiersService) SetInstId(instId string) *GetPositionTiersService {
	s.params["instId"] = instId
	return s
}

// SetCcy filters by margin currency (MARGIN cross only).
func (s *GetPositionTiersService) SetCcy(ccy string) *GetPositionTiersService {
	s.params["ccy"] = ccy
	return s
}

// SetTier filters by a single tier.
func (s *GetPositionTiersService) SetTier(tier string) *GetPositionTiersService {
	s.params["tier"] = tier
	return s
}

func (s *GetPositionTiersService) Do(ctx context.Context) ([]PositionTier, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/position-tiers", s.params)
	return request.DoList[PositionTier](req)
}

// PositionTier is one row of the position-tier schedule.
type PositionTier struct {
	Underlying         string          `json:"uly"`
	InstrumentFamily   string          `json:"instFamily"`
	InstrumentID       string          `json:"instId"`
	Tier               string          `json:"tier"`
	MinSize            decimal.Decimal `json:"minSz"`
	MaxSize            decimal.Decimal `json:"maxSz"`
	MMR                decimal.Decimal `json:"mmr"`
	IMR                decimal.Decimal `json:"imr"`
	MaxLeverage        decimal.Decimal `json:"maxLever"`
	OptionMarginFactor decimal.Decimal `json:"optMgnFactor"`
	QuoteMaxLoan       decimal.Decimal `json:"quoteMaxLoan"`
	BaseMaxLoan        decimal.Decimal `json:"baseMaxLoan"`
}

// GetInterestRateLoanQuotaService -- GET /api/v5/public/interest-rate-loan-quota (public)
//
// Returns the basic and VIP interest rates plus the margin-loan quota schedule.
type GetInterestRateLoanQuotaService struct {
	c *Client
}

func (c *Client) NewGetInterestRateLoanQuotaService() *GetInterestRateLoanQuotaService {
	return &GetInterestRateLoanQuotaService{c: c}
}

func (s *GetInterestRateLoanQuotaService) Do(ctx context.Context) (*InterestRateLoanQuota, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/interest-rate-loan-quota")
	return request.DoOne[InterestRateLoanQuota](req)
}

// InterestRateLoanQuota is the platform's interest-rate and loan-quota schedule.
type InterestRateLoanQuota struct {
	Basic              []InterestRateBasic  `json:"basic"`
	VIP                []InterestRateLevel  `json:"vip"`
	Regular            []InterestRateLevel  `json:"regular"`
	Config             []InterestRateConfig `json:"config"`
	ConfigCurrencyList []InterestRateCcy    `json:"configCcyList"`
}

// InterestRateBasic is the basic per-currency interest rate and borrow quota.
type InterestRateBasic struct {
	Currency string          `json:"ccy"`
	Rate     decimal.Decimal `json:"rate"`
	Quota    decimal.Decimal `json:"quota"`
}

// InterestRateLevel is a VIP/regular tier's interest discount and quota
// coefficient.
type InterestRateLevel struct {
	Level                string          `json:"level"`
	LoanQuotaCoefficient decimal.Decimal `json:"loanQuotaCoef"`
	InterestRateDiscount decimal.Decimal `json:"irDiscount"`
}

// InterestRateConfig is one currency's per-level loan-quota config entry.
type InterestRateConfig struct {
	Currency     string          `json:"ccy"`
	Level        string          `json:"level"`
	Quota        decimal.Decimal `json:"quota"`
	StrategyType string          `json:"stgyType"`
}

// InterestRateCcy is a currency's configured base interest rate.
type InterestRateCcy struct {
	Currency string          `json:"ccy"`
	Rate     decimal.Decimal `json:"rate"`
}

// GetUnderlyingService -- GET /api/v5/public/underlying (public)
//
// Returns the underlyings available for a derivatives product line. The data is
// an array containing a single array of underlying strings.
type GetUnderlyingService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetUnderlyingService(instType InstType) *GetUnderlyingService {
	return &GetUnderlyingService{c: c, params: map[string]string{"instType": string(instType)}}
}

func (s *GetUnderlyingService) Do(ctx context.Context) ([][]string, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/underlying", s.params)
	return request.DoList[[]string](req)
}

// GetInsuranceFundService -- GET /api/v5/public/insurance-fund (public)
//
// Returns the security-fund (insurance-fund) balance and its change records
// from the last 30 days for a product line.
type GetInsuranceFundService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetInsuranceFundService(instType InstType) *GetInsuranceFundService {
	return &GetInsuranceFundService{c: c, params: map[string]string{"instType": string(instType)}}
}

// SetType filters by record type (liquidation_balance_deposit, bankruptcy_loss,
// rebalance). Returns all types from the last 30 days if not specified.
func (s *GetInsuranceFundService) SetType(typ string) *GetInsuranceFundService {
	s.params["type"] = typ
	return s
}

// SetUly filters by underlying.
//
// Deprecated: OKX requires SetInstFamily for FUTURES/SWAP/OPTION.
func (s *GetInsuranceFundService) SetUly(uly string) *GetInsuranceFundService {
	s.params["uly"] = uly
	return s
}

// SetInstFamily filters by instrument family (required for FUTURES/SWAP/OPTION).
func (s *GetInsuranceFundService) SetInstFamily(instFamily string) *GetInsuranceFundService {
	s.params["instFamily"] = instFamily
	return s
}

// SetCcy filters by currency (only applicable to MARGIN).
func (s *GetInsuranceFundService) SetCcy(ccy string) *GetInsuranceFundService {
	s.params["ccy"] = ccy
	return s
}

// SetAfter paginates to records earlier than the given time (older).
func (s *GetInsuranceFundService) SetAfter(t time.Time) *GetInsuranceFundService {
	s.params["after"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetBefore paginates to records later than the given time (newer).
func (s *GetInsuranceFundService) SetBefore(t time.Time) *GetInsuranceFundService {
	s.params["before"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetLimit caps the number of records returned (max 100, default 100).
func (s *GetInsuranceFundService) SetLimit(limit int) *GetInsuranceFundService {
	s.params["limit"] = strconv.Itoa(limit)
	return s
}

func (s *GetInsuranceFundService) Do(ctx context.Context) (*InsuranceFund, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/insurance-fund", s.params)
	return request.DoOne[InsuranceFund](req)
}

// InsuranceFund is the security-fund (insurance-fund) summary and its change
// records from the last 30 days.
type InsuranceFund struct {
	InstrumentType   InstType              `json:"instType"`
	InstrumentFamily string                `json:"instFamily"`
	Currency         string                `json:"ccy"`
	Total            decimal.Decimal       `json:"total"`
	Details          []InsuranceFundDetail `json:"details"`
}

// InsuranceFundDetail is one security-fund change record.
type InsuranceFundDetail struct {
	// Type is liquidation_balance_deposit, bankruptcy_loss or rebalance
	// (fund transfers between the security fund and other platform accounts).
	Type     string `json:"type"`
	Currency string `json:"ccy"`
	// Amount is the change in the security-fund balance; for rebalance, the
	// signed daily net transfer amount.
	Amount    decimal.Decimal `json:"amt"`
	Balance   decimal.Decimal `json:"balance"`
	Timestamp time.Time       `json:"ts,format:unixmilli"`
}

// GetConvertContractCoinService -- GET /api/v5/public/convert-contract-coin (public)
//
// Converts between a contract quantity and its coin amount for a derivatives
// instrument.
type GetConvertContractCoinService struct {
	c      *Client
	params map[string]string
}

// NewGetConvertContractCoinService builds the conversion. typ is "1" (coin -> to
// contract) or "2" (contract -> to coin); instId is the derivatives instrument;
// sz is the quantity to convert.
func (c *Client) NewGetConvertContractCoinService(typ, instId, sz string) *GetConvertContractCoinService {
	return &GetConvertContractCoinService{c: c, params: map[string]string{
		"type":   typ,
		"instId": instId,
		"sz":     sz,
	}}
}

// SetPx sets the order price (required for inverse contracts, ignored for
// linear).
func (s *GetConvertContractCoinService) SetPx(px string) *GetConvertContractCoinService {
	s.params["px"] = px
	return s
}

// SetUnit sets the coin unit ("coin" or "usds") when converting to coin.
func (s *GetConvertContractCoinService) SetUnit(unit string) *GetConvertContractCoinService {
	s.params["unit"] = unit
	return s
}

func (s *GetConvertContractCoinService) Do(ctx context.Context) (*ConvertContractCoin, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/convert-contract-coin", s.params)
	return request.DoOne[ConvertContractCoin](req)
}

// ConvertContractCoin is the result of a contract/coin conversion.
type ConvertContractCoin struct {
	Type         string          `json:"type"`
	InstrumentID string          `json:"instId"`
	Price        decimal.Decimal `json:"px"`
	Size         decimal.Decimal `json:"sz"`
	Unit         string          `json:"unit"`
}

// GetInstrumentTickBandsService -- GET /api/v5/public/instrument-tick-bands (public)
//
// Returns the tick-size bands of OPTION instruments by instrument family.
type GetInstrumentTickBandsService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetInstrumentTickBandsService(instType InstType) *GetInstrumentTickBandsService {
	return &GetInstrumentTickBandsService{c: c, params: map[string]string{"instType": string(instType)}}
}

// SetInstFamily filters by instrument family.
func (s *GetInstrumentTickBandsService) SetInstFamily(instFamily string) *GetInstrumentTickBandsService {
	s.params["instFamily"] = instFamily
	return s
}

func (s *GetInstrumentTickBandsService) Do(ctx context.Context) ([]InstrumentTickBands, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/instrument-tick-bands", s.params)
	return request.DoList[InstrumentTickBands](req)
}

// InstrumentTickBands is the tick-size band schedule of an instrument family.
type InstrumentTickBands struct {
	InstrumentType   InstType   `json:"instType"`
	InstrumentFamily string     `json:"instFamily"`
	SeriesID         string     `json:"seriesId"`
	TickBand         []TickBand `json:"tickBand"`
}

// TickBand is one price range and its applicable tick size.
type TickBand struct {
	MinPrice decimal.Decimal `json:"minPx"`
	MaxPrice decimal.Decimal `json:"maxPx"`
	TickSize decimal.Decimal `json:"tickSz"`
}

// GetPremiumHistoryService -- GET /api/v5/public/premium-history (public)
//
// Returns the premium-index history (spot vs perpetual mid) of an instrument.
type GetPremiumHistoryService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetPremiumHistoryService(instId string) *GetPremiumHistoryService {
	return &GetPremiumHistoryService{c: c, params: map[string]string{"instId": instId}}
}

// SetAfter paginates to records earlier than the given time (older).
func (s *GetPremiumHistoryService) SetAfter(t time.Time) *GetPremiumHistoryService {
	s.params["after"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetBefore paginates to records later than the given time (newer).
func (s *GetPremiumHistoryService) SetBefore(t time.Time) *GetPremiumHistoryService {
	s.params["before"] = strconv.FormatInt(t.UnixMilli(), 10)
	return s
}

// SetLimit caps the number of records returned (max 100).
func (s *GetPremiumHistoryService) SetLimit(limit int) *GetPremiumHistoryService {
	s.params["limit"] = strconv.Itoa(limit)
	return s
}

func (s *GetPremiumHistoryService) Do(ctx context.Context) ([]PremiumHistory, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/premium-history", s.params)
	return request.DoList[PremiumHistory](req)
}

// PremiumHistory is one premium-index record.
type PremiumHistory struct {
	InstrumentID string          `json:"instId"`
	Premium      decimal.Decimal `json:"premium"`
	Timestamp    time.Time       `json:"ts,format:unixmilli"`
}

// GetMMInstrumentTypesService -- GET /api/v5/public/mm-instrument-types (public)
//
// Returns the MM (market-maker) program instrument-type classifications for SPOT
// and SWAP (and FUTURES) instruments. With no filter it lists every classified
// instrument.
type GetMMInstrumentTypesService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetMMInstrumentTypesService() *GetMMInstrumentTypesService {
	return &GetMMInstrumentTypesService{c: c, params: map[string]string{}}
}

// SetInstType filters by instrument type (SPOT/SWAP/FUTURES).
func (s *GetMMInstrumentTypesService) SetInstType(instType InstType) *GetMMInstrumentTypesService {
	s.params["instType"] = string(instType)
	return s
}

// SetInstFamily filters by instrument family (requires instType).
func (s *GetMMInstrumentTypesService) SetInstFamily(instFamily string) *GetMMInstrumentTypesService {
	s.params["instFamily"] = instFamily
	return s
}

// SetInstId filters by a single instrument id.
func (s *GetMMInstrumentTypesService) SetInstId(instId string) *GetMMInstrumentTypesService {
	s.params["instId"] = instId
	return s
}

func (s *GetMMInstrumentTypesService) Do(ctx context.Context) ([]MMInstrumentType, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/mm-instrument-types", s.params)
	return request.DoList[MMInstrumentType](req)
}

// MMInstrumentType is one instrument's MM-program classification. PairType is a
// free-form tier label (e.g. "Type A", "Type B-Crypto", "Type B-TradFi", "FULL").
type MMInstrumentType struct {
	InstrumentType InstType `json:"instType"`
	InstrumentID   string   `json:"instId"`
	PairType       string   `json:"pairType"`
}

// MarketDataModule selects which historical dataset the market-data-history
// endpoint lists download links for.
type MarketDataModule string

const (
	MarketDataModuleTrades      MarketDataModule = "1"  // tick-by-tick trade history
	MarketDataModuleCandles1m   MarketDataModule = "2"  // 1-minute candlesticks
	MarketDataModuleFundingRate MarketDataModule = "3"  // funding rate
	MarketDataModuleBooks400    MarketDataModule = "4"  // 400-level order book
	MarketDataModuleBooks5000   MarketDataModule = "5"  // 5000-level order book (from 2025-11-01)
	MarketDataModuleBooks50     MarketDataModule = "6"  // 50-level order book (being deprecated; use 4/5)
	MarketDataModuleBorrowRate  MarketDataModule = "11" // borrowing rate
)

// MarketDataAggrType is the file granularity of a historical market-data query.
type MarketDataAggrType string

const (
	MarketDataAggrDaily   MarketDataAggrType = "daily"
	MarketDataAggrMonthly MarketDataAggrType = "monthly"
)

// GetMarketDataHistoryService -- GET /api/v5/public/market-data-history (public)
//
// Returns download links for OKX's historical market-data archives (trades,
// 1m candles, funding rates, order books, borrowing rates) over a date range.
//
// Only the date part (yyyy-mm-dd) of begin/end is used and both ends are
// inclusive; timestamps are interpreted in UTC+0 for the order-book modules
// (4/5/6) and UTC+8 for all others. Since 2026-08-06 the maximum range is 10
// days for daily and 10 months for monthly (previously 20 of each); when the
// query exceeds the record limit the data closest to end is returned. Files are
// listed newest first, and are typically published at T+2 (T+3 for order
// books).
type GetMarketDataHistoryService struct {
	c      *Client
	params map[string]string
}

// NewGetMarketDataHistoryService builds the query. module selects the dataset,
// instType the instrument type, aggrType the daily/monthly file granularity,
// and begin/end the (inclusive) date range. Pass the instruments via
// SetInstIdList (SPOT) or SetInstFamilyList (non-SPOT).
func (c *Client) NewGetMarketDataHistoryService(module MarketDataModule, instType InstType, aggrType MarketDataAggrType, begin, end time.Time) *GetMarketDataHistoryService {
	return &GetMarketDataHistoryService{c: c, params: map[string]string{
		"module":       string(module),
		"instType":     string(instType),
		"dateAggrType": string(aggrType),
		"begin":        strconv.FormatInt(begin.UnixMilli(), 10),
		"end":          strconv.FormatInt(end.UnixMilli(), 10),
	}}
}

// SetInstIdList selects up to 10 instrument ids, or the single value "ANY" for
// all of them. Only applicable when instType is SPOT; "ANY" is only supported
// for modules 1/2/3/11 with daily aggregation.
func (s *GetMarketDataHistoryService) SetInstIdList(instIds ...string) *GetMarketDataHistoryService {
	s.params["instIdList"] = strings.Join(instIds, ",")
	return s
}

// SetInstFamilyList selects up to 10 instrument families, or the single value
// "ANY" for all of them. Only applicable when instType is not SPOT; at most one
// family is allowed for module 6 with instType OPTION, and "ANY" is only
// supported for modules 1/2/3/11 with daily aggregation.
func (s *GetMarketDataHistoryService) SetInstFamilyList(instFamilies ...string) *GetMarketDataHistoryService {
	s.params["instFamilyList"] = strings.Join(instFamilies, ",")
	return s
}

func (s *GetMarketDataHistoryService) Do(ctx context.Context) (*MarketDataHistory, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/market-data-history", s.params)
	return request.DoOne[MarketDataHistory](req)
}

// MarketDataHistory is one historical market-data query result: the matching
// archive groups and their combined size.
type MarketDataHistory struct {
	DateAggrType MarketDataAggrType        `json:"dateAggrType"`
	TotalSizeMB  decimal.Decimal           `json:"totalSizeMB"`
	Details      []MarketDataHistoryDetail `json:"details"`
	Timestamp    time.Time                 `json:"ts,format:unixmilli"`
}

// MarketDataHistoryDetail is one instrument's (or family's) archive group within
// the queried range.
type MarketDataHistoryDetail struct {
	InstrumentType   InstType                `json:"instType"`
	InstrumentID     string                  `json:"instId"`
	InstrumentFamily string                  `json:"instFamily"`
	Currency         string                  `json:"ccy"`
	DateRangeStart   time.Time               `json:"dateRangeStart,format:unixmilli"`
	DateRangeEnd     time.Time               `json:"dateRangeEnd,format:unixmilli"`
	GroupSizeMB      decimal.Decimal         `json:"groupSizeMB"`
	GroupDetails     []MarketDataHistoryFile `json:"groupDetails"`
}

// MarketDataHistoryFile is a single downloadable archive file.
type MarketDataHistoryFile struct {
	Filename      string          `json:"filename"`
	DateTimestamp time.Time       `json:"dateTs,format:unixmilli"`
	SizeMB        decimal.Decimal `json:"sizeMB"`
	URL           string          `json:"url"`
}

// GetDeltaHedgeCurrenciesService -- GET /api/v5/public/delta-hedge-currencies (public)
//
// Returns the delta-hedge currency mapping: tokenized assets that track the same
// underlying asset as another currency and are therefore delta-equivalent for
// hedging (e.g. AAPL/XAAPL, ETH/BETH, SOL/OKSOL, XAU/XAUT). With no filter it
// lists every mapped underlying.
type GetDeltaHedgeCurrenciesService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetDeltaHedgeCurrenciesService() *GetDeltaHedgeCurrenciesService {
	return &GetDeltaHedgeCurrenciesService{c: c, params: map[string]string{}}
}

// SetCcy filters by the underlying currency (the "ccy" side of the mapping,
// e.g. "ETH"); passing a hedge currency such as "BETH" returns no rows.
func (s *GetDeltaHedgeCurrenciesService) SetCcy(ccy string) *GetDeltaHedgeCurrenciesService {
	s.params["ccy"] = ccy
	return s
}

func (s *GetDeltaHedgeCurrenciesService) Do(ctx context.Context) ([]DeltaHedgeCurrency, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/delta-hedge-currencies", s.params)
	return request.DoList[DeltaHedgeCurrency](req)
}

// DeltaHedgeCurrency maps one underlying currency to the tokenized currencies
// that share its underlying asset and hedge it one-for-one.
type DeltaHedgeCurrency struct {
	Currency        string   `json:"ccy"`
	HedgeCurrencies []string `json:"hedgeCcy"`
}

// GetCorporateActionsService -- GET /api/v5/public/corporate-actions (public)
//
// Returns the corporate action events (cash dividends, stock splits, reverse
// stock splits, stock dividends, spinoffs) of the stocks underlying OKX's
// stock-backed instruments: planned cutover time, processing status and the
// trading state of every affected instrument. With no filter it lists events
// across all underlyings. Rate limit: 1 request per 2 seconds per IP.
//
// The response is modeled on what the live API returns, which differs from
// the official docs as of 2026-11-12: the data element is a page envelope
// (dataStatus/dataAsOf/nextAfter) wrapping the events, the ticker is
// reported as "underlying", the cutover time as RFC 3339 "plannedCutoverAt"
// (not millisecond "cutoverTime"), eventVersion is a JSON number and
// cashDividend is a display string such as "USD 0.27 / share" (not an object).
type GetCorporateActionsService struct {
	c      *Client
	params map[string]string
}

func (c *Client) NewGetCorporateActionsService() *GetCorporateActionsService {
	return &GetCorporateActionsService{c: c, params: map[string]string{}}
}

// SetTicker filters by underlying stock ticker, e.g. "AAPL". Mutually
// exclusive with SetInstId.
func (s *GetCorporateActionsService) SetTicker(ticker string) *GetCorporateActionsService {
	s.params["ticker"] = ticker
	return s
}

// SetInstId filters by instrument id, e.g. "AAPL-USDT-SWAP". OKX resolves the
// instrument's underlying stock and returns that stock's events, so each
// event's Instruments may list other related instruments too. Mutually
// exclusive with SetTicker.
func (s *GetCorporateActionsService) SetInstId(instId string) *GetCorporateActionsService {
	s.params["instId"] = instId
	return s
}

// SetLimit caps the number of events returned (max 100, default 20).
func (s *GetCorporateActionsService) SetLimit(limit int) *GetCorporateActionsService {
	s.params["limit"] = strconv.Itoa(limit)
	return s
}

// SetAfter fetches the next page. Pass the NextAfter cursor of the previous
// page; the live API rejects a bare caEventId here (code 50005) although the
// docs describe one.
func (s *GetCorporateActionsService) SetAfter(after string) *GetCorporateActionsService {
	s.params["after"] = after
	return s
}

// SetBefore paginates to newer events. The docs describe a caEventId; the
// live API currently ignores the parameter.
func (s *GetCorporateActionsService) SetBefore(before string) *GetCorporateActionsService {
	s.params["before"] = before
	return s
}

func (s *GetCorporateActionsService) Do(ctx context.Context) (*CorporateActions, error) {
	req := request.Get(ctx, s.c, "/api/v5/public/corporate-actions", s.params)
	return request.DoOne[CorporateActions](req)
}

// CorporateActions is one page of corporate action events.
type CorporateActions struct {
	DataStatus string    `json:"dataStatus"` // e.g. "SUCCESS"
	DataAsOf   time.Time `json:"dataAsOf,format:RFC3339"`
	// NextAfter is the cursor for SetAfter; empty on the last page.
	NextAfter string                 `json:"nextAfter"`
	Events    []CorporateActionEvent `json:"events"`
}

// CorporateActionEvent is a single corporate action of an underlying stock
// and the OKX instruments it affects.
type CorporateActionEvent struct {
	EventID string `json:"caEventId"`
	// EventVersion is incremented whenever the event's details are updated.
	EventVersion      int    `json:"eventVersion"`
	Underlying        string `json:"underlying"` // stock ticker, e.g. "AAPL"
	BloombergGlobalID string `json:"bbGlobalId"`
	Exchange          string `json:"exchange"` // listing exchange MIC code, e.g. "XNGS"
	// ActionType is CASH_DIVIDEND, STOCK_SPLIT, REVERSE_STOCK_SPLIT,
	// STOCK_DIVIDEND or SPINOFF.
	ActionType string `json:"actionType"`
	// Class is the corporate action classification: the docs list
	// PREDICTABLE/UNPREDICTABLE; live cash dividends report DIVIDEND.
	Class string `json:"caClass"`
	// DividendSize is PENDING, SMALL, MEDIUM or LARGE (cash dividends only).
	DividendSize string `json:"dividendSize"`
	// CashDividend is the per-share dividend as display text, e.g.
	// "USD 0.27 / share" (cash dividends only).
	CashDividend string `json:"cashDividend"`
	// RatioFrom and RatioTo are the split ratio of stock-split actions, per
	// the docs; not yet observed live.
	RatioFrom decimal.Decimal `json:"ratioFrom"`
	RatioTo   decimal.Decimal `json:"ratioTo"`
	// Status is the processing status. The docs list upcoming, scheduled,
	// preparing, pre_pause, progressing and completed; live values are
	// upper-case (e.g. "SCHEDULED").
	Status           string                      `json:"status"`
	PlannedCutoverAt time.Time                   `json:"plannedCutoverAt,format:RFC3339"`
	Instruments      []CorporateActionInstrument `json:"instruments"`
}

// CorporateActionInstrument is an OKX instrument affected by a corporate
// action and its current trading state: live, rebase, post_only or suspend.
type CorporateActionInstrument struct {
	InstrumentID string `json:"instId"`
	State        string `json:"state"`
}
