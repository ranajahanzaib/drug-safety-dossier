package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"pharmalens/internal/storage"
)

type Drug struct {
	Name     string `json:"name"`
	Category string `json:"category"`
}
type Source struct {
	Source          string          `json:"source"`
	URL             string          `json:"url"`
	RetrievedAt     string          `json:"retrievedAt"`
	Count           *int64          `json:"count,omitempty"`
	Status          string          `json:"status"`
	SnapshotID      string          `json:"snapshotId,omitempty"`
	ContentHash     string          `json:"contentHash,omitempty"`
	Stale           bool            `json:"stale"`
	StorageError    string          `json:"storageError,omitempty"`
	SourceUpdatedAt string          `json:"sourceUpdatedAt,omitempty"`
	Data            json.RawMessage `json:"data,omitempty"`
	Error           string          `json:"error,omitempty"`
}
type Dossier struct {
	Drug        Drug              `json:"drug"`
	GeneratedAt string            `json:"generatedAt"`
	Sources     map[string]Source `json:"sources"`
}
type FDAResponse struct {
	Meta struct {
		LastUpdated string `json:"last_updated"`
		Results     struct {
			Total int64 `json:"total"`
		} `json:"results"`
	} `json:"meta"`
	Results json.RawMessage `json:"results"`
	Error   struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

var catalog []Drug
var slugRE = regexp.MustCompile(`^[a-z0-9-]{2,80}$`)
var httpClient = &http.Client{Timeout: 28 * time.Second}
var snapshotStore storage.Store
var sourceCacheTTL = 15 * time.Minute

func main() {
	path := os.Getenv("CATALOG_PATH")
	if path == "" {
		path = "datasets/drug-catalog/catalog.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		slog.Error("load catalog", "error", err)
		os.Exit(1)
	}
	if err = json.Unmarshal(raw, &catalog); err != nil {
		slog.Error("parse catalog", "error", err)
		os.Exit(1)
	}
	snapshotDir := os.Getenv("SNAPSHOT_DIR")
	if snapshotDir == "" {
		snapshotDir = "data/snapshots"
	}
	snapshotStore, err = storage.NewFileStore(snapshotDir)
	if err != nil {
		slog.Error("initialize source snapshot store", "error", err)
		os.Exit(1)
	}
	if ttl := os.Getenv("SOURCE_CACHE_TTL"); ttl != "" {
		parsed, parseErr := time.ParseDuration(ttl)
		if parseErr != nil || parsed <= 0 {
			slog.Error("invalid SOURCE_CACHE_TTL", "value", ttl)
			os.Exit(1)
		}
		sourceCacheTTL = parsed
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, 200, map[string]any{"status": "ok", "catalogSize": len(catalog)})
	})
	mux.HandleFunc("GET /api/drugs", listDrugs)
	mux.HandleFunc("GET /api/dossier/{slug}", getDossier)
	mux.HandleFunc("GET /api/sources/status", sourceStatus)
	registerLabelRoutes(mux)
	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	slog.Info("PharmaLens API listening", "addr", addr, "catalog", len(catalog))
	if err := http.ListenAndServe(addr, logging(mux)); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
func listDrugs(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	out := make([]Drug, 0, len(catalog))
	for _, d := range catalog {
		if q == "" || strings.Contains(strings.ToLower(d.Name), q) || strings.Contains(strings.ToLower(d.Category), q) {
			out = append(out, d)
		}
	}
	writeJSON(w, 200, out)
}
func getDossier(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !slugRE.MatchString(slug) {
		writeJSON(w, 400, map[string]string{"error": "invalid drug slug"})
		return
	}
	var drug *Drug
	for i := range catalog {
		if strings.ToLower(strings.ReplaceAll(catalog[i].Name, " ", "-")) == slug {
			drug = &catalog[i]
			break
		}
	}
	if drug == nil {
		writeJSON(w, 404, map[string]string{"error": "drug not found in configured catalog"})
		return
	}
	period := r.URL.Query().Get("period")
	years := 5
	if period == "12 months" {
		years = 1
	} else if period == "3 years" {
		years = 3
	}
	from := time.Now().UTC().AddDate(-years, 0, 0).Format("20060102")
	to := time.Now().UTC().Format("20060102")
	name := strings.ToUpper(drug.Name)
	safe := `"` + name + `"`
	key := os.Getenv("OPENFDA_API_KEY")
	base := "https://api.fda.gov/drug/"
	query := url.Values{}
	query.Set("search", "patient.drug.medicinalproduct:"+safe+" AND receivedate:["+from+" TO "+to+"]")
	query.Set("count", "patient.reaction.reactionmeddrapt.exact")
	query.Set("limit", "10")
	if key != "" {
		query.Set("api_key", key)
	}
	labelQ := url.Values{}
	labelQ.Set("search", "openfda.generic_name.exact:"+safe)
	labelQ.Set("limit", "5")
	if key != "" {
		labelQ.Set("api_key", key)
	}
	recallQ := url.Values{}
	recallQ.Set("search", "openfda.product_description:"+safe)
	recallQ.Set("limit", "5")
	if key != "" {
		recallQ.Set("api_key", key)
	}
	shortageQ := url.Values{}
	shortageQ.Set("search", "generic_name:"+safe)
	shortageQ.Set("limit", "5")
	if key != "" {
		shortageQ.Set("api_key", key)
	}
	approvalQ := url.Values{}
	approvalQ.Set("search", "products.active_ingredients.name:"+safe)
	approvalQ.Set("limit", "5")
	if key != "" {
		approvalQ.Set("api_key", key)
	}
	dailyQ := url.Values{}
	dailyQ.Set("drug_name", strings.ToLower(drug.Name))
	dailyQ.Set("pagesize", "5")
	dailyQ.Set("page", "1")
	// Independent source requests run concurrently; each has a timeout and a bounded result size.
	type req struct {
		name, label, url string
		values           url.Values
	}
	requests := []req{
		{"faers", "openFDA FAERS", "https://api.fda.gov/drug/event.json", query},
		{"labels", "openFDA Drug Label", "https://api.fda.gov/drug/label.json", labelQ}, {"recalls", "openFDA Drug Enforcement", "https://api.fda.gov/drug/enforcement.json", recallQ},
		{"shortages", "openFDA Drug Shortages", base + "shortages.json", shortageQ}, {"approvals", "openFDA Drugs@FDA", base + "drugsfda.json", approvalQ},
		{"dailymed", "DailyMed SPL", "https://dailymed.nlm.nih.gov/dailymed/services/v2/spls.json", dailyQ},
	}
	if requested := strings.TrimSpace(r.URL.Query().Get("sources")); requested != "" {
		allowed := map[string]bool{"faers": true, "labels": true, "recalls": true, "shortages": true, "approvals": true, "dailymed": true}
		selected := map[string]bool{}
		for _, value := range strings.Split(requested, ",") {
			value = strings.TrimSpace(value)
			if !allowed[value] {
				writeJSON(w, 400, map[string]string{"error": "unsupported source: " + value})
				return
			}
			selected[value] = true
		}
		filtered := make([]req, 0, len(selected))
		for _, item := range requests {
			if selected[item.name] {
				filtered = append(filtered, item)
			}
		}
		requests = filtered
	}
	results := map[string]Source{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, item := range requests {
		item := item
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := fetch(r.Context(), item.label, item.url, item.values)
			mu.Lock()
			defer mu.Unlock()
			results[item.name] = s
		}()
	}
	wg.Wait()
	writeJSON(w, 200, Dossier{Drug: *drug, GeneratedAt: time.Now().UTC().Format(time.RFC3339), Sources: results})
}
func fetch(parent context.Context, label, endpoint string, q url.Values) Source {
	safeQuery := url.Values{}
	for key, values := range q {
		if key != "api_key" {
			safeQuery[key] = values
		}
	}
	sourceURL := endpoint + "?" + safeQuery.Encode()
	key := label + "\n" + sourceURL
	source := Source{Source: label, URL: sourceURL}
	if snapshotStore != nil {
		if cached, err := snapshotStore.Latest(key); err == nil && time.Since(cached.RetrievedAt) < sourceCacheTTL {
			return sourceFromSnapshot(source, cached, false, "")
		}
	}
	ctx, cancel := context.WithTimeout(parent, 27*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if err != nil {
		source.Error = err.Error()
		return source
	}
	req.Header.Set("User-Agent", "PharmaLens/0.1 (public regulatory data client)")
	response, err := httpClient.Do(req)
	if err != nil {
		return fallbackSnapshot(source, key, err.Error())
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 5<<20))
	if err != nil {
		return fallbackSnapshot(source, key, err.Error())
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		var api FDAResponse
		_ = json.Unmarshal(body, &api)
		if api.Error.Code == "NOT_FOUND" || strings.EqualFold(strings.TrimSpace(api.Error.Message), "No matches found!") {
			return saveSnapshot(source, key, label, body, response.StatusCode, "no_matching_records", &[]int64{0}[0], "")
		}
		source.Error = api.Error.Message
		if source.Error == "" {
			source.Error = fmt.Sprintf("upstream returned HTTP %d", response.StatusCode)
		}
		return fallbackSnapshot(source, key, source.Error)
	}
	var parsed FDAResponse
	if err = json.Unmarshal(body, &parsed); err != nil {
		return fallbackSnapshot(source, key, "Source response could not be parsed")
	}
	if parsed.Error.Message != "" {
		if parsed.Error.Code == "NOT_FOUND" || strings.EqualFold(strings.TrimSpace(parsed.Error.Message), "No matches found!") {
			return saveSnapshot(source, key, label, body, response.StatusCode, "no_matching_records", &[]int64{0}[0], "")
		}
		return fallbackSnapshot(source, key, parsed.Error.Message)
	}
	var results json.RawMessage
	var matching *int64
	if parsed.Results == nil { // DailyMed envelope is {data:[...]} rather than openFDA {results:[...]}.
		var dm struct {
			Data json.RawMessage `json:"data"`
		}
		if err = json.Unmarshal(body, &dm); err == nil && dm.Data != nil {
			results = dm.Data
			var list []json.RawMessage
			_ = json.Unmarshal(results, &list)
			n := int64(len(list))
			matching = &n
		}
	} else {
		results = parsed.Results
		n := int64(0)
		if parsed.Meta.Results.Total > 0 {
			n = parsed.Meta.Results.Total
		} else {
			var list []json.RawMessage
			if json.Unmarshal(results, &list) == nil {
				n = int64(len(list))
			}
		}
		matching = &n
	}
	if label == "openFDA FAERS" {
		// The frequency response returns reaction aggregates, not the total matching report count.
		matching = nil
	}
	if results == nil {
		return fallbackSnapshot(source, key, "Source response did not contain a recognized result list")
	}
	status := "available"
	return saveSnapshot(source, key, label, body, response.StatusCode, status, matching, parsed.Meta.LastUpdated)
}

func saveSnapshot(source Source, key, label string, body []byte, httpStatus int, status string, matching *int64, updated string) Source {
	var payload json.RawMessage = append(json.RawMessage(nil), body...)
	var rows []json.RawMessage
	var envelope struct {
		Results json.RawMessage `json:"results"`
		Data    json.RawMessage `json:"data"`
	}
	_ = json.Unmarshal(body, &envelope)
	resultPayload := envelope.Results
	if resultPayload == nil {
		resultPayload = envelope.Data
	}
	_ = json.Unmarshal(resultPayload, &rows)
	record := storage.Snapshot{Key: key, Source: label, URL: source.URL, RetrievedAt: time.Now().UTC(), SourceUpdatedAt: updated, HTTPStatus: httpStatus, RecordCount: int64(len(rows)), MatchingRecords: matching, ParserVersion: "1", Payload: payload, Status: status}
	if snapshotStore != nil {
		saved, err := snapshotStore.Save(record)
		if err != nil {
			source.StorageError = err.Error()
		} else {
			record = saved
		}
	}
	return sourceFromSnapshot(source, record, false, "")
}

func fallbackSnapshot(source Source, key, upstreamError string) Source {
	source.Error = upstreamError
	if snapshotStore != nil {
		if cached, err := snapshotStore.Latest(key); err == nil {
			return sourceFromSnapshot(source, cached, true, upstreamError)
		}
	}
	source.Status = "unavailable"
	return source
}

func sourceFromSnapshot(source Source, snapshot storage.Snapshot, stale bool, upstreamError string) Source {
	source.RetrievedAt = snapshot.RetrievedAt.UTC().Format(time.RFC3339)
	source.SnapshotID = snapshot.ID
	source.ContentHash = snapshot.ID
	source.Status = snapshot.Status
	source.Stale = stale
	source.SourceUpdatedAt = snapshot.SourceUpdatedAt
	source.Count = snapshot.MatchingRecords
	source.Error = upstreamError
	if stale {
		source.Status = "stale"
	}
	if snapshot.Status == "no_matching_records" {
		source.Data = json.RawMessage("[]")
		zero := int64(0)
		source.Count = &zero
		return source
	}
	var parsed FDAResponse
	if err := json.Unmarshal(snapshot.Payload, &parsed); err != nil {
		source.Error = "Stored source snapshot could not be parsed"
		source.Status = "unavailable"
		source.Data = nil
		return source
	}
	if parsed.Results != nil {
		source.Data = parsed.Results
	} else {
		var daily struct {
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(snapshot.Payload, &daily); err != nil || daily.Data == nil {
			source.Error = "Stored source snapshot has no result list"
			source.Status = "unavailable"
			return source
		}
		source.Data = daily.Data
	}
	if source.Source == "openFDA FAERS" {
		source.Count = nil
	}
	return source
}

func sourceStatus(w http.ResponseWriter, _ *http.Request) {
	type statusItem struct {
		Source          string `json:"source"`
		URL             string `json:"url"`
		RetrievedAt     string `json:"retrievedAt"`
		SourceUpdatedAt string `json:"sourceUpdatedAt,omitempty"`
		SnapshotID      string `json:"snapshotId"`
		ContentHash     string `json:"contentHash"`
		HTTPStatus      int    `json:"httpStatus"`
		RecordCount     int64  `json:"recordCount"`
		MatchingRecords *int64 `json:"matchingRecords,omitempty"`
		Status          string `json:"status"`
	}
	items, err := snapshotStore.ListLatest()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not read snapshot status"})
		return
	}
	out := make([]statusItem, 0, len(items))
	for _, item := range items {
		out = append(out, statusItem{item.Source, item.URL, item.RetrievedAt.UTC().Format(time.RFC3339), item.SourceUpdatedAt, item.ID, item.ID, item.HTTPStatus, item.RecordCount, item.MatchingRecords, item.Status})
	}
	writeJSON(w, 200, map[string]any{"cacheTtl": sourceCacheTTL.String(), "sources": out})
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("http request", "method", r.Method, "path", filepath.Clean(r.URL.Path), "duration", time.Since(started).Round(time.Millisecond))
	})
}
