// Command ingestion performs bounded, resumable source synchronization by
// invoking the API's independently cached source adapters for catalog drugs.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type drug struct {
	Name     string `json:"name"`
	Category string `json:"category"`
}
type source struct {
	Status string `json:"status"`
	Error  string `json:"error"`
	Stale  bool   `json:"stale"`
}
type dossier struct {
	Drug    drug              `json:"drug"`
	Sources map[string]source `json:"sources"`
}

func main() {
	api := flag.String("api", envOr("API_ORIGIN", "http://localhost:8080"), "base URL for PharmaLens API")
	period := flag.String("period", "5 years", "FAERS reporting period")
	limit := flag.Int("limit", envInt("SYNC_LIMIT", 0), "maximum catalog drugs to sync; 0 means all")
	concurrency := flag.Int("concurrency", envInt("SYNC_CONCURRENCY", 2), "parallel drug dossier syncs")
	sourceList := flag.String("sources", "faers,labels,recalls,shortages,approvals,dailymed", "comma-separated adapters")
	flag.Parse()
	if *concurrency < 1 || *concurrency > 6 {
		slog.Error("concurrency must be between 1 and 6")
		os.Exit(2)
	}
	client := &http.Client{Timeout: 90 * time.Second}
	var catalog []drug
	if err := getJSON(client, strings.TrimRight(*api, "/")+"/api/drugs", &catalog); err != nil {
		slog.Error("load API catalog", "error", err)
		os.Exit(1)
	}
	if *limit > 0 && *limit < len(catalog) {
		catalog = catalog[:*limit]
	}
	var finished atomic.Int64
	var failed atomic.Int64
	semaphore := make(chan struct{}, *concurrency)
	var wg sync.WaitGroup
	sources := url.QueryEscape(strings.Join(strings.Split(*sourceList, ","), ","))
	for _, item := range catalog {
		item := item
		wg.Add(1)
		go func() {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			slug := strings.ToLower(strings.ReplaceAll(item.Name, " ", "-"))
			endpoint := fmt.Sprintf("%s/api/dossier/%s?period=%s&sources=%s", strings.TrimRight(*api, "/"), url.PathEscape(slug), url.QueryEscape(*period), sources)
			var result dossier
			if err := getJSON(client, endpoint, &result); err != nil {
				failed.Add(1)
				slog.Error("drug sync failed", "drug", item.Name, "error", err)
				return
			}
			bad := 0
			for _, value := range result.Sources {
				if value.Status == "unavailable" || value.Status == "stale" {
					bad++
				}
			}
			if bad > 0 {
				failed.Add(1)
			}
			n := finished.Add(1)
			slog.Info("drug sync complete", "drug", item.Name, "sources", len(result.Sources), "degraded", bad, "progress", fmt.Sprintf("%d/%d", n, len(catalog)))
		}()
	}
	wg.Wait()
	slog.Info("sync run finished", "catalog_drugs", len(catalog), "completed", finished.Load(), "degraded_or_failed", failed.Load(), "runtime", runtime.Version())
	if failed.Load() > 0 {
		os.Exit(1)
	}
}

func getJSON(client *http.Client, endpoint string, target any) error {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(detail)))
	}
	decoder := json.NewDecoder(io.LimitReader(resp.Body, 8<<20))
	return decoder.Decode(target)
}
func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
func envInt(name string, fallback int) int {
	if value := os.Getenv(name); value != "" {
		var parsed int
		if _, err := fmt.Sscan(value, &parsed); err == nil {
			return parsed
		}
	}
	return fallback
}
