package clinic

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// APIError merepresentasikan error bisnis atau validasi beserta kode status HTTP-nya.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return e.Message
}

// Pemetaan nama hari dalam bahasa Indonesia ke time.Weekday milik Go.
var weekdayByIndonesian = map[string]time.Weekday{
	"senin":  time.Monday,
	"selasa": time.Tuesday,
	"rabu":   time.Wednesday,
	"kamis":  time.Thursday,
	"jumat":  time.Friday,
	"sabtu":  time.Saturday,
	"minggu": time.Sunday,
}

var indonesianByWeekday = map[time.Weekday]string{
	time.Monday:    "Senin",
	time.Tuesday:   "Selasa",
	time.Wednesday: "Rabu",
	time.Thursday:  "Kamis",
	time.Friday:    "Jumat",
	time.Saturday:  "Sabtu",
	time.Sunday:    "Minggu",
}

// Store menyimpan seluruh data klinik di memori dengan sinkronisasi RWMutex
// agar aman diakses secara bersamaan oleh banyak goroutine.
type Store struct {
	mu sync.RWMutex

	patients     []Patient
	doctors      []Doctor
	services     []Service
	schedules    []Schedule
	appointments []Appointment

	// Counter ID terpisah agar ID tidak pernah bentrok setelah operasi DELETE.
	nextPatientID     int
	nextDoctorID      int
	nextServiceID     int
	nextScheduleID    int
	nextAppointmentID int
}

// NewStore menginisialisasi Store beserta data awal (seed data) sesuai spesifikasi.
func NewStore() *Store {
	return &Store{
		patients: []Patient{
			{ID: 1, Name: "Rina Wijaya", Phone: "081234567890"},
		},
		doctors: []Doctor{
			{ID: 1, Name: "dr. Hendra Kusuma", Specialization: "Poli Umum"},
		},
		services: []Service{
			{ID: 1, Name: "Konsultasi Umum", Price: 150000},
		},
		schedules: []Schedule{
			{
				ID:        1,
				DoctorID:  1,
				Day:       "Senin",
				StartTime: "08:00",
				EndTime:   "12:00",
				MaxQuota:  5,
			},
		},
		appointments:      make([]Appointment, 0),
		nextPatientID:     2,
		nextDoctorID:      2,
		nextServiceID:     2,
		nextScheduleID:    2,
		nextAppointmentID: 1,
	}
}

// ListPatients mengembalikan salinan seluruh data pasien.
func (s *Store) ListPatients() []Patient {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Patient, len(s.patients))
	copy(result, s.patients)
	return result
}

// GetPatient mencari satu pasien berdasarkan ID.
func (s *Store) GetPatient(id int) (Patient, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, p := range s.patients {
		if p.ID == id {
			return p, nil
		}
	}
	return Patient{}, &APIError{StatusCode: http.StatusNotFound, Message: "Pasien tidak ditemukan"}
}

// CreatePatient memvalidasi dan menyimpan pasien baru.
func (s *Store) CreatePatient(in CreatePatientInput) (Patient, error) {
	name := strings.TrimSpace(in.Name)
	phone := strings.TrimSpace(in.Phone)
	if name == "" || phone == "" {
		return Patient{}, &APIError{StatusCode: http.StatusBadRequest, Message: "Field name dan phone wajib diisi"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	patient := Patient{
		ID:    s.nextPatientID,
		Name:  name,
		Phone: phone,
	}
	s.nextPatientID++
	s.patients = append(s.patients, patient)
	return patient, nil
}

// ListDoctors mengembalikan salinan seluruh data dokter.
func (s *Store) ListDoctors() []Doctor {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Doctor, len(s.doctors))
	copy(result, s.doctors)
	return result
}

// GetDoctor mencari satu dokter berdasarkan ID.
func (s *Store) GetDoctor(id int) (Doctor, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, d := range s.doctors {
		if d.ID == id {
			return d, nil
		}
	}
	return Doctor{}, &APIError{StatusCode: http.StatusNotFound, Message: "Dokter tidak ditemukan"}
}

// CreateDoctor memvalidasi dan menyimpan data dokter baru.
func (s *Store) CreateDoctor(in CreateDoctorInput) (Doctor, error) {
	name := strings.TrimSpace(in.Name)
	spec := strings.TrimSpace(in.Specialization)
	if name == "" || spec == "" {
		return Doctor{}, &APIError{StatusCode: http.StatusBadRequest, Message: "Field name dan specialization wajib diisi"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	doctor := Doctor{
		ID:             s.nextDoctorID,
		Name:           name,
		Specialization: spec,
	}
	s.nextDoctorID++
	s.doctors = append(s.doctors, doctor)
	return doctor, nil
}

// DeleteDoctor menghapus dokter jika tidak memiliki jadwal maupun riwayat reservasi.
func (s *Store) DeleteDoctor(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	doctorIdx := -1
	for i, d := range s.doctors {
		if d.ID == id {
			doctorIdx = i
			break
		}
	}
	if doctorIdx == -1 {
		return &APIError{StatusCode: http.StatusNotFound, Message: "Dokter tidak ditemukan"}
	}

	for _, sch := range s.schedules {
		if sch.DoctorID == id {
			return &APIError{
				StatusCode: http.StatusConflict,
				Message:    "Dokter tidak dapat dihapus karena masih memiliki jadwal atau riwayat reservasi",
			}
		}
	}
	for _, app := range s.appointments {
		if app.DoctorID == id {
			return &APIError{
				StatusCode: http.StatusConflict,
				Message:    "Dokter tidak dapat dihapus karena masih memiliki jadwal atau riwayat reservasi",
			}
		}
	}

	s.doctors = append(s.doctors[:doctorIdx], s.doctors[doctorIdx+1:]...)
	return nil
}

// ListServices mengembalikan salinan seluruh layanan klinik.
func (s *Store) ListServices() []Service {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Service, len(s.services))
	copy(result, s.services)
	return result
}

// GetService mencari satu layanan berdasarkan ID.
func (s *Store) GetService(id int) (Service, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, svc := range s.services {
		if svc.ID == id {
			return svc, nil
		}
	}
	return Service{}, &APIError{StatusCode: http.StatusNotFound, Message: "Layanan tidak ditemukan"}
}

// CreateService memvalidasi dan menambahkan layanan medis baru.
func (s *Store) CreateService(in ServiceInput) (Service, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || in.Price <= 0 {
		return Service{}, &APIError{StatusCode: http.StatusBadRequest, Message: "Field name wajib diisi dan price harus lebih dari 0"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	svc := Service{
		ID:    s.nextServiceID,
		Name:  name,
		Price: in.Price,
	}
	s.nextServiceID++
	s.services = append(s.services, svc)
	return svc, nil
}

// UpdateService memperbarui nama dan harga layanan yang sudah ada.
func (s *Store) UpdateService(id int, in ServiceInput) (Service, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || in.Price <= 0 {
		return Service{}, &APIError{StatusCode: http.StatusBadRequest, Message: "Field name wajib diisi dan price harus lebih dari 0"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.services {
		if s.services[i].ID == id {
			s.services[i].Name = name
			s.services[i].Price = in.Price
			return s.services[i], nil
		}
	}
	return Service{}, &APIError{StatusCode: http.StatusNotFound, Message: "Layanan tidak ditemukan"}
}

// ListSchedules mengembalikan seluruh jadwal praktik, atau menyaring berdasarkan doctorID jika non-nil.
func (s *Store) ListSchedules(doctorID *int) []Schedule {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Schedule, 0)
	for _, sch := range s.schedules {
		if doctorID != nil && sch.DoctorID != *doctorID {
			continue
		}
		result = append(result, sch)
	}
	return result
}

// GetSchedule mencari satu jadwal berdasarkan ID.
func (s *Store) GetSchedule(id int) (Schedule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, sch := range s.schedules {
		if sch.ID == id {
			return sch, nil
		}
	}
	return Schedule{}, &APIError{StatusCode: http.StatusNotFound, Message: "Jadwal tidak ditemukan"}
}

// ListDoctorSchedules mengembalikan seluruh jadwal milik dokter tertentu.
func (s *Store) ListDoctorSchedules(doctorID int) ([]Schedule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.doctorExistsLocked(doctorID) {
		return nil, &APIError{StatusCode: http.StatusNotFound, Message: "Dokter tidak ditemukan"}
	}

	result := make([]Schedule, 0)
	for _, sch := range s.schedules {
		if sch.DoctorID == doctorID {
			result = append(result, sch)
		}
	}
	return result, nil
}

// CreateSchedule memvalidasi data jadwal, memastikan tidak bentrok, lalu menyimpannya.
func (s *Store) CreateSchedule(in CreateScheduleInput) (Schedule, error) {
	if in.DoctorID <= 0 {
		return Schedule{}, &APIError{StatusCode: http.StatusBadRequest, Message: "Field doctor_id wajib diisi dengan nilai positif"}
	}
	normalizedDay, err := normalizeDay(in.Day)
	if err != nil {
		return Schedule{}, err
	}
	startParsed, endParsed, err := validateTimeRange(in.StartTime, in.EndTime)
	if err != nil {
		return Schedule{}, err
	}
	if in.MaxQuota <= 0 {
		return Schedule{}, &APIError{StatusCode: http.StatusBadRequest, Message: "Field max_quota harus lebih dari 0"}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.doctorExistsLocked(in.DoctorID) {
		return Schedule{}, &APIError{StatusCode: http.StatusNotFound, Message: "Dokter tidak ditemukan"}
	}

	// Tolak jadwal baru jika jam praktiknya tumpang tindih dengan jadwal dokter yang sudah ada di hari sama.
	for _, existing := range s.schedules {
		if existing.DoctorID != in.DoctorID || existing.Day != normalizedDay {
			continue
		}
		exStart, _ := time.Parse("15:04", existing.StartTime)
		exEnd, _ := time.Parse("15:04", existing.EndTime)
		if startParsed.Before(exEnd) && endParsed.After(exStart) {
			return Schedule{}, &APIError{
				StatusCode: http.StatusConflict,
				Message:    fmt.Sprintf("Jadwal dokter bentrok dengan jadwal ID %d (%s %s-%s)", existing.ID, existing.Day, existing.StartTime, existing.EndTime),
			}
		}
	}

	sch := Schedule{
		ID:        s.nextScheduleID,
		DoctorID:  in.DoctorID,
		Day:       normalizedDay,
		StartTime: startParsed.Format("15:04"),
		EndTime:   endParsed.Format("15:04"),
		MaxQuota:  in.MaxQuota,
	}
	s.nextScheduleID++
	s.schedules = append(s.schedules, sch)
	return sch, nil
}

// GetScheduleAvailability menghitung jumlah reservasi aktif dan sisa kuota pada tanggal tertentu.
func (s *Store) GetScheduleAvailability(scheduleID int, dateStr string) (ScheduleAvailability, error) {
	parsedDate, err := validateDate(dateStr)
	if err != nil {
		return ScheduleAvailability{}, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	sch, found := s.findScheduleLocked(scheduleID)
	if !found {
		return ScheduleAvailability{}, &APIError{StatusCode: http.StatusNotFound, Message: "Jadwal tidak ditemukan"}
	}

	expectedWeekday := weekdayByIndonesian[strings.ToLower(sch.Day)]
	if parsedDate.Weekday() != expectedWeekday {
		return ScheduleAvailability{}, &APIError{
			StatusCode: http.StatusBadRequest,
			Message:    fmt.Sprintf("Tanggal %s adalah hari %s, tidak sesuai dengan jadwal dokter pada hari %s", parsedDate.Format("2006-01-02"), indonesianByWeekday[parsedDate.Weekday()], sch.Day),
		}
	}

	activeCount := 0
	formattedDate := parsedDate.Format("2006-01-02")
	for _, app := range s.appointments {
		if app.ScheduleID == scheduleID && app.Date == formattedDate && app.Status != StatusCancelled {
			activeCount++
		}
	}

	remaining := sch.MaxQuota - activeCount
	if remaining < 0 {
		remaining = 0
	}

	return ScheduleAvailability{
		ScheduleID:     sch.ID,
		DoctorID:       sch.DoctorID,
		Day:            sch.Day,
		Date:           formattedDate,
		MaxQuota:       sch.MaxQuota,
		ActiveBookings: activeCount,
		RemainingQuota: remaining,
	}, nil
}

// ListAppointments mengembalikan daftar reservasi sesuai filter yang diberikan.
func (s *Store) ListAppointments(filter AppointmentFilter) ([]Appointment, error) {
	if filter.Date != "" {
		if _, err := validateDate(filter.Date); err != nil {
			return nil, err
		}
	}
	if filter.Status != "" && !isValidStatus(filter.Status) {
		return nil, &APIError{StatusCode: http.StatusBadRequest, Message: "Status harus bernilai BOOKED, COMPLETED, atau CANCELLED"}
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Appointment, 0)
	for _, app := range s.appointments {
		if filter.PatientID != nil && app.PatientID != *filter.PatientID {
			continue
		}
		if filter.ScheduleID != nil && app.ScheduleID != *filter.ScheduleID {
			continue
		}
		if filter.Date != "" && app.Date != filter.Date {
			continue
		}
		if filter.Status != "" && app.Status != filter.Status {
			continue
		}
		result = append(result, app)
	}
	return result, nil
}

// GetAppointment mencari satu reservasi berdasarkan ID.
func (s *Store) GetAppointment(id int) (Appointment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, app := range s.appointments {
		if app.ID == id {
			return app, nil
		}
	}
	return Appointment{}, &APIError{StatusCode: http.StatusNotFound, Message: "Reservasi tidak ditemukan"}
}

// ListPatientAppointments mengembalikan seluruh riwayat reservasi milik pasien tertentu.
func (s *Store) ListPatientAppointments(patientID int) ([]Appointment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.patientExistsLocked(patientID) {
		return nil, &APIError{StatusCode: http.StatusNotFound, Message: "Pasien tidak ditemukan"}
	}

	result := make([]Appointment, 0)
	for _, app := range s.appointments {
		if app.PatientID == patientID {
			result = append(result, app)
		}
	}
	return result, nil
}

// CreateAppointment memvalidasi relasi, kesesuaian hari, kuota sesi, dan mengisi nomor sesi terkecil yang tersedia.
func (s *Store) CreateAppointment(in CreateAppointmentInput) (Appointment, error) {
	if in.PatientID <= 0 || in.ScheduleID <= 0 || in.ServiceID <= 0 {
		return Appointment{}, &APIError{
			StatusCode: http.StatusBadRequest,
			Message:    "Field patient_id, schedule_id, dan service_id wajib diisi dengan nilai positif",
		}
	}
	parsedDate, err := validateDate(in.Date)
	if err != nil {
		return Appointment{}, err
	}
	formattedDate := parsedDate.Format("2006-01-02")

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.patientExistsLocked(in.PatientID) {
		return Appointment{}, &APIError{StatusCode: http.StatusNotFound, Message: "Pasien tidak ditemukan"}
	}
	sch, ok := s.findScheduleLocked(in.ScheduleID)
	if !ok {
		return Appointment{}, &APIError{StatusCode: http.StatusNotFound, Message: "Jadwal tidak ditemukan"}
	}
	svc, ok := s.findServiceLocked(in.ServiceID)
	if !ok {
		return Appointment{}, &APIError{StatusCode: http.StatusNotFound, Message: "Layanan tidak ditemukan"}
	}

	expectedWeekday := weekdayByIndonesian[strings.ToLower(sch.Day)]
	if parsedDate.Weekday() != expectedWeekday {
		return Appointment{}, &APIError{
			StatusCode: http.StatusBadRequest,
			Message:    fmt.Sprintf("Tanggal %s adalah hari %s, tidak sesuai dengan jadwal dokter pada hari %s", formattedDate, indonesianByWeekday[parsedDate.Weekday()], sch.Day),
		}
	}

	// Catat nomor sesi aktif agar pembatalan (CANCELLED) tidak memicu nomor sesi ganda.
	usedSessions := make(map[int]bool)
	activeCount := 0
	for _, app := range s.appointments {
		if app.ScheduleID == in.ScheduleID && app.Date == formattedDate && app.Status != StatusCancelled {
			activeCount++
			usedSessions[app.SessionNumber] = true
		}
	}

	if activeCount >= sch.MaxQuota {
		return Appointment{}, &APIError{
			StatusCode: http.StatusConflict,
			Message:    "Kuota jadwal untuk tanggal tersebut sudah penuh",
		}
	}

	sessionNumber := 0
	for num := 1; num <= sch.MaxQuota; num++ {
		if !usedSessions[num] {
			sessionNumber = num
			break
		}
	}

	appointment := Appointment{
		ID:            s.nextAppointmentID,
		PatientID:     in.PatientID,
		DoctorID:      sch.DoctorID,
		ScheduleID:    in.ScheduleID,
		ServiceID:     in.ServiceID,
		Date:          formattedDate,
		SessionNumber: sessionNumber,
		TotalFee:      svc.Price,
		Status:        StatusBooked,
		Notes:         strings.TrimSpace(in.Notes),
	}
	s.nextAppointmentID++
	s.appointments = append(s.appointments, appointment)
	return appointment, nil
}

// UpdateAppointmentStatus memperbarui status reservasi dengan menjaga aturan transisi status.
func (s *Store) UpdateAppointmentStatus(id int, newStatus string) (Appointment, error) {
	if !isValidStatus(newStatus) {
		return Appointment{}, &APIError{
			StatusCode: http.StatusBadRequest,
			Message:    "Status harus bernilai BOOKED, COMPLETED, atau CANCELLED",
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.appointments {
		if s.appointments[i].ID != id {
			continue
		}

		current := s.appointments[i].Status
		if current == newStatus {
			return s.appointments[i], nil
		}
		// Status akhir (COMPLETED atau CANCELLED) tidak boleh diubah ke status lain
		// agar riwayat transaksi dan batas kuota tetap konsisten.
		if current == StatusCompleted {
			return Appointment{}, &APIError{
				StatusCode: http.StatusConflict,
				Message:    "Reservasi yang sudah COMPLETED tidak dapat diubah statusnya",
			}
		}
		if current == StatusCancelled {
			return Appointment{}, &APIError{
				StatusCode: http.StatusConflict,
				Message:    "Reservasi yang sudah CANCELLED tidak dapat diaktifkan kembali; silakan buat reservasi baru",
			}
		}

		s.appointments[i].Status = newStatus
		return s.appointments[i], nil
	}

	return Appointment{}, &APIError{StatusCode: http.StatusNotFound, Message: "Reservasi tidak ditemukan"}
}

func (s *Store) patientExistsLocked(id int) bool {
	for _, p := range s.patients {
		if p.ID == id {
			return true
		}
	}
	return false
}

func (s *Store) doctorExistsLocked(id int) bool {
	for _, d := range s.doctors {
		if d.ID == id {
			return true
		}
	}
	return false
}

func (s *Store) findServiceLocked(id int) (Service, bool) {
	for _, svc := range s.services {
		if svc.ID == id {
			return svc, true
		}
	}
	return Service{}, false
}

func (s *Store) findScheduleLocked(id int) (Schedule, bool) {
	for _, sch := range s.schedules {
		if sch.ID == id {
			return sch, true
		}
	}
	return Schedule{}, false
}

func normalizeDay(raw string) (string, error) {
	key := strings.ToLower(strings.TrimSpace(raw))
	weekday, ok := weekdayByIndonesian[key]
	if !ok {
		return "", &APIError{
			StatusCode: http.StatusBadRequest,
			Message:    "Field day harus berupa nama hari yang valid (Senin, Selasa, Rabu, Kamis, Jumat, Sabtu, atau Minggu)",
		}
	}
	return indonesianByWeekday[weekday], nil
}

func validateTimeRange(startStr, endStr string) (time.Time, time.Time, error) {
	startParsed, err := time.Parse("15:04", strings.TrimSpace(startStr))
	if err != nil {
		return time.Time{}, time.Time{}, &APIError{
			StatusCode: http.StatusBadRequest,
			Message:    "Format start_time harus HH:MM (contoh: 08:00)",
		}
	}
	endParsed, err := time.Parse("15:04", strings.TrimSpace(endStr))
	if err != nil {
		return time.Time{}, time.Time{}, &APIError{
			StatusCode: http.StatusBadRequest,
			Message:    "Format end_time harus HH:MM (contoh: 12:00)",
		}
	}
	if !startParsed.Before(endParsed) {
		return time.Time{}, time.Time{}, &APIError{
			StatusCode: http.StatusBadRequest,
			Message:    "start_time harus lebih awal daripada end_time",
		}
	}
	return startParsed, endParsed, nil
}

func validateDate(dateStr string) (time.Time, error) {
	trimmed := strings.TrimSpace(dateStr)
	if trimmed == "" {
		return time.Time{}, &APIError{
			StatusCode: http.StatusBadRequest,
			Message:    "Tanggal wajib diisi dengan format YYYY-MM-DD",
		}
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, &APIError{
			StatusCode: http.StatusBadRequest,
			Message:    "Format tanggal harus YYYY-MM-DD (contoh: 2026-12-07)",
		}
	}
	return parsed, nil
}

func isValidStatus(status string) bool {
	return status == StatusBooked || status == StatusCompleted || status == StatusCancelled
}
