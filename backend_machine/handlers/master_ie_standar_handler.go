package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"backend_machine/models"
)

// MasterIeStandarTemplate godoc
// @Summary Template STANDAR/TARGETAN per nama proses (unik)
// @Tags Master IE
// @Produce json
// @Router /master-ie/standar/template [get]
func (h *Handler) MasterIeStandarTemplate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	ctx, cancel := contextWithTimeout(r, 60*time.Second)
	defer cancel()

	query := r.URL.Query()
	filter := models.GccSmvListFilter{
		Q:      strings.TrimSpace(query.Get("q")),
		Wo:     strings.TrimSpace(query.Get("wo")),
		Style:  strings.TrimSpace(query.Get("style")),
		Buyer:  strings.TrimSpace(query.Get("buyer")),
		Mesin:  strings.TrimSpace(query.Get("mesin")),
		Proses: strings.TrimSpace(query.Get("proses")),
		Status: strings.TrimSpace(query.Get("status")),
	}

	rows, err := h.Repo.ListMasterIeStandarTemplate(ctx, filter)
	if err != nil {
		http.Error(w, "Gagal ambil template STANDAR/TARGETAN: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]any{
		"status": "ok",
		"total":  len(rows),
		"rows":   rows,
	})
}

// MasterIeStandarSave godoc
// @Summary Simpan manual STANDAR/TARGETAN 1 nama proses (edit / tambah)
// @Tags Master IE
// @Accept json
// @Produce json
// @Param body body models.MasterIeStandarSaveRequest true "Nama proses + nilai"
// @Success 200 {object} models.MasterIeStandarSaveResponse
// @Router /master-ie/standar/save [post]
func (h *Handler) MasterIeStandarSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	var input models.MasterIeStandarSaveRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Body JSON tidak valid: "+err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := contextWithTimeout(r, 30*time.Second)
	defer cancel()

	result, err := h.Repo.SaveMasterIeStandar(ctx, input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, result)
}

// MasterIeStandarImport godoc
// @Summary Import STANDAR/TARGETAN per nama proses
// @Tags Master IE
// @Accept json
// @Produce json
// @Param body body models.MasterIeStandarImportRequest true "Baris import"
// @Success 200 {object} models.MasterIeStandarImportResponse
// @Router /master-ie/standar/import [post]
func (h *Handler) MasterIeStandarImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	var input models.MasterIeStandarImportRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Body JSON tidak valid: "+err.Error(), http.StatusBadRequest)
		return
	}
	if len(input.Rows) == 0 {
		http.Error(w, "rows kosong", http.StatusBadRequest)
		return
	}

	ctx, cancel := contextWithTimeout(r, 120*time.Second)
	defer cancel()

	result, err := h.Repo.ImportMasterIeStandar(ctx, input)
	if err != nil {
		http.Error(w, "Gagal import STANDAR/TARGETAN: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, result)
}
