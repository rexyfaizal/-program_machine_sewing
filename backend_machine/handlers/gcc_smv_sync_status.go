package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

const wibLayout = "2006-01-02 15:04:05"

func wibLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return loc
}

func formatWIB(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(wibLocation()).Format(wibLayout)
}

// GccSmvSyncRun = hasil 1x sync (otomatis / manual). Disimpan di memori
// (hilang saat backend restart); waktu data terakhir tetap dari DB.
type GccSmvSyncRun struct {
	Trigger    string `json:"trigger"` // otomatis | manual
	StartedAt  string `json:"startedAt"`
	FinishedAt string `json:"finishedAt"`
	DurationS  int    `json:"durationSec"`
	OK         bool   `json:"ok"`
	Message    string `json:"message"`
}

type gccSmvSyncState struct {
	mu sync.Mutex

	running        bool
	runningTrigger string
	runningSince   time.Time

	lastRun     *GccSmvSyncRun
	lastAutoRun *GccSmvSyncRun

	autoEnabled   bool
	autoStartHour int
	autoEndHour   int
	nextAutoSync  time.Time
}

var gccSmvState = &gccSmvSyncState{}

// SetGccSmvAutoSyncSchedule dipanggil scheduler saat start.
func SetGccSmvAutoSyncSchedule(enabled bool, startHour, endHour int) {
	gccSmvState.mu.Lock()
	defer gccSmvState.mu.Unlock()
	gccSmvState.autoEnabled = enabled
	gccSmvState.autoStartHour = startHour
	gccSmvState.autoEndHour = endHour
}

// SetGccSmvNextAutoSync dipanggil scheduler sebelum tidur menunggu jadwal.
func SetGccSmvNextAutoSync(next time.Time) {
	gccSmvState.mu.Lock()
	defer gccSmvState.mu.Unlock()
	gccSmvState.nextAutoSync = next
}

func recordGccSmvSyncStart(trigger string) time.Time {
	started := time.Now()
	gccSmvState.mu.Lock()
	defer gccSmvState.mu.Unlock()
	gccSmvState.running = true
	gccSmvState.runningTrigger = trigger
	gccSmvState.runningSince = started
	return started
}

func recordGccSmvSyncFinish(trigger string, started time.Time, err error, message string) {
	finished := time.Now()

	run := &GccSmvSyncRun{
		Trigger:    trigger,
		StartedAt:  formatWIB(started),
		FinishedAt: formatWIB(finished),
		DurationS:  int(finished.Sub(started).Seconds()),
		OK:         err == nil,
		Message:    message,
	}
	if err != nil {
		run.Message = err.Error()
	}

	gccSmvState.mu.Lock()
	defer gccSmvState.mu.Unlock()
	gccSmvState.running = false
	gccSmvState.lastRun = run
	if trigger == "otomatis" {
		gccSmvState.lastAutoRun = run
	}
}

// syncCaptureWriter menangkap status code + body respons sync manual,
// supaya hasilnya bisa dicatat tanpa mengubah semua jalur error handler.
type syncCaptureWriter struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (w *syncCaptureWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *syncCaptureWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	if w.body.Len() < 4096 {
		w.body.Write(b)
	}
	return w.ResponseWriter.Write(b)
}

func (w *syncCaptureWriter) result() (bool, string) {
	status := w.status
	if status == 0 {
		status = http.StatusOK
	}

	text := bytes.TrimSpace(w.body.Bytes())
	if status >= 400 {
		return false, string(text)
	}

	var parsed struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(text, &parsed); err == nil && parsed.Message != "" {
		return true, parsed.Message
	}
	return true, "Sinkron selesai."
}

type gccSmvSyncStatusResponse struct {
	// Dari DB (permanen)
	LastDataSyncedAt string `json:"lastDataSyncedAt"`
	TotalRows        int    `json:"totalRows"`
	TotalWo          int    `json:"totalWo"`

	// Dari memori backend
	Running        bool           `json:"running"`
	RunningTrigger string         `json:"runningTrigger"`
	RunningSince   string         `json:"runningSince"`
	LastRun        *GccSmvSyncRun `json:"lastRun"`
	LastAutoRun    *GccSmvSyncRun `json:"lastAutoRun"`

	AutoEnabled   bool   `json:"autoEnabled"`
	AutoStartHour int    `json:"autoStartHour"`
	AutoEndHour   int    `json:"autoEndHour"`
	NextAutoSync  string `json:"nextAutoSync"`
	ServerTime    string `json:"serverTime"`
}

// ProcessStyleSyncStatus godoc
// @Summary Status sync Master IE (terakhir / jadwal berikutnya)
// @Tags Process Style
// @Produce json
// @Success 200 {object} gccSmvSyncStatusResponse
// @Router /process-style/sync-status [get]
func (h *Handler) ProcessStyleSyncStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	ctx, cancel := contextWithTimeout(r, 30*time.Second)
	defer cancel()

	info, err := h.Repo.GetGccSmvSyncInfo(ctx)
	if err != nil {
		http.Error(w, "Gagal ambil status sync: "+err.Error(), http.StatusInternalServerError)
		return
	}

	gccSmvState.mu.Lock()
	resp := gccSmvSyncStatusResponse{
		TotalRows:      info.TotalRows,
		TotalWo:        info.TotalWo,
		Running:        gccSmvState.running,
		RunningTrigger: gccSmvState.runningTrigger,
		LastRun:        gccSmvState.lastRun,
		LastAutoRun:    gccSmvState.lastAutoRun,
		AutoEnabled:    gccSmvState.autoEnabled,
		AutoStartHour:  gccSmvState.autoStartHour,
		AutoEndHour:    gccSmvState.autoEndHour,
		NextAutoSync:   formatWIB(gccSmvState.nextAutoSync),
		ServerTime:     formatWIB(time.Now()),
	}
	if gccSmvState.running {
		resp.RunningSince = formatWIB(gccSmvState.runningSince)
	}
	gccSmvState.mu.Unlock()

	if !info.LastSyncedAtUTC.IsZero() {
		resp.LastDataSyncedAt = formatWIB(info.LastSyncedAtUTC)
	}

	writeJSON(w, resp)
}
