package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type gccWoBreakdownItem struct {
	WoNo      string `json:"wo_no"`
	StartDate string `json:"start_date"`
	Style     string `json:"style"`
	Branch    string `json:"branch"`
	Line      string `json:"line"`
}

type gccWoBreakdownResponse struct {
	Success bool                 `json:"success"`
	Message string               `json:"message"`
	Data    []gccWoBreakdownItem `json:"data"`
	// Beberapa response GCC langsung array di root; tangani via raw decode.
}

func gccWoBreakdownBaseURL() string {
	raw := strings.TrimRight(strings.TrimSpace(os.Getenv("GCC_WO_BREAKDOWN_BASE_URL")), "/")
	if raw != "" {
		return raw
	}
	// Default dari API yang diberikan IT GCC.
	return "https://gcc.gistexgarmenindonesia.com:7186"
}

func gccWoBreakdownAPIKey() string {
	raw := strings.TrimSpace(os.Getenv("GCC_WO_BREAKDOWN_API_KEY"))
	if raw != "" {
		return raw
	}
	return "332100185"
}

func gccWoBreakdownPath() string {
	path := strings.TrimSpace(os.Getenv("GCC_WO_BREAKDOWN_PATH"))
	if path == "" {
		return "/api/prod-sch/get-wo-breakdown"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return path
}

func gccWoBreakdownLookbackDays() int {
	raw := strings.TrimSpace(os.Getenv("GCC_WO_BREAKDOWN_LOOKBACK_DAYS"))
	if raw == "" {
		return 90
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 90
	}
	if n > 730 {
		return 730
	}
	return n
}

// GccWoBreakdownStartDateFrom tanggal filter start_date_from.
// Prioritas: env tanggal eksplisit → lookback days dari hari ini.
func GccWoBreakdownStartDateFrom(now time.Time) string {
	explicit := strings.TrimSpace(os.Getenv("GCC_WO_BREAKDOWN_START_DATE_FROM"))
	if explicit != "" {
		return explicit
	}
	days := gccWoBreakdownLookbackDays()
	return now.AddDate(0, 0, -days).Format("2006-01-02")
}

func gccWoBreakdownBranches() map[string]bool {
	raw := strings.TrimSpace(os.Getenv("GCC_WO_BREAKDOWN_BRANCHES"))
	if raw == "" {
		return nil
	}
	out := make(map[string]bool)
	for _, part := range ParseGccWoNos(raw) {
		out[strings.ToUpper(part)] = true
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// FetchGccWoNosFromBreakdown ambil unique wo_no dari API prod-sch/get-wo-breakdown.
func FetchGccWoNosFromBreakdown(ctx context.Context, startDateFrom string) ([]string, error) {
	base := gccWoBreakdownBaseURL()
	key := gccWoBreakdownAPIKey()
	if base == "" {
		return nil, fmt.Errorf("GCC_WO_BREAKDOWN_BASE_URL kosong")
	}
	if key == "" {
		return nil, fmt.Errorf("GCC_WO_BREAKDOWN_API_KEY kosong")
	}

	startDateFrom = strings.TrimSpace(startDateFrom)
	if startDateFrom == "" {
		startDateFrom = GccWoBreakdownStartDateFrom(time.Now())
	}

	q := url.Values{}
	q.Set("start_date_from", startDateFrom)
	endpoint := base + gccWoBreakdownPath() + "?" + q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("GCC-API-KEY", key)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: gccHTTPTimeout()}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GCC WO breakdown gagal: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf(
			"GCC WO breakdown HTTP %d: %s",
			res.StatusCode,
			truncateGccErr(string(body), 300),
		)
	}

	items, err := parseGccWoBreakdownBody(body)
	if err != nil {
		return nil, err
	}

	branchFilter := gccWoBreakdownBranches()
	out := make([]string, 0, 64)
	seen := make(map[string]bool, 64)
	for _, item := range items {
		wo := cleanGccText(item.WoNo)
		if wo == "" {
			continue
		}
		if branchFilter != nil {
			branch := strings.ToUpper(cleanGccText(item.Branch))
			if !branchFilter[branch] {
				continue
			}
		}
		keyWo := strings.ToLower(wo)
		if seen[keyWo] {
			continue
		}
		seen[keyWo] = true
		out = append(out, wo)
	}

	if len(out) == 0 {
		return nil, fmt.Errorf(
			"WO breakdown kosong (start_date_from=%s, rows=%d)",
			startDateFrom,
			len(items),
		)
	}
	return out, nil
}

func parseGccWoBreakdownBody(body []byte) ([]gccWoBreakdownItem, error) {
	var asObject gccWoBreakdownResponse
	if err := json.Unmarshal(body, &asObject); err == nil {
		if len(asObject.Data) > 0 {
			return asObject.Data, nil
		}
		// success false dengan message
		if asObject.Message != "" && !asObject.Success && len(asObject.Data) == 0 {
			return nil, fmt.Errorf("GCC WO breakdown: %s", asObject.Message)
		}
		if asObject.Data != nil {
			return asObject.Data, nil
		}
	}

	var asArray []gccWoBreakdownItem
	if err := json.Unmarshal(body, &asArray); err == nil {
		return asArray, nil
	}

	return nil, fmt.Errorf("format response WO breakdown tidak dikenali: %s", truncateGccErr(string(body), 200))
}
