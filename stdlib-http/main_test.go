package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"klinik-stdlib/internal/clinic"
)

func doRequest(t *testing.T, h http.Handler, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, target, &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestSeedAndCRUDFlow(t *testing.T) {
	srv := &server{store: clinic.NewStore()}
	h := srv.routes()

	// Seed patient harus tersedia.
	rec := doRequest(t, h, http.MethodGet, "/patients/1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// Dokter seed tidak boleh dihapus karena punya schedule ID 1.
	rec = doRequest(t, h, http.MethodDelete, "/doctors/1", nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 when deleting doctor with schedule, got %d", rec.Code)
	}

	// Buat dokter baru lalu hapus, lalu buat lagi untuk memastikan ID tidak bentrok.
	rec = doRequest(t, h, http.MethodPost, "/doctors", map[string]string{
		"name":           "dr. Sinta",
		"specialization": "Gigi",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	rec = doRequest(t, h, http.MethodDelete, "/doctors/2", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting unused doctor, got %d", rec.Code)
	}
	rec = doRequest(t, h, http.MethodPost, "/doctors", map[string]string{
		"name":           "dr. Budi",
		"specialization": "Anak",
	})
	var doc clinic.Doctor
	_ = json.Unmarshal(rec.Body.Bytes(), &doc)
	if doc.ID != 3 {
		t.Fatalf("expected monotonic doctor ID 3, got %d", doc.ID)
	}
}

func TestAppointmentQuotaSessionReuseAndTransitions(t *testing.T) {
	srv := &server{store: clinic.NewStore()}
	h := srv.routes()

	// Buat jadwal kuota 2 pada hari Rabu untuk dokter 1.
	rec := doRequest(t, h, http.MethodPost, "/schedules", map[string]any{
		"doctor_id":  1,
		"day":        "Rabu",
		"start_time": "13:00",
		"end_time":   "16:00",
		"max_quota":  2,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating schedule, got %d: %s", rec.Code, rec.Body.String())
	}
	var sch clinic.Schedule
	_ = json.Unmarshal(rec.Body.Bytes(), &sch)

	// Tanggal hari Selasa harus ditolak untuk jadwal hari Rabu.
	rec = doRequest(t, h, http.MethodPost, "/appointments", map[string]any{
		"patient_id":  1,
		"schedule_id": sch.ID,
		"service_id":  1,
		"date":        "2026-12-08",
		"notes":       "Hari salah",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on weekday mismatch, got %d: %s", rec.Code, rec.Body.String())
	}

	// Buat 2 reservasi pada hari Rabu (2026-12-09).
	for i := 1; i <= 2; i++ {
		rec = doRequest(t, h, http.MethodPost, "/appointments", map[string]any{
			"patient_id":  1,
			"schedule_id": sch.ID,
			"service_id":  1,
			"date":        "2026-12-09",
			"notes":       "Booking",
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("booking %d failed: %d %s", i, rec.Code, rec.Body.String())
		}
	}

	// Booking ke-3 harus ditolak (409 Conflict).
	rec = doRequest(t, h, http.MethodPost, "/appointments", map[string]any{
		"patient_id":  1,
		"schedule_id": sch.ID,
		"service_id":  1,
		"date":        "2026-12-09",
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 when quota full, got %d", rec.Code)
	}

	// Batalkan reservasi sesi 1 (ID 1).
	rec = doRequest(t, h, http.MethodPatch, "/appointments/1/status", map[string]string{
		"status": "CANCELLED",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 cancelling appointment 1, got %d", rec.Code)
	}

	// Reservasi baru harus mendapat session_number 1 (bukan 2 yang sudah dipakai ID 2).
	rec = doRequest(t, h, http.MethodPost, "/appointments", map[string]any{
		"patient_id":  1,
		"schedule_id": sch.ID,
		"service_id":  1,
		"date":        "2026-12-09",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 after cancellation, got %d: %s", rec.Code, rec.Body.String())
	}
	var newApp clinic.Appointment
	_ = json.Unmarshal(rec.Body.Bytes(), &newApp)
	if newApp.SessionNumber != 1 {
		t.Fatalf("expected reused session_number 1, got %d", newApp.SessionNumber)
	}

	// Reservasi yang sudah CANCELLED tidak boleh diaktifkan kembali ke BOOKED.
	rec = doRequest(t, h, http.MethodPatch, "/appointments/1/status", map[string]string{
		"status": "BOOKED",
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 reactivating cancelled appointment, got %d", rec.Code)
	}
}

func TestJSONErrorFallback(t *testing.T) {
	srv := &server{store: clinic.NewStore()}
	h := srv.routes()

	rec := doRequest(t, h, http.MethodGet, "/tidak-ada", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected application/json on 404, got %q", ct)
	}

	rec = doRequest(t, h, http.MethodDelete, "/patients/1", nil)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected application/json on 405, got %q", ct)
	}
}
