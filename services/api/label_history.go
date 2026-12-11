package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	labeldiff "pharmalens/internal/labels"
	"pharmalens/internal/storage"
)

const dailyMedBase = "https://dailymed.nlm.nih.gov/dailymed/services/v2/spls/"

var setIDPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

const maxSourceBytes = 20 << 20
const maxExpandedLabelBytes = 32 << 20

type historyVersion struct {
	Version       int    `json:"spl_version"`
	PublishedDate string `json:"published_date"`
}
type dailyHistory struct {
	Data struct {
		SPL struct {
			Title string `json:"title"`
			SetID string `json:"setid"`
		} `json:"spl"`
		History []historyVersion `json:"history"`
	} `json:"data"`
	Metadata struct {
		DBPublishedDate string `json:"db_published_date"`
		TotalElements   int    `json:"total_elements"`
		TotalPages      int    `json:"total_pages"`
	} `json:"metadata"`
}
type labelDocument struct {
	Version     int    `json:"version"`
	URL         string `json:"url"`
	SnapshotID  string `json:"snapshotId"`
	ContentHash string `json:"contentHash"`
	RetrievedAt string `json:"retrievedAt"`
	Stale       bool   `json:"stale"`
}

func registerLabelRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/labels/{setid}/history", labelHistoryHandler)
	mux.HandleFunc("GET /api/labels/{setid}/compare", labelCompareHandler)
	mux.HandleFunc("GET /api/snapshots/{id}", snapshotRawHandler)
}

func labelHistoryHandler(w http.ResponseWriter, r *http.Request) {
	setID := r.PathValue("setid")
	if !setIDPattern.MatchString(setID) {
		writeJSON(w, 400, map[string]string{"error": "invalid SPL set ID"})
		return
	}
	history, source, err := loadHistory(r.Context(), setID)
	if err != nil {
		writeJSON(w, 502, map[string]any{"error": "DailyMed history unavailable", "detail": err.Error(), "source": source})
		return
	}
	writeJSON(w, 200, map[string]any{"setId": history.Data.SPL.SetID, "title": history.Data.SPL.Title, "history": history.Data.History, "metadata": history.Metadata, "source": source})
}

func labelCompareHandler(w http.ResponseWriter, r *http.Request) {
	setID := r.PathValue("setid")
	if !setIDPattern.MatchString(setID) {
		writeJSON(w, 400, map[string]string{"error": "invalid SPL set ID"})
		return
	}
	from, err := strconv.Atoi(r.URL.Query().Get("from"))
	if err != nil || from < 1 {
		writeJSON(w, 400, map[string]string{"error": "from must be a positive DailyMed version number"})
		return
	}
	to, err := strconv.Atoi(r.URL.Query().Get("to"))
	if err != nil || to < 1 || to <= from {
		writeJSON(w, 400, map[string]string{"error": "to must be a DailyMed version greater than from"})
		return
	}
	history, historySource, err := loadHistory(r.Context(), setID)
	if err != nil {
		writeJSON(w, 502, map[string]any{"error": "DailyMed history unavailable", "detail": err.Error(), "source": historySource})
		return
	}
	versions := map[int]historyVersion{}
	latest := 0
	for _, version := range history.Data.History {
		versions[version.Version] = version
		if version.Version > latest {
			latest = version.Version
		}
	}
	fromMeta, okFrom := versions[from]
	toMeta, okTo := versions[to]
	if !okFrom || !okTo {
		writeJSON(w, 404, map[string]any{"error": "requested version is not in this SPL family's history", "setId": setID, "versions": history.Data.History})
		return
	}
	beforeXML, beforeRef, err := loadLabelDocument(r.Context(), setID, from, latest)
	if err != nil {
		writeJSON(w, 502, map[string]any{"error": "could not retrieve earlier SPL document", "detail": err.Error()})
		return
	}
	afterXML, afterRef, err := loadLabelDocument(r.Context(), setID, to, latest)
	if err != nil {
		writeJSON(w, 502, map[string]any{"error": "could not retrieve later SPL document", "detail": err.Error()})
		return
	}
	before, err := labeldiff.Parse(bytes.NewReader(beforeXML))
	if err != nil {
		writeJSON(w, 502, map[string]string{"error": "earlier SPL XML could not be parsed"})
		return
	}
	after, err := labeldiff.Parse(bytes.NewReader(afterXML))
	if err != nil {
		writeJSON(w, 502, map[string]string{"error": "later SPL XML could not be parsed"})
		return
	}
	comparison := labeldiff.Compare(before, after)
	writeJSON(w, 200, map[string]any{"setId": setID, "title": history.Data.SPL.Title, "from": map[string]any{"version": fromMeta, "document": beforeRef}, "to": map[string]any{"version": toMeta, "document": afterRef}, "source": historySource, "comparison": comparison})
}

func loadHistory(parent context.Context, setID string) (dailyHistory, Source, error) {
	endpoint := dailyMedBase + strings.ToLower(setID) + "/history.json"
	key := "dailymed:history:" + strings.ToLower(setID)
	source := Source{Source: "DailyMed SPL history", URL: endpoint}
	if snapshotStore != nil {
		if cached, err := snapshotStore.Latest(key); err == nil && time.Since(cached.RetrievedAt) < sourceCacheTTL {
			var result dailyHistory
			if err := json.Unmarshal(cached.Payload, &result); err == nil {
				source = sourceFromSnapshot(source, cached, false, "")
				return result, source, nil
			}
		}
	}
	body, status, err := requestBytes(parent, endpoint, "application/json", maxSourceBytes)
	if err != nil {
		if snapshotStore != nil {
			if cached, loadErr := snapshotStore.Latest(key); loadErr == nil {
				var result dailyHistory
				if json.Unmarshal(cached.Payload, &result) == nil {
					source = sourceFromSnapshot(source, cached, true, err.Error())
					return result, source, nil
				}
			}
		}
		source.Status = "unavailable"
		source.Error = err.Error()
		return dailyHistory{}, source, err
	}
	var result dailyHistory
	if err = json.Unmarshal(body, &result); err != nil {
		source.Error = "DailyMed history response was not valid JSON"
		return dailyHistory{}, source, err
	}
	if result.Data.SPL.SetID == "" || result.Data.History == nil {
		err = fmt.Errorf("DailyMed history response did not contain SPL version records")
		source.Error = err.Error()
		return dailyHistory{}, source, err
	}
	count := int64(len(result.Data.History))
	saved := storage.Snapshot{Key: key, Source: source.Source, URL: endpoint, RetrievedAt: time.Now().UTC(), HTTPStatus: status, RecordCount: count, MatchingRecords: &count, ParserVersion: "1", Payload: body, Status: "available"}
	if snapshotStore != nil {
		saved, err = snapshotStore.Save(saved)
		if err != nil {
			source.StorageError = err.Error()
		}
	}
	source = sourceFromSnapshot(source, saved, false, "")
	source.Count = &count
	return result, source, nil
}

func loadLabelDocument(parent context.Context, setID string, version, latest int) ([]byte, labelDocument, error) {
	var endpoint, format string
	if version == latest {
		endpoint = dailyMedBase + strings.ToLower(setID) + ".xml"
		format = "*/*"
	} else {
		query := url.Values{"type": []string{"zip"}, "setid": []string{strings.ToLower(setID)}, "version": []string{strconv.Itoa(version)}}
		endpoint = "https://dailymed.nlm.nih.gov/dailymed/getFile.cfm?" + query.Encode()
		// DailyMed's getFile.cfm endpoint returns 406 for an application/zip
		// Accept value even though its response is a ZIP archive.
		format = "*/*"
	}
	key := fmt.Sprintf("dailymed:label:%s:%d", strings.ToLower(setID), version)
	var record storage.Snapshot
	if snapshotStore != nil {
		if cached, err := snapshotStore.Latest(key); err == nil && time.Since(cached.RetrievedAt) < sourceCacheTTL {
			record = cached
		} else {
			body, status, requestErr := requestBytes(parent, endpoint, format, maxSourceBytes)
			if requestErr != nil {
				if cached, loadErr := snapshotStore.Latest(key); loadErr == nil {
					record = cached
				} else {
					return nil, labelDocument{}, requestErr
				}
			} else {
				record = storage.Snapshot{Key: key, Source: "DailyMed SPL", URL: endpoint, RetrievedAt: time.Now().UTC(), HTTPStatus: status, RecordCount: 1, ParserVersion: "1", Payload: body, Status: "available"}
				record, err = snapshotStore.Save(record)
				if err != nil {
					return nil, labelDocument{}, fmt.Errorf("store immutable SPL: %w", err)
				}
			}
		}
	} else {
		body, status, requestErr := requestBytes(parent, endpoint, format, maxSourceBytes)
		if requestErr != nil {
			return nil, labelDocument{}, requestErr
		}
		record = storage.Snapshot{URL: endpoint, RetrievedAt: time.Now().UTC(), HTTPStatus: status, Payload: body, Status: "available"}
	}
	var xmlBytes []byte
	if version == latest {
		xmlBytes = record.Payload
	} else {
		var err error
		xmlBytes, err = extractSPLXML(record.Payload)
		if err != nil {
			return nil, labelDocument{}, err
		}
	}
	return xmlBytes, labelDocument{Version: version, URL: endpoint, SnapshotID: record.ID, ContentHash: record.ID, RetrievedAt: record.RetrievedAt.UTC().Format(time.RFC3339), Stale: record.Status == "stale"}, nil
}

func extractSPLXML(payload []byte) ([]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return nil, fmt.Errorf("DailyMed historical label was not a ZIP archive: %w", err)
	}
	if len(reader.File) > 200 {
		return nil, fmt.Errorf("historical SPL archive has too many entries")
	}
	for _, file := range reader.File {
		clean := filepath.Clean(file.Name)
		if !filepath.IsLocal(clean) || strings.Contains(clean, "..") || file.Mode()&0o170000 == 0o120000 {
			return nil, fmt.Errorf("unsafe path in historical SPL archive")
		}
		if file.FileInfo().IsDir() || !strings.EqualFold(filepath.Ext(clean), ".xml") {
			continue
		}
		if file.UncompressedSize64 > maxExpandedLabelBytes {
			return nil, fmt.Errorf("historical SPL XML exceeds expanded-size limit")
		}
		opened, err := file.Open()
		if err != nil {
			return nil, err
		}
		body, readErr := io.ReadAll(io.LimitReader(opened, maxExpandedLabelBytes+1))
		closeErr := opened.Close()
		if readErr != nil {
			return nil, readErr
		}
		if closeErr != nil {
			return nil, closeErr
		}
		if len(body) > maxExpandedLabelBytes {
			return nil, fmt.Errorf("historical SPL XML exceeds expanded-size limit")
		}
		if !bytes.Contains(body, []byte("<document")) {
			continue
		}
		return body, nil
	}
	return nil, fmt.Errorf("historical SPL archive contained no document XML")
}

func requestBytes(parent context.Context, endpoint, accept string, limit int64) ([]byte, int, error) {
	ctx, cancel := context.WithTimeout(parent, 27*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "PharmaLens/0.1 public-label-history client")
	req.Header.Set("Accept", accept)
	response, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, response.StatusCode, err
	}
	if int64(len(body)) > limit {
		return nil, response.StatusCode, fmt.Errorf("upstream response exceeded %d byte limit", limit)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, response.StatusCode, fmt.Errorf("upstream returned HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(body[:min(len(body), 512)])))
	}
	return body, response.StatusCode, nil
}

func snapshotRawHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	record, err := snapshotStore.ByID(id)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "snapshot not found"})
		return
	}
	if len(record.Payload) == 0 {
		writeJSON(w, 404, map[string]string{"error": "snapshot payload not found"})
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"pharmalens-snapshot-%s\"", id))
	w.Header().Set("X-Content-SHA256", id)
	w.Header().Set("Cache-Control", "private, immutable, max-age=31536000")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(record.Payload)
}
