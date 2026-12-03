package main

import (
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"klinik-gin/internal/clinic"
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
	router := srv.setupRouter()

	log.Printf("Server Gin berjalan di http://localhost:%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

func (s *server) setupRouter() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// Samakan perilaku routing dengan net/http: kembalikan 405 untuk method salah
	// dan jangan alihkan trailing slash secara otomatis.
	router.HandleMethodNotAllowed = true
	router.RedirectTrailingSlash = false

	router.NoRoute(func(c *gin.Context) {
		writeError(c, http.StatusNotFound, "Endpoint tidak ditemukan")
	})
	router.NoMethod(func(c *gin.Context) {
		writeError(c, http.StatusMethodNotAllowed, "Method tidak diizinkan")
	})

	// Patients
	router.GET("/patients", s.handleListPatients)
	router.POST("/patients", s.handleCreatePatient)
	router.GET("/patients/:id", s.handleGetPatient)
	router.GET("/patients/:id/appointments", s.handleListPatientAppointments)

	// Doctors
	router.GET("/doctors", s.handleListDoctors)
	router.POST("/doctors", s.handleCreateDoctor)
	router.GET("/doctors/:id", s.handleGetDoctor)
	router.DELETE("/doctors/:id", s.handleDeleteDoctor)
	router.GET("/doctors/:id/schedules", s.handleListDoctorSchedules)

	// Services
	router.GET("/services", s.handleListServices)
	router.POST("/services", s.handleCreateService)
	router.GET("/services/:id", s.handleGetService)
	router.PUT("/services/:id", s.handleUpdateService)

	// Schedules
	router.GET("/schedules", s.handleListSchedules)
	router.POST("/schedules", s.handleCreateSchedule)
	router.GET("/schedules/:id", s.handleGetSchedule)
	router.GET("/schedules/:id/availability", s.handleScheduleAvailability)

	// Appointments
	router.GET("/appointments", s.handleListAppointments)
	router.POST("/appointments", s.handleCreateAppointment)
	router.GET("/appointments/:id", s.handleGetAppointment)
	router.PATCH("/appointments/:id/status", s.handleUpdateAppointmentStatus)

	return router
}

func (s *server) handleListPatients(c *gin.Context) {
	c.JSON(http.StatusOK, s.store.ListPatients())
}

func (s *server) handleCreatePatient(c *gin.Context) {
	var in clinic.CreatePatientInput
	if !bindJSONBody(c, &in) {
		return
	}
	patient, err := s.store.CreatePatient(in)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusCreated, patient)
}

func (s *server) handleGetPatient(c *gin.Context) {
	id, ok := parsePositiveID(c, c.Param("id"))
	if !ok {
		return
	}
	patient, err := s.store.GetPatient(id)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, patient)
}

func (s *server) handleListPatientAppointments(c *gin.Context) {
	id, ok := parsePositiveID(c, c.Param("id"))
	if !ok {
		return
	}
	appointments, err := s.store.ListPatientAppointments(id)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, appointments)
}

func (s *server) handleListDoctors(c *gin.Context) {
	c.JSON(http.StatusOK, s.store.ListDoctors())
}

func (s *server) handleCreateDoctor(c *gin.Context) {
	var in clinic.CreateDoctorInput
	if !bindJSONBody(c, &in) {
		return
	}
	doctor, err := s.store.CreateDoctor(in)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusCreated, doctor)
}

func (s *server) handleGetDoctor(c *gin.Context) {
	id, ok := parsePositiveID(c, c.Param("id"))
	if !ok {
		return
	}
	doctor, err := s.store.GetDoctor(id)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, doctor)
}

func (s *server) handleDeleteDoctor(c *gin.Context) {
	id, ok := parsePositiveID(c, c.Param("id"))
	if !ok {
		return
	}
	if err := s.store.DeleteDoctor(id); err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Dokter berhasil dihapus"})
}

func (s *server) handleListDoctorSchedules(c *gin.Context) {
	id, ok := parsePositiveID(c, c.Param("id"))
	if !ok {
		return
	}
	schedules, err := s.store.ListDoctorSchedules(id)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, schedules)
}

func (s *server) handleListServices(c *gin.Context) {
	c.JSON(http.StatusOK, s.store.ListServices())
}

func (s *server) handleCreateService(c *gin.Context) {
	var in clinic.ServiceInput
	if !bindJSONBody(c, &in) {
		return
	}
	svc, err := s.store.CreateService(in)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusCreated, svc)
}

func (s *server) handleGetService(c *gin.Context) {
	id, ok := parsePositiveID(c, c.Param("id"))
	if !ok {
		return
	}
	svc, err := s.store.GetService(id)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, svc)
}

func (s *server) handleUpdateService(c *gin.Context) {
	id, ok := parsePositiveID(c, c.Param("id"))
	if !ok {
		return
	}
	var in clinic.ServiceInput
	if !bindJSONBody(c, &in) {
		return
	}
	svc, err := s.store.UpdateService(id, in)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, svc)
}

func (s *server) handleListSchedules(c *gin.Context) {
	doctorID, ok := parseOptionalQueryInt(c, c.Query("doctor_id"), "doctor_id")
	if !ok {
		return
	}
	c.JSON(http.StatusOK, s.store.ListSchedules(doctorID))
}

func (s *server) handleCreateSchedule(c *gin.Context) {
	var in clinic.CreateScheduleInput
	if !bindJSONBody(c, &in) {
		return
	}
	sch, err := s.store.CreateSchedule(in)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusCreated, sch)
}

func (s *server) handleGetSchedule(c *gin.Context) {
	id, ok := parsePositiveID(c, c.Param("id"))
	if !ok {
		return
	}
	sch, err := s.store.GetSchedule(id)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, sch)
}

func (s *server) handleScheduleAvailability(c *gin.Context) {
	id, ok := parsePositiveID(c, c.Param("id"))
	if !ok {
		return
	}
	avail, err := s.store.GetScheduleAvailability(id, c.Query("date"))
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, avail)
}

func (s *server) handleListAppointments(c *gin.Context) {
	patientID, ok := parseOptionalQueryInt(c, c.Query("patient_id"), "patient_id")
	if !ok {
		return
	}
	scheduleID, ok := parseOptionalQueryInt(c, c.Query("schedule_id"), "schedule_id")
	if !ok {
		return
	}

	appointments, err := s.store.ListAppointments(clinic.AppointmentFilter{
		PatientID:  patientID,
		ScheduleID: scheduleID,
		Date:       strings.TrimSpace(c.Query("date")),
		Status:     strings.TrimSpace(c.Query("status")),
	})
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, appointments)
}

func (s *server) handleCreateAppointment(c *gin.Context) {
	var in clinic.CreateAppointmentInput
	if !bindJSONBody(c, &in) {
		return
	}
	app, err := s.store.CreateAppointment(in)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusCreated, app)
}

func (s *server) handleGetAppointment(c *gin.Context) {
	id, ok := parsePositiveID(c, c.Param("id"))
	if !ok {
		return
	}
	app, err := s.store.GetAppointment(id)
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, app)
}

func (s *server) handleUpdateAppointmentStatus(c *gin.Context) {
	id, ok := parsePositiveID(c, c.Param("id"))
	if !ok {
		return
	}
	var in clinic.UpdateAppointmentStatusInput
	if !bindJSONBody(c, &in) {
		return
	}
	app, err := s.store.UpdateAppointmentStatus(id, strings.TrimSpace(in.Status))
	if err != nil {
		handleStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, app)
}

func bindJSONBody(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	if err := c.ShouldBindJSON(dst); err != nil {
		if errors.Is(err, io.EOF) {
			writeError(c, http.StatusBadRequest, "Body JSON tidak boleh kosong")
			return false
		}
		writeError(c, http.StatusBadRequest, "Format JSON tidak valid")
		return false
	}
	return true
}

func parsePositiveID(c *gin.Context, raw string) (int, bool) {
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		writeError(c, http.StatusBadRequest, "Parameter id harus berupa bilangan bulat positif")
		return 0, false
	}
	return id, true
}

func parseOptionalQueryInt(c *gin.Context, raw, name string) (*int, bool) {
	if strings.TrimSpace(raw) == "" {
		return nil, true
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		writeError(c, http.StatusBadRequest, "Query parameter "+name+" harus berupa bilangan bulat positif")
		return nil, false
	}
	return &val, true
}

func handleStoreError(c *gin.Context, err error) {
	var apiErr *clinic.APIError
	if errors.As(err, &apiErr) {
		writeError(c, apiErr.StatusCode, apiErr.Message)
		return
	}
	writeError(c, http.StatusInternalServerError, "Terjadi kesalahan internal server")
}

func writeError(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, gin.H{"error": message})
}
