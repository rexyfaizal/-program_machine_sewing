package main

import (
	"context"
	"errors"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"backend_machine/handlers"
	"backend_machine/repository"
)

// Default: tiap 1 jam, mulai jam 07:00 sampai 18:00 (Asia/Jakarta).
const (
	defaultGccSmvAutoSyncStartHour = 7
	defaultGccSmvAutoSyncEndHour   = 18
)

func envBoolDefault(key string, def bool) bool {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch raw {
	case "":
		return def
	case "0", "false", "no", "off":
		return false
	default:
		return true
	}
}

func envHourDefault(key string, def int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 || n > 23 {
		log.Printf("GCC auto sync: %s=%q tidak valid, pakai default %d", key, raw, def)
		return def
	}
	return n
}

// nextGccSmvSyncTime mengembalikan jam bulat berikutnya (menit 00) dalam rentang [startHour, endHour].
func nextGccSmvSyncTime(now time.Time, startHour, endHour int) time.Time {
	candidate := now.Truncate(time.Hour).Add(time.Hour)

	for i := 0; i < 48; i++ {
		h := candidate.Hour()
		if h >= startHour && h <= endHour {
			return candidate
		}
		candidate = candidate.Add(time.Hour)
	}

	return candidate
}

func startGccSmvAutoSyncScheduler(repo *repository.Repository) {
	if !envBoolDefault("GCC_SMV_AUTO_SYNC_ENABLED", true) {
		handlers.SetGccSmvAutoSyncSchedule(false, 0, 0)
		log.Println("GCC auto sync Master IE nonaktif (GCC_SMV_AUTO_SYNC_ENABLED=false)")
		return
	}

	startHour := envHourDefault("GCC_SMV_AUTO_SYNC_START_HOUR", defaultGccSmvAutoSyncStartHour)
	endHour := envHourDefault("GCC_SMV_AUTO_SYNC_END_HOUR", defaultGccSmvAutoSyncEndHour)
	if startHour > endHour {
		log.Printf("GCC auto sync: start hour %d > end hour %d, pakai default", startHour, endHour)
		startHour = defaultGccSmvAutoSyncStartHour
		endHour = defaultGccSmvAutoSyncEndHour
	}

	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		log.Println("GCC auto sync: gagal load Asia/Jakarta, pakai time.Local:", err)
		loc = time.Local
	}

	handlers.SetGccSmvAutoSyncSchedule(true, startHour, endHour)

	go func() {
		log.Printf(
			"GCC auto sync Master IE aktif: tiap 1 jam, %02d:00 - %02d:00 (%s)",
			startHour,
			endHour,
			loc.String(),
		)

		for {
			now := time.Now().In(loc)
			next := nextGccSmvSyncTime(now, startHour, endHour)
			handlers.SetGccSmvNextAutoSync(next)
			log.Printf("GCC auto sync berikutnya: %s", next.Format("2006-01-02 15:04"))

			time.Sleep(time.Until(next))

			runGccSmvAutoSyncOnce(repo)
		}
	}()
}

func runGccSmvAutoSyncOnce(repo *repository.Repository) {
	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Minute)
	defer cancel()

	summary, err := handlers.RunGccSmvAutoSync(ctx, repo)
	if err != nil {
		if errors.Is(err, handlers.ErrGccSmvSyncBusy) {
			log.Println("GCC auto sync dilewati: sync lain masih berjalan")
			return
		}
		log.Printf("GCC auto sync GAGAL (%s): %v", time.Since(started).Round(time.Second), err)
		return
	}

	log.Printf("GCC auto sync selesai (%s): %s", time.Since(started).Round(time.Second), summary)
}
