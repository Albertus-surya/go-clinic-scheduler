package clinic

// Status reservasi yang valid dalam sistem klinik.
const (
	StatusBooked    = "BOOKED"
	StatusCompleted = "COMPLETED"
	StatusCancelled = "CANCELLED"
)

// Patient merepresentasikan data pasien yang terdaftar di klinik.
type Patient struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

// Doctor merepresentasikan data dokter beserta spesialisasinya.
type Doctor struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Specialization string `json:"specialization"`
}

// Service merepresentasikan jenis layanan medis dan biayanya.
type Service struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// Schedule merepresentasikan jadwal praktik tetap dokter per hari dan kuota maksimalnya.
type Schedule struct {
	ID        int    `json:"id"`
	DoctorID  int    `json:"doctor_id"`
	Day       string `json:"day"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	MaxQuota  int    `json:"max_quota"`
}

// Appointment merepresentasikan transaksi reservasi janji temu pasien.
type Appointment struct {
	ID            int     `json:"id"`
	PatientID     int     `json:"patient_id"`
	DoctorID      int     `json:"doctor_id"`
	ScheduleID    int     `json:"schedule_id"`
	ServiceID     int     `json:"service_id"`
	Date          string  `json:"date"`
	SessionNumber int     `json:"session_number"`
	TotalFee      float64 `json:"total_fee"`
	Status        string  `json:"status"`
	Notes         string  `json:"notes"`
}

// ScheduleAvailability merangkum informasi sisa kuota jadwal pada tanggal tertentu.
type ScheduleAvailability struct {
	ScheduleID     int    `json:"schedule_id"`
	DoctorID       int    `json:"doctor_id"`
	Day            string `json:"day"`
	Date           string `json:"date"`
	MaxQuota       int    `json:"max_quota"`
	ActiveBookings int    `json:"active_bookings"`
	RemainingQuota int    `json:"remaining_quota"`
}

// CreatePatientInput adalah payload request untuk mendaftarkan pasien baru.
type CreatePatientInput struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

// CreateDoctorInput adalah payload request untuk menambahkan dokter baru.
type CreateDoctorInput struct {
	Name           string `json:"name"`
	Specialization string `json:"specialization"`
}

// ServiceInput adalah payload request untuk membuat atau memperbarui layanan.
type ServiceInput struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// CreateScheduleInput adalah payload request untuk membuat jadwal praktik dokter.
type CreateScheduleInput struct {
	DoctorID  int    `json:"doctor_id"`
	Day       string `json:"day"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	MaxQuota  int    `json:"max_quota"`
}

// CreateAppointmentInput adalah payload request untuk membuat reservasi baru.
// Field turunan seperti doctor_id, total_fee, session_number, dan status
// dihitung di sisi server agar tidak bisa dimanipulasi oleh client.
type CreateAppointmentInput struct {
	PatientID  int    `json:"patient_id"`
	ScheduleID int    `json:"schedule_id"`
	ServiceID  int    `json:"service_id"`
	Date       string `json:"date"`
	Notes      string `json:"notes"`
}

// UpdateAppointmentStatusInput adalah payload request untuk mengubah status reservasi.
type UpdateAppointmentStatusInput struct {
	Status string `json:"status"`
}

// AppointmentFilter digunakan untuk menyaring daftar reservasi berdasarkan query parameter.
type AppointmentFilter struct {
	PatientID  *int
	ScheduleID *int
	Date       string
	Status     string
}
