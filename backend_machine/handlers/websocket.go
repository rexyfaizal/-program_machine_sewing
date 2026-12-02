package handlers

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// wsProductivityInterval interval push snapshot WS.
// Default 20s agar lebih ringan setelah HTTP loadDashboard sudah mengisi data.
func wsProductivityInterval() time.Duration {
	raw := strings.TrimSpace(os.Getenv("WS_PRODUCTIVITY_INTERVAL_SEC"))
	if raw == "" {
		return 20 * time.Second
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 5 {
		return 20 * time.Second
	}
	if n > 120 {
		return 120 * time.Second
	}
	return time.Duration(n) * time.Second
}

// defaultWSOrigins dipakai kalau APP_ALLOWED_ORIGINS tidak diset.
var defaultWSOrigins = []string{
	"http://localhost:5173",
	"http://127.0.0.1:5173",
	"http://localhost:5174",
	"http://127.0.0.1:5174",
	"http://10.5.0.8:5173",
	"http://10.5.0.8:5174",
	"http://10.5.0.8:5000",
	"http://localhost:5000",
	"http://127.0.0.1:5000",
}

// isOriginAllowed membaca daftar dari env APP_ALLOWED_ORIGINS (dipisah koma).
// Nilai "*" mengizinkan semua origin (cocok untuk tool internal).
func isOriginAllowed(origin string) bool {
	if origin == "" {
		return true
	}

	raw := strings.TrimSpace(os.Getenv("APP_ALLOWED_ORIGINS"))
	var list []string
	if raw == "" {
		list = defaultWSOrigins
	} else {
		list = strings.Split(raw, ",")
	}

	for _, o := range list {
		o = strings.TrimSpace(o)
		if o == "" {
			continue
		}
		if o == "*" {
			return true
		}
		if strings.EqualFold(o, origin) {
			return true
		}
	}
	return false
}

var productivityUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")

		allowed := isOriginAllowed(origin)
		if !allowed {
			log.Println("WebSocket Origin ditolak:", origin)
		}
		return allowed
	},
}

func (h *Handler) ProductivityWS(w http.ResponseWriter, r *http.Request) {
	conn, err := productivityUpgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("websocket upgrade error:", err)
		return
	}
	defer conn.Close()

	date := r.URL.Query().Get("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	shift := strings.TrimSpace(r.URL.Query().Get("shift"))

	sendSnapshot := func() bool {
		apiURL := "/api/productivity?date=" + url.QueryEscape(date)
		if shift != "" {
			apiURL += "&shift=" + url.QueryEscape(shift)
		}

		req := httptest.NewRequest(http.MethodGet, apiURL, nil)
		rec := httptest.NewRecorder()

		// Pakai handler API yang sudah ada dan sudah terbukti jalan
		h.Productivity(rec, req)

		resp := rec.Result()
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			writeErr := conn.WriteJSON(map[string]any{
				"error": err.Error(),
			})
			return writeErr == nil
		}

		if resp.StatusCode >= 400 {
			writeErr := conn.WriteJSON(map[string]any{
				"error":  string(body),
				"status": resp.StatusCode,
			})
			return writeErr == nil
		}

		err = conn.WriteMessage(websocket.TextMessage, body)
		if err != nil {
			log.Println("websocket write error:", err)
			return false
		}

		return true
	}

	// Skip snapshot pertama: dashboard sudah load via HTTP /api/productivity.
	// Push berkala saja supaya tidak double-hit SQL saat connect.
	interval := wsProductivityInterval()
	log.Printf("websocket productivity: date=%s shift=%s interval=%s (skip first snapshot)", date, shift, interval)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		if !sendSnapshot() {
			return
		}
	}
}
