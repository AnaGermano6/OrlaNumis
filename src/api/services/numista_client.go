package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/briandenicola/ancient-coins-api/models"
)

const (
	defaultNumistaBaseURL = "https://api.numista.com/v3"
	numistaResponseLimit  = 1 << 20
	// The issuer list (every country and authority, ~12k entries) is far
	// larger than any other response.
	numistaIssuersResponseLimit = 8 << 20
	numistaIssuersTimeout       = 30 * time.Second
	numistaRetryMinDelay        = 100 * time.Millisecond
	numistaRetryMaxDelay        = 300 * time.Millisecond
)

type NumistaErrorKind string

const (
	NumistaErrorInvalidRequest    NumistaErrorKind = "invalid_request"
	NumistaErrorUnauthorized      NumistaErrorKind = "unauthorized"
	NumistaErrorQuotaLimited      NumistaErrorKind = "quota_limited"
	NumistaErrorTimeout           NumistaErrorKind = "timeout"
	NumistaErrorUnavailable       NumistaErrorKind = "unavailable"
	NumistaErrorMalformedResponse NumistaErrorKind = "malformed_response"
	NumistaErrorCancelled         NumistaErrorKind = "cancelled"
	NumistaErrorUnconfigured      NumistaErrorKind = "unconfigured"
)

type NumistaError struct {
	Kind              NumistaErrorKind
	RetryAfterSeconds *int
}

func (e *NumistaError) Error() string {
	return "Numista request failed: " + string(e.Kind)
}

type NumistaClient interface {
	Search(ctx context.Context, query string, limit int) ([]models.NumistaCandidate, error)
	Detail(ctx context.Context, id int) (models.NumistaCandidate, error)
}

type NumistaClientOperation struct {
	Attempts   int
	RetryCount int
}

type numistaOperationRecorder struct {
	attempts atomic.Int32
}

type numistaOperationRecorderKey struct{}

func withNumistaOperationRecorder(ctx context.Context) (context.Context, *numistaOperationRecorder) {
	recorder := &numistaOperationRecorder{}
	return context.WithValue(ctx, numistaOperationRecorderKey{}, recorder), recorder
}

type numistaBackgroundKey struct{}

// WithNumistaBackground marks the requests nobody is waiting for (the
// catalogue, market values): they are not made once the month's quota runs low.
func WithNumistaBackground(ctx context.Context) context.Context {
	return context.WithValue(ctx, numistaBackgroundKey{}, true)
}

func numistaBackground(ctx context.Context) bool {
	background, _ := ctx.Value(numistaBackgroundKey{}).(bool)
	return background
}

// NumistaUsageRecorder counts the requests made with each key (slot 1 the
// first, 2 the reserve) and tells which key a request may use: none while
// Numista refuses it for its quota, a key with another after it until its
// quota is used up, and the last in the background until its share.
type NumistaUsageRecorder interface {
	Record(slot int, kind string, background bool)
	Refused(slot int, retryAfter time.Duration)
	RefusingUntil(slot int) time.Time
	Usable(slot, last int, background bool) bool
}

// numistaRequestKind tells what a request path asks for, as the monthly
// count tells requests apart.
func numistaRequestKind(path string) string {
	route, _, _ := strings.Cut(path, "?")
	parts := strings.Split(strings.Trim(route, "/"), "/")
	switch {
	case parts[0] != "types":
		return models.NumistaRequestOther
	case len(parts) == 1:
		return models.NumistaRequestSearch
	case len(parts) == 2:
		return models.NumistaRequestType
	case len(parts) == 3 && parts[2] == "issues":
		return models.NumistaRequestIssues
	case len(parts) == 5 && parts[4] == "prices":
		return models.NumistaRequestPrices
	}
	return models.NumistaRequestOther
}

func recordNumistaAttempt(ctx context.Context) {
	if recorder, ok := ctx.Value(numistaOperationRecorderKey{}).(*numistaOperationRecorder); ok {
		recorder.attempts.Add(1)
	}
}

func (r *numistaOperationRecorder) Result() NumistaClientOperation {
	attempts := int(r.attempts.Load())
	retries := attempts - 1
	if retries < 0 {
		retries = 0
	}
	return NumistaClientOperation{Attempts: attempts, RetryCount: retries}
}

type NumistaClientConfig struct {
	BaseURL    string
	HTTPClient *http.Client
	// APIKeys are the keys in the order they are used (the first, then the
	// reserve), "" where one is not set; APIKey is a single key's.
	APIKeys       func() []string
	APIKey        func() string
	SearchTimeout func() time.Duration
	DetailTimeout func() time.Duration
	RetryJitter   func(minimum, maximum time.Duration) time.Duration
	RetrySleeper  func(context.Context, time.Duration) error
}

type HTTPNumistaClient struct {
	baseURL       string
	client        *http.Client
	apiKeys       func() []string
	searchTimeout func() time.Duration
	detailTimeout func() time.Duration
	retryJitter   func(minimum, maximum time.Duration) time.Duration
	retrySleeper  func(context.Context, time.Duration) error
	usage         NumistaUsageRecorder
}

// WithUsage counts every request made against the monthly quota.
func (c *HTTPNumistaClient) WithUsage(usage NumistaUsageRecorder) *HTTPNumistaClient {
	c.usage = usage
	return c
}

func NewHTTPNumistaClient(config NumistaClientConfig) (*HTTPNumistaClient, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(config.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultNumistaBaseURL
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, errors.New("invalid Numista base URL")
	}
	if config.HTTPClient == nil {
		config.HTTPClient = &http.Client{}
	}
	if config.APIKeys == nil {
		single := config.APIKey
		if single == nil {
			single = func() string { return "" }
		}
		config.APIKeys = func() []string { return []string{single()} }
	}
	if config.SearchTimeout == nil {
		config.SearchTimeout = func() time.Duration { return 4 * time.Second }
	}
	if config.DetailTimeout == nil {
		config.DetailTimeout = func() time.Duration { return 3 * time.Second }
	}
	if config.RetryJitter == nil {
		config.RetryJitter = func(minimum, maximum time.Duration) time.Duration {
			return minimum + time.Duration(rand.Int64N(int64(maximum-minimum)+1))
		}
	}
	if config.RetrySleeper == nil {
		config.RetrySleeper = sleepForNumistaRetry
	}
	return &HTTPNumistaClient{
		baseURL: baseURL, client: config.HTTPClient, apiKeys: config.APIKeys,
		searchTimeout: config.SearchTimeout, detailTimeout: config.DetailTimeout,
		retryJitter: config.RetryJitter, retrySleeper: config.RetrySleeper,
	}, nil
}

func (c *HTTPNumistaClient) Search(ctx context.Context, query string, limit int) ([]models.NumistaCandidate, error) {
	values := url.Values{}
	values.Set("q", query)
	values.Set("category", "coin")
	values.Set("count", strconv.Itoa(limit))
	values.Set("lang", "en")
	body, err := c.get(ctx, "/types?"+values.Encode(), c.searchTimeout())
	if err != nil {
		return nil, err
	}
	var response providerSearchResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, &NumistaError{Kind: NumistaErrorMalformedResponse}
	}
	candidates := make([]models.NumistaCandidate, 0, len(response.Types))
	for position, item := range response.Types {
		candidate, ok := mapProviderType(item, position)
		if ok {
			candidates = append(candidates, candidate)
		}
	}
	return candidates, nil
}

func (c *HTTPNumistaClient) Detail(ctx context.Context, id int) (models.NumistaCandidate, error) {
	if id <= 0 || id > models.NumistaMaxID {
		return models.NumistaCandidate{}, &NumistaError{Kind: NumistaErrorInvalidRequest}
	}
	body, err := c.get(ctx, "/types/"+strconv.Itoa(id), c.detailTimeout())
	if err != nil {
		return models.NumistaCandidate{}, err
	}
	var item providerType
	if err := json.Unmarshal(body, &item); err != nil {
		return models.NumistaCandidate{}, &NumistaError{Kind: NumistaErrorMalformedResponse}
	}
	candidate, ok := mapProviderType(item, 0)
	if !ok || candidate.ID != id {
		return models.NumistaCandidate{}, &NumistaError{Kind: NumistaErrorMalformedResponse}
	}
	candidate.EnrichmentState = models.NumistaEnrichmentEnriched
	return candidate, nil
}

// Issues returns the raw JSON list of a type's issues (years and mint marks).
func (c *HTTPNumistaClient) Issues(ctx context.Context, typeID int) ([]byte, error) {
	if typeID <= 0 || typeID > models.NumistaMaxID {
		return nil, &NumistaError{Kind: NumistaErrorInvalidRequest}
	}
	return c.get(ctx, "/types/"+strconv.Itoa(typeID)+"/issues", c.detailTimeout())
}

// IssuePrices returns the raw JSON of Numista's estimated prices per grade for
// one issue, in the given ISO 4217 currency.
func (c *HTTPNumistaClient) IssuePrices(ctx context.Context, typeID, issueID int, currency string) ([]byte, error) {
	if typeID <= 0 || typeID > models.NumistaMaxID || issueID <= 0 || issueID > models.NumistaMaxID {
		return nil, &NumistaError{Kind: NumistaErrorInvalidRequest}
	}
	path := fmt.Sprintf("/types/%d/issues/%d/prices?currency=%s", typeID, issueID, url.QueryEscape(currency))
	return c.get(ctx, path, c.detailTimeout())
}

// NumistaTypeSearch filters a catalogue search. Query, Issuer or a catalogue
// reference (Catalogue and Number) is required.
type NumistaTypeSearch struct {
	Query  string
	Issuer string
	// Catalogue is Numista's ID of a reference catalogue (e.g. 3 for KM);
	// Number is the coin's number in it (e.g. "84").
	Catalogue int
	Number    string
	Year      int
	Page      int
	Count     int
	Lang      string
	// Category is "banknote" for banknotes, "exonumia" for exonumia (the
	// 0 euro souvenir notes); coins otherwise.
	Category string
}

// SearchTypes returns the raw JSON of a coin (or banknote) catalogue search.
func (c *HTTPNumistaClient) SearchTypes(ctx context.Context, search NumistaTypeSearch) ([]byte, error) {
	values := url.Values{}
	if search.Query != "" {
		values.Set("q", search.Query)
	}
	if search.Issuer != "" {
		values.Set("issuer", search.Issuer)
	}
	if search.Catalogue > 0 && search.Number != "" {
		values.Set("catalogue", strconv.Itoa(search.Catalogue))
		values.Set("number", search.Number)
	}
	if search.Year != 0 {
		values.Set("year", strconv.Itoa(search.Year))
	}
	category := models.CoinKindCoin
	if search.Category == models.CoinKindBanknote || search.Category == models.NumistaCategoryExonumia {
		category = search.Category
	}
	values.Set("category", category)
	values.Set("page", strconv.Itoa(max(search.Page, 1)))
	values.Set("count", strconv.Itoa(search.Count))
	values.Set("lang", search.Lang)
	return c.get(ctx, "/types?"+values.Encode(), c.searchTimeout())
}

// TypeDetail returns the raw JSON of one catalogue type in the given language.
func (c *HTTPNumistaClient) TypeDetail(ctx context.Context, typeID int, lang string) ([]byte, error) {
	if typeID <= 0 || typeID > models.NumistaMaxID {
		return nil, &NumistaError{Kind: NumistaErrorInvalidRequest}
	}
	return c.get(ctx, "/types/"+strconv.Itoa(typeID)+"?lang="+url.QueryEscape(lang), c.detailTimeout())
}

// Issuers returns the raw JSON list of every issuer (country or authority).
func (c *HTTPNumistaClient) Issuers(ctx context.Context, lang string) ([]byte, error) {
	return c.getLimited(ctx, "/issuers?lang="+url.QueryEscape(lang), numistaIssuersTimeout, numistaIssuersResponseLimit)
}

func (c *HTTPNumistaClient) get(ctx context.Context, path string, timeout time.Duration) ([]byte, error) {
	return c.getLimited(ctx, path, timeout, numistaResponseLimit)
}

// getLimited asks Numista with the first key a request may use: the next
// one when Numista refuses a key's request for its quota, or its month's
// quota is used up; when none may, the request fails as Numista's quota
// would.
func (c *HTTPNumistaClient) getLimited(ctx context.Context, path string, timeout time.Duration, limit int) ([]byte, error) {
	keys := c.apiKeys()
	last := 0
	for i, key := range keys {
		if strings.TrimSpace(key) != "" {
			last = i + 1
		}
	}
	if last == 0 {
		return nil, &NumistaError{Kind: NumistaErrorUnconfigured}
	}
	var refusal error = &NumistaError{Kind: NumistaErrorQuotaLimited}
	for i, key := range keys {
		slot, key := i+1, strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if c.usage != nil {
			// Numista refused this key's request for its quota a moment ago:
			// asking again now would only be refused, and counted.
			if until := c.usage.RefusingUntil(slot); !until.IsZero() {
				seconds := max(1, int(time.Until(until).Seconds()))
				refusal = &NumistaError{Kind: NumistaErrorQuotaLimited, RetryAfterSeconds: &seconds}
				continue
			}
			if !c.usage.Usable(slot, last, numistaBackground(ctx)) {
				continue
			}
		}
		body, err := c.send(ctx, path, timeout, limit, key, slot)
		var numistaErr *NumistaError
		if errors.As(err, &numistaErr) && numistaErr.Kind == NumistaErrorQuotaLimited && slot < last {
			// The next key may still be answered.
			refusal = err
			continue
		}
		return body, err
	}
	return nil, refusal
}

// send asks Numista with one key (slot its place), once more after a
// failure worth trying again.
func (c *HTTPNumistaClient) send(ctx context.Context, path string, timeout time.Duration, limit int, apiKey string, slot int) ([]byte, error) {
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, c.baseURL+path, nil)
		if err != nil {
			return nil, &NumistaError{Kind: NumistaErrorInvalidRequest}
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Numista-API-Key", apiKey)
		recordNumistaAttempt(ctx)
		if c.usage != nil {
			c.usage.Record(slot, numistaRequestKind(path), numistaBackground(ctx))
		}
		resp, err := c.client.Do(req)
		if err != nil {
			if requestCtx.Err() != nil {
				return nil, contextNumistaError(ctx, requestCtx)
			}
			if attempt == 0 && isRetryableNumistaTransportError(err) {
				if err := c.waitForRetry(requestCtx); err != nil {
					return nil, contextNumistaError(ctx, requestCtx)
				}
				continue
			}
			return nil, &NumistaError{Kind: NumistaErrorUnavailable}
		}

		body, readErr := readNumistaBody(resp.Body, limit)
		resp.Body.Close()
		if readErr != nil {
			return nil, &NumistaError{Kind: NumistaErrorMalformedResponse}
		}
		if resp.StatusCode == http.StatusOK {
			return body, nil
		}
		if attempt == 0 && isRetryableNumistaStatus(resp.StatusCode) {
			if err := c.waitForRetry(requestCtx); err != nil {
				return nil, contextNumistaError(ctx, requestCtx)
			}
			continue
		}
		err = mapNumistaStatus(resp.StatusCode, resp.Header.Get("Retry-After"))
		var numistaErr *NumistaError
		if c.usage != nil && errors.As(err, &numistaErr) && numistaErr.Kind == NumistaErrorQuotaLimited {
			retryAfter := time.Duration(0)
			if numistaErr.RetryAfterSeconds != nil {
				retryAfter = time.Duration(*numistaErr.RetryAfterSeconds) * time.Second
			}
			c.usage.Refused(slot, retryAfter)
		}
		return nil, err
	}
	return nil, &NumistaError{Kind: NumistaErrorUnavailable}
}

func isRetryableNumistaTransportError(err error) bool {
	return errors.Is(err, syscall.ECONNRESET)
}

func readNumistaBody(body io.Reader, limit int) ([]byte, error) {
	limited := io.LimitReader(body, int64(limit)+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, errors.New("Numista response exceeded limit")
	}
	return data, nil
}

func contextNumistaError(parent, request context.Context) error {
	if errors.Is(parent.Err(), context.Canceled) {
		return &NumistaError{Kind: NumistaErrorCancelled}
	}
	if errors.Is(request.Err(), context.DeadlineExceeded) {
		return &NumistaError{Kind: NumistaErrorTimeout}
	}
	return &NumistaError{Kind: NumistaErrorCancelled}
}

func (c *HTTPNumistaClient) waitForRetry(ctx context.Context) error {
	delay := c.retryJitter(numistaRetryMinDelay, numistaRetryMaxDelay)
	if delay < numistaRetryMinDelay {
		delay = numistaRetryMinDelay
	}
	if delay > numistaRetryMaxDelay {
		delay = numistaRetryMaxDelay
	}
	return c.retrySleeper(ctx, delay)
}

func sleepForNumistaRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func isRetryableNumistaStatus(status int) bool {
	return status == http.StatusBadGateway || status == http.StatusServiceUnavailable || status == http.StatusGatewayTimeout
}

func mapNumistaStatus(status int, retryAfter string) error {
	switch status {
	case http.StatusBadRequest:
		return &NumistaError{Kind: NumistaErrorInvalidRequest}
	case http.StatusUnauthorized, http.StatusForbidden:
		return &NumistaError{Kind: NumistaErrorUnauthorized}
	case http.StatusTooManyRequests:
		return &NumistaError{Kind: NumistaErrorQuotaLimited, RetryAfterSeconds: parseRetryAfter(retryAfter)}
	default:
		return &NumistaError{Kind: NumistaErrorUnavailable}
	}
}

func parseRetryAfter(value string) *int {
	seconds, err := strconv.Atoi(strings.TrimSpace(value))
	if err == nil && seconds > 0 {
		return &seconds
	}
	if retryAt, err := http.ParseTime(value); err == nil {
		seconds = int(time.Until(retryAt).Seconds())
		if seconds > 0 {
			return &seconds
		}
	}
	return nil
}

type providerSearchResponse struct {
	Types []providerType `json:"types"`
}

type providerType struct {
	ID               int             `json:"id"`
	Title            string          `json:"title"`
	Issuer           json.RawMessage `json:"issuer"`
	MinYear          json.RawMessage `json:"min_year"`
	MaxYear          json.RawMessage `json:"max_year"`
	ObverseThumbnail json.RawMessage `json:"obverse_thumbnail"`
	ReverseThumbnail json.RawMessage `json:"reverse_thumbnail"`
	Value            json.RawMessage `json:"value"`
	Composition      json.RawMessage `json:"composition"`
	Mints            json.RawMessage `json:"mints"`
	Obverse          json.RawMessage `json:"obverse"`
	Reverse          json.RawMessage `json:"reverse"`
}

type providerName struct {
	Name string `json:"name"`
}

type providerText struct {
	Text string `json:"text"`
}

type providerSide struct {
	Inscription string `json:"inscription"`
}

func mapProviderType(item providerType, position int) (models.NumistaCandidate, bool) {
	title := boundedProviderText(item.Title, 500)
	if item.ID <= 0 || item.ID > models.NumistaMaxID || title == "" {
		return models.NumistaCandidate{}, false
	}
	minYear := optionalProviderInt(item.MinYear)
	maxYear := optionalProviderInt(item.MaxYear)
	if minYear != nil && maxYear != nil && *minYear > *maxYear {
		minYear, maxYear = nil, nil
	}
	canonicalURL, _ := models.CanonicalNumistaURL(item.ID)
	candidate := models.NumistaCandidate{
		ID: item.ID, CanonicalURL: canonicalURL, Title: title,
		MinYear: minYear, MaxYear: maxYear, YearDisplay: formatNumistaYears(minYear, maxYear),
		ObverseThumbnail: safeNumistaImageURL(optionalProviderString(item.ObverseThumbnail)),
		ReverseThumbnail: safeNumistaImageURL(optionalProviderString(item.ReverseThumbnail)),
		ProviderPosition: position, EnrichmentState: models.NumistaEnrichmentNotRequested,
	}
	if issuer, ok := optionalProviderObject[providerName](item.Issuer); ok {
		candidate.Issuer = boundedProviderText(issuer.Name, 200)
	}
	if value, ok := optionalProviderObject[providerText](item.Value); ok {
		candidate.Denomination = boundedProviderText(value.Text, 100)
	}
	if composition, ok := optionalProviderObject[providerText](item.Composition); ok {
		candidate.Material = boundedProviderText(composition.Text, 100)
	}
	for _, mint := range optionalProviderArray[providerName](item.Mints) {
		if candidate.Mint = boundedProviderText(mint.Name, 200); candidate.Mint != "" {
			break
		}
	}
	if obverse, ok := optionalProviderObject[providerSide](item.Obverse); ok {
		candidate.ObverseInscription = boundedProviderText(obverse.Inscription, 500)
	}
	if reverse, ok := optionalProviderObject[providerSide](item.Reverse); ok {
		candidate.ReverseInscription = boundedProviderText(reverse.Inscription, 500)
	}
	return candidate, true
}

func optionalProviderObject[T any](raw json.RawMessage) (T, bool) {
	var value T
	if len(raw) == 0 || string(raw) == "null" || json.Unmarshal(raw, &value) != nil {
		return value, false
	}
	return value, true
}

func optionalProviderArray[T any](raw json.RawMessage) []T {
	var items []json.RawMessage
	if json.Unmarshal(raw, &items) != nil {
		return nil
	}
	values := make([]T, 0, len(items))
	for _, item := range items {
		if value, ok := optionalProviderObject[T](item); ok {
			values = append(values, value)
		}
	}
	return values
}

func optionalProviderString(raw json.RawMessage) string {
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return ""
	}
	return value
}

func optionalProviderInt(raw json.RawMessage) *int {
	var value int
	if json.Unmarshal(raw, &value) != nil {
		return nil
	}
	return &value
}

func safeNumistaImageURL(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return ""
	}
	return parsed.String()
}

func boundedProviderText(value string, max int) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) > max {
		runes = runes[:max]
	}
	return string(runes)
}

func formatNumistaYears(minYear, maxYear *int) string {
	if minYear == nil && maxYear == nil {
		return ""
	}
	format := func(year int) string {
		if year < 0 {
			return fmt.Sprintf("%d BCE", -year)
		}
		return fmt.Sprintf("%d CE", year)
	}
	if minYear == nil {
		return format(*maxYear)
	}
	if maxYear == nil || *minYear == *maxYear {
		return format(*minYear)
	}
	return format(*minYear) + "–" + format(*maxYear)
}
