package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"backend_machine/models"
)

// === Response API baru: /api/prd/smv-detail-proses-wo ===

type GccSmvMachineProcess struct {
	ProcessID string `json:"process_id"`
	Machine   string `json:"machine"`
	Category  string `json:"category"`
}

type GccSmvDetailItem struct {
	NamaProses     string                `json:"nama_proses"`
	CycleTime      float64               `json:"cycle_time"`
	SmvMinute      float64               `json:"smv_minute"`
	PrdOnCapacity  float64               `json:"prd_on_capacity"`
	Mesin          *string               `json:"mesin"`
	MachineProcess *GccSmvMachineProcess `json:"machine_process"`
}

type GccSmvHeaderItem struct {
	HeaderID int64  `json:"header_id"`
	Date     string `json:"date"`
	Style    string `json:"style"`
	Item     string `json:"item"`
	Buyer    string `json:"buyer"`
}

type GccSmvWoListItem struct {
	Header GccSmvHeaderItem  `json:"header"`
	Detail []GccSmvDetailItem `json:"detail"`
}

type GccSmvWoDataItem struct {
	WoNo     string            `json:"wo_no"`
	SmvStyle string            `json:"smv_style"`
	SmvList  []GccSmvWoListItem `json:"smv_list"`
}

type GccSmvWoResponse struct {
	Success bool               `json:"success"`
	Message string             `json:"message"`
	Data    []GccSmvWoDataItem `json:"data"`
	Errors  map[string]any     `json:"errors"`
}

type GccSmvPagination struct {
	Total       int  `json:"total"`
	PerPage     int  `json:"per_page"`
	CurrentPage int  `json:"current_page"`
	LastPage    int  `json:"last_page"`
	From        int  `json:"from"`
	To          int  `json:"to"`
	NextPage    *int `json:"next_page"`
	PrevPage    *int `json:"prev_page"`
}

func gccBaseURL() string {
	return strings.TrimRight(strings.TrimSpace(os.Getenv("GCC_BASE_URL")), "/")
}

func gccAPIKey() string {
	return strings.TrimSpace(os.Getenv("GCC_API_KEY"))
}

func gccSmvWoPath() string {
	path := strings.TrimSpace(os.Getenv("GCC_SMV_WO_PATH"))
	if path == "" {
		return "/api/prd/smv-detail-proses-wo"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return path
}

func gccHTTPTimeout() time.Duration {
	raw := strings.TrimSpace(os.Getenv("GCC_SMV_HTTP_TIMEOUT_SEC"))
	if raw == "" {
		return 5 * time.Minute
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 30 {
		return 5 * time.Minute
	}
	if n > 900 {
		return 15 * time.Minute
	}
	return time.Duration(n) * time.Second
}

func gccWoBatchSize() int {
	raw := strings.TrimSpace(os.Getenv("GCC_SMV_WO_BATCH_SIZE"))
	if raw == "" {
		return 20
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 20
	}
	if n > 100 {
		return 100
	}
	return n
}

// ParseGccWoNos pecah daftar WO dari teks/slice (koma/spasi/baris).
func ParseGccWoNos(values ...string) []string {
	out := make([]string, 0, 32)
	seen := make(map[string]bool, 32)
	for _, raw := range values {
		parts := strings.FieldsFunc(raw, func(r rune) bool {
			return r == ',' || r == ';' || r == '\n' || r == '\r' || r == '\t' || r == ' '
		})
		for _, part := range parts {
			wo := strings.TrimSpace(part)
			if wo == "" {
				continue
			}
			key := strings.ToLower(wo)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, wo)
		}
	}
	return out
}

// GccWoNosFromEnv daftar WO aktif dari GCC_WO_NOS (comma/semicolon/newline).
func GccWoNosFromEnv() []string {
	return ParseGccWoNos(os.Getenv("GCC_WO_NOS"))
}

// gccTanggalRank untuk banding tanggal SMV (YYYY-MM-DD / format parseable). Kosong = 0.
func gccTanggalRank(value string) int64 {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return 0
	}
	layouts := []string{
		"2006-01-02",
		"2006-01-02 15:04:05",
		"02/01/2006",
		"02-01-2006",
		time.RFC3339,
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC().Unix()
		}
	}
	// Fallback lexicographic-ish for YYYY-MM-DD-like strings.
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, raw)
	if digits == "" {
		return 0
	}
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func cleanGccText(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, "\u00a0", " ")
	return strings.Join(strings.Fields(value), " ")
}

func truncateGccErr(text string, max int) string {
	text = strings.TrimSpace(text)
	if max <= 0 || len(text) <= max {
		return text
	}
	return text[:max] + "..."
}

func mesinText(value *string) string {
	if value == nil {
		return ""
	}
	return cleanGccText(*value)
}

func newGccHTTPClient() *http.Client {
	return &http.Client{
		Timeout: gccHTTPTimeout(),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("terlalu banyak redirect")
			}
			if key := gccAPIKey(); key != "" {
				req.Header.Set("GCC-API-KEY", key)
			}
			return nil
		},
	}
}

// FetchGccSmvByWoNos memanggil API WO (GET + JSON body) untuk satu batch wo_no.
func FetchGccSmvByWoNos(ctx context.Context, woNos []string) (GccSmvWoResponse, error) {
	base := gccBaseURL()
	key := gccAPIKey()
	if base == "" {
		return GccSmvWoResponse{}, fmt.Errorf("GCC_BASE_URL belum di-set di .env")
	}
	if key == "" {
		return GccSmvWoResponse{}, fmt.Errorf("GCC_API_KEY belum di-set di .env")
	}

	cleanWOs := make([]string, 0, len(woNos))
	seen := make(map[string]bool, len(woNos))
	for _, wo := range woNos {
		wo = cleanGccText(wo)
		if wo == "" {
			continue
		}
		k := strings.ToLower(wo)
		if seen[k] {
			continue
		}
		seen[k] = true
		cleanWOs = append(cleanWOs, wo)
	}
	if len(cleanWOs) == 0 {
		return GccSmvWoResponse{}, fmt.Errorf("wo_no wajib diisi")
	}

	payload, err := json.Marshal(map[string]any{"wo_no": cleanWOs})
	if err != nil {
		return GccSmvWoResponse{}, err
	}

	endpoint := base + gccSmvWoPath()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, bytes.NewReader(payload))
	if err != nil {
		return GccSmvWoResponse{}, err
	}
	req.Header.Set("GCC-API-KEY", key)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	res, err := newGccHTTPClient().Do(req)
	if err != nil {
		return GccSmvWoResponse{}, fmt.Errorf("GCC WO API gagal: %w", err)
	}
	defer res.Body.Close()

	body, readErr := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if readErr != nil {
		return GccSmvWoResponse{}, fmt.Errorf("GCC WO API baca body gagal: %w", readErr)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return GccSmvWoResponse{}, fmt.Errorf(
			"GCC WO API HTTP %d: %s",
			res.StatusCode,
			truncateGccErr(string(body), 240),
		)
	}

	var parsed GccSmvWoResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return GccSmvWoResponse{}, fmt.Errorf("GCC WO API JSON invalid: %w", err)
	}
	if !parsed.Success && len(parsed.Data) == 0 {
		msg := strings.TrimSpace(parsed.Message)
		if msg == "" {
			msg = "response success=false"
		}
		return GccSmvWoResponse{}, fmt.Errorf("GCC WO API: %s", msg)
	}
	return parsed, nil
}

// FlattenGccSmvWoData flatten response WO → baris lokal (wo + style + proses).
func FlattenGccSmvWoData(items []GccSmvWoDataItem) []models.GccSmvFlatRow {
	out := make([]models.GccSmvFlatRow, 0, 256)
	for _, item := range items {
		woNo := cleanGccText(item.WoNo)
		if woNo == "" {
			continue
		}
		fallbackStyle := cleanGccText(item.SmvStyle)

		for _, block := range item.SmvList {
			header := block.Header
			style := cleanGccText(header.Style)
			if style == "" {
				style = fallbackStyle
			}
			buyer := cleanGccText(header.Buyer)
			itemName := cleanGccText(header.Item)
			tanggal := cleanGccText(header.Date)

			for _, detail := range block.Detail {
				proses := cleanGccText(detail.NamaProses)
				if style == "" || proses == "" {
					continue
				}
				ct := detail.CycleTime
				if ct < 0 {
					ct = 0
				}
				prosesID := ""
				if detail.MachineProcess != nil {
					prosesID = cleanGccText(detail.MachineProcess.ProcessID)
				}
				out = append(out, models.GccSmvFlatRow{
					WoNo:       woNo,
					HeaderID:   header.HeaderID,
					Tanggal:    tanggal,
					Buyer:      buyer,
					Style:      style,
					Item:       itemName,
					NamaProses: proses,
					ProsesID:   prosesID,
					CycleTime:  ct,
					SmvMinute:  detail.SmvMinute,
					OutputPerH: detail.PrdOnCapacity,
					Mesin:      mesinText(detail.Mesin),
				})
			}
		}
	}
	return out
}

func FilterGccSmvFlatRows(rows []models.GccSmvFlatRow, keyword string) []models.GccSmvFlatRow {
	key := strings.ToLower(strings.TrimSpace(keyword))
	if key == "" {
		return rows
	}
	out := make([]models.GccSmvFlatRow, 0, len(rows))
	for _, row := range rows {
		blob := strings.ToLower(strings.Join([]string{
			row.WoNo,
			row.Tanggal,
			row.Buyer,
			row.Style,
			row.Item,
			row.NamaProses,
			row.ProsesID,
			row.Mesin,
		}, " "))
		if strings.Contains(blob, key) {
			out = append(out, row)
		}
	}
	return out
}

// FetchAllGccSmvFlatRows menarik SMV berdasarkan GCC_WO_NOS (API baru).
func FetchAllGccSmvFlatRows(ctx context.Context) ([]models.GccSmvFlatRow, GccSmvPagination, int, error) {
	woNos := GccWoNosFromEnv()
	if len(woNos) == 0 {
		return nil, GccSmvPagination{}, 0, fmt.Errorf("GCC_WO_NOS kosong — isi daftar WO di .env")
	}
	return FetchAllGccSmvFlatRowsByWoNos(ctx, woNos)
}

// FetchAllGccSmvFlatRowsByWoNos batch-call API WO lalu flatten + dedupe.
func FetchAllGccSmvFlatRowsByWoNos(ctx context.Context, woNos []string) ([]models.GccSmvFlatRow, GccSmvPagination, int, error) {
	batchSize := gccWoBatchSize()
	seen := make(map[string]int)
	out := make([]models.GccSmvFlatRow, 0, 4096)
	batchesFetched := 0
	headersFetched := 0

	for i := 0; i < len(woNos); i += batchSize {
		if err := ctx.Err(); err != nil {
			return nil, GccSmvPagination{}, batchesFetched, err
		}
		end := i + batchSize
		if end > len(woNos) {
			end = len(woNos)
		}
		batch := woNos[i:end]

		parsed, err := FetchGccSmvByWoNos(ctx, batch)
		if err != nil {
			return nil, GccSmvPagination{}, batchesFetched, err
		}
		batchesFetched++

		for _, item := range parsed.Data {
			headersFetched += len(item.SmvList)
		}

		for _, row := range FlattenGccSmvWoData(parsed.Data) {
			key := strings.ToLower(row.WoNo) + "|" + strings.ToLower(row.Style) + "|" + strings.ToLower(row.NamaProses)
			if idx, ok := seen[key]; ok {
				// Keep tanggal SMV terbaru untuk kunci yang sama.
				if gccTanggalRank(row.Tanggal) > gccTanggalRank(out[idx].Tanggal) {
					out[idx] = row
				}
				continue
			}
			seen[key] = len(out)
			out = append(out, row)
		}
	}

	meta := GccSmvPagination{
		Total:       len(out),
		PerPage:     batchSize,
		CurrentPage: batchesFetched,
		LastPage:    batchesFetched,
		From:        1,
		To:          len(out),
	}
	return out, meta, batchesFetched, nil
}
