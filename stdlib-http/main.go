package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"klinik-stdlib/internal/clinic"
)

type server struct {
	store *clinic.Store
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &server{store: clinic.NewStore()}
	handler := srv.routes()

	log.Printf("Server net/http berjalan di http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal(err)
	}
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()

	// Patients
	mux.HandleFunc("GET /patients", s.handleListPatients)
	mux.HandleFunc("POST /patients", s.handleCreatePatient)
	mux.HandleFunc("GET /patients/{id}", s.handleGetPatient)
	mux.HandleFunc("GET /patients/{id}/appointments", s.handleListPatientAppointments)

	// Doctors
	mux.HandleFunc("GET /doctors", s.handleListDoctors)
	mux.HandleFunc("POST /doctors", s.handleCreateDoctor)
	mux.HandleFunc("GET /doctors/{id}", s.handleGetDoctor)
	mux.HandleFunc("DELETE /doctors/{id}", s.handleDeleteDoctor)
	mux.HandleFunc("GET /doctors/{id}/schedules", s.handleListDoctorSchedules)

	// Services
	mux.HandleFunc("GET /services", s.handleListServices)
	mux.HandleFunc("POST /services", s.handleCreateService)
	mux.HandleFunc("GET /services/{id}", s.handleGetService)
	mux.HandleFunc("PUT /services/{id}", s.handleUpdateService)

	// Schedules
	mux.HandleFunc("GET /schedules", s.handleListSchedules)
	mux.HandleFunc("POST /schedules", s.handleCreateSchedule)
	mux.HandleFunc("GET /schedules/{id}", s.handleGetSchedule)
	mux.HandleFunc("GET /schedules/{id}/availability", s.handleScheduleAvailability)

	// Appointments
	mux.HandleFunc("GET /appointments", s.handleListAppointments)
	mux.HandleFunc("POST /appointments", s.handleCreateAppointment)
	mux.HandleFunc("GET /appointments/{id}", s.handleGetAppointment)
	mux.HandleFunc("PATCH /appointments/{id}/status", s.handleUpdateAppointmentStatus)

	return withJSONFallback(mux)
}

func (s *server) handleListPatients(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.ListPatients())
}

func (s *server) handleCreatePatient(w http.ResponseWriter, r *http.Request) {
	var in clinic.CreatePatientInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	patient, err := s.store.CreatePatient(in)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, patient)
}

func (s *server) handleGetPatient(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	patient, err := s.store.GetPatient(id)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, patient)
}

func (s *server) handleListPatientAppointments(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	appointments, err := s.store.ListPatientAppointments(id)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, appointments)
}

func (s *server) handleListDoctors(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.ListDoctors())
}

func (s *server) handleCreateDoctor(w http.ResponseWriter, r *http.Request) {
	var in clinic.CreateDoctorInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	doctor, err := s.store.CreateDoctor(in)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, doctor)
}

func (s *server) handleGetDoctor(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	doctor, err := s.store.GetDoctor(id)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, doctor)
}

func (s *server) handleDeleteDoctor(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	if err := s.store.DeleteDoctor(id); err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Dokter berhasil dihapus"})
}

func (s *server) handleListDoctorSchedules(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	schedules, err := s.store.ListDoctorSchedules(id)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, schedules)
}

func (s *server) handleListServices(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.ListServices())
}

func (s *server) handleCreateService(w http.ResponseWriter, r *http.Request) {
	var in clinic.ServiceInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	svc, err := s.store.CreateService(in)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, svc)
}

func (s *server) handleGetService(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	svc, err := s.store.GetService(id)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, svc)
}

func (s *server) handleUpdateService(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	var in clinic.ServiceInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	svc, err := s.store.UpdateService(id, in)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, svc)
}

func (s *server) handleListSchedules(w http.ResponseWriter, r *http.Request) {
	doctorID, ok := parseOptionalQueryInt(w, r.URL.Query().Get("doctor_id"), "doctor_id")
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, s.store.ListSchedules(doctorID))
}

func (s *server) handleCreateSchedule(w http.ResponseWriter, r *http.Request) {
	var in clinic.CreateScheduleInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sch, err := s.store.CreateSchedule(in)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sch)
}

func (s *server) handleGetSchedule(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	sch, err := s.store.GetSchedule(id)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sch)
}

func (s *server) handleScheduleAvailability(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	dateStr := r.URL.Query().Get("date")
	avail, err := s.store.GetScheduleAvailability(id, dateStr)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, avail)
}

func (s *server) handleListAppointments(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	patientID, ok := parseOptionalQueryInt(w, q.Get("patient_id"), "patient_id")
	if !ok {
		return
	}
	scheduleID, ok := parseOptionalQueryInt(w, q.Get("schedule_id"), "schedule_id")
	if !ok {
		return
	}

	appointments, err := s.store.ListAppointments(clinic.AppointmentFilter{
		PatientID:  patientID,
		ScheduleID: scheduleID,
		Date:       strings.TrimSpace(q.Get("date")),
		Status:     strings.TrimSpace(q.Get("status")),
	})
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, appointments)
}

func (s *server) handleCreateAppointment(w http.ResponseWriter, r *http.Request) {
	var in clinic.CreateAppointmentInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	app, err := s.store.CreateAppointment(in)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, app)
}

func (s *server) handleGetAppointment(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	app, err := s.store.GetAppointment(id)
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, app)
}

func (s *server) handleUpdateAppointmentStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r.PathValue("id"))
	if !ok {
		return
	}
	var in clinic.UpdateAppointmentStatusInput
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	app, err := s.store.UpdateAppointmentStatus(id, strings.TrimSpace(in.Status))
	if err != nil {
		handleStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, app)
}

func parsePositiveID(w http.ResponseWriter, raw string) (int, bool) {
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Parameter id harus berupa bilangan bulat positif")
		return 0, false
	}
	return id, true
}

func parseOptionalQueryInt(w http.ResponseWriter, raw, name string) (*int, bool) {
	if strings.TrimSpace(raw) == "" {
		return nil, true
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		writeError(w, http.StatusBadRequest, "Query parameter "+name+" harus berupa bilangan bulat positif")
		return nil, false
	}
	return &val, true
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("Body JSON tidak boleh kosong")
		}
		return errors.New("Format JSON tidak valid")
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("Body JSON hanya boleh berisi satu objek")
	}
	return nil
}

func handleStoreError(w http.ResponseWriter, err error) {
	var apiErr *clinic.APIError
	if errors.As(err, &apiErr) {
		writeError(w, apiErr.StatusCode, apiErr.Message)
		return
	}
	writeError(w, http.StatusInternalServerError, "Terjadi kesalahan internal server")
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("gagal menulis respons JSON: %v", err)
	}
}

// withJSONFallback memastikan respons 404/405 bawaan http.ServeMux tetap berformat JSON
// alih-alih plain text.
func withJSONFallback(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fw := &jsonFallbackWriter{ResponseWriter: w}
		next.ServeHTTP(fw, r)
	})
}

type jsonFallbackWriter struct {
	http.ResponseWriter
	intercepted bool
}

func (fw *jsonFallbackWriter) WriteHeader(code int) {
	ct := fw.Header().Get("Content-Type")
	if (code == http.StatusNotFound || code == http.StatusMethodNotAllowed) && !strings.HasPrefix(ct, "application/json") {
		fw.intercepted = true
		fw.Header().Del("X-Content-Type-Options")
		msg := "Endpoint tidak ditemukan"
		if code == http.StatusMethodNotAllowed {
			msg = "Method tidak diizinkan"
		}
		writeError(fw.ResponseWriter, code, msg)
		return
	}
	fw.ResponseWriter.WriteHeader(code)
}

func (fw *jsonFallbackWriter) Write(b []byte) (int, error) {
	if fw.intercepted {
		return len(b), nil
	}
	return fw.ResponseWriter.Write(b)
}
