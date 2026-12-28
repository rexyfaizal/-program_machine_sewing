package models

// MasterIeStandarTemplateRow = 1 nama proses unik (dari gcc_smv_process) + nilai STANDAR/TARGETAN yang sudah diisi IE.
type MasterIeStandarTemplateRow struct {
	Wo         string   `json:"wo"`    // daftar WO terkait (dipisah koma), hanya informasi
	Style      string   `json:"style"` // daftar Style terkait (dipisah koma), hanya informasi
	NamaProses string   `json:"namaProses"`
	ProsesID   string   `json:"prosesId"`
	Standar    *float64 `json:"standar"`  // waktu standar (detik)
	Targetan   *float64 `json:"targetan"` // pcs per 1 count mesin
}

type MasterIeStandarImportRow struct {
	NamaProses string   `json:"namaProses"`
	Standar    *float64 `json:"standar"`
	Targetan   *float64 `json:"targetan"`
	ExcelRow   int      `json:"excelRow,omitempty"`
}

// Simpan manual 1 nama proses. Nilai null = hapus nilai lama.
type MasterIeStandarSaveRequest struct {
	NamaProses string   `json:"namaProses"`
	Standar    *float64 `json:"standar"`
	Targetan   *float64 `json:"targetan"`
}

type MasterIeStandarSaveResponse struct {
	Status       string `json:"status"`
	Message      string `json:"message"`
	NamaProses   string `json:"namaProses"`
	AffectedRows int    `json:"affectedRows"`
}

type MasterIeStandarImportRequest struct {
	Rows []MasterIeStandarImportRow `json:"rows"`
}

type MasterIeStandarImportError struct {
	ExcelRow   int    `json:"excelRow,omitempty"`
	NamaProses string `json:"namaProses,omitempty"`
	Message    string `json:"message"`
}

type MasterIeStandarImportResponse struct {
	Status   string                       `json:"status"`
	Message  string                       `json:"message"`
	Total    int                          `json:"total"`
	Upserted int                          `json:"upserted"`
	Skipped  int                          `json:"skipped"`
	Errors   []MasterIeStandarImportError `json:"errors,omitempty"`
}
