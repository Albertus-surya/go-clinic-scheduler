# API Reservasi & Jadwal Klinik (Go)

Proyek ini menyediakan dua versi REST API dengan endpoint, validasi, dan data awal yang sama:

- `stdlib-http/` — memakai package bawaan Go (`net/http`, Go 1.22+) tanpa library tambahan.
- `gin-framework/` — memakai framework Gin (`github.com/gin-gonic/gin`).

Semua data disimpan di memori (*in-memory*), sehingga data akan kembali ke kondisi awal setiap kali server dimatikan dan dijalankan ulang.

---

## Struktur Utama

```text
stdlib-http/     # Server dengan net/http bawaan Go
gin-framework/   # Server dengan framework Gin
```

---

## Cara Menjalankan

Pastikan Go 1.22 atau lebih baru sudah terpasang (`go version`).

### 1. Menjalankan salah satu server

Pilih folder yang ingin dicoba, lalu jalankan:

```bash
# Versi net/http bawaan Go
cd stdlib-http
go run main.go
```

atau:

```bash
# Versi framework Gin
cd gin-framework
go run main.go
```

Secara default server berjalan di `http://localhost:8080`.

### 2. Menjalankan keduanya bersamaan (opsional)

Jika ingin membandingkan langsung, jalankan di dua terminal dengan port berbeda:

```bash
# Terminal 1 (net/http di port 8081)
cd stdlib-http && PORT=8081 go run main.go

# Terminal 2 (Gin di port 8082)
cd gin-framework && PORT=8082 go run main.go
```

### 3. Menjalankan unit test

```bash
cd stdlib-http && go test -v ./...
cd gin-framework && go test -v ./...
```

---

## Data Awal (Seed Data)

Begitu server menyala, data berikut sudah tersedia otomatis sehingga bisa langsung dipakai untuk testing:

- **Patient (`id: 1`)**: `Rina Wijaya` (`081234567890`)
- **Doctor (`id: 1`)**: `dr. Hendra Kusuma` (`Poli Umum`)
- **Service (`id: 1`)**: `Konsultasi Umum` (harga `150000`)
- **Schedule (`id: 1`)**: Dokter `1`, hari `Senin`, jam `08:00`–`12:00`, kuota `5` pasien per tanggal

---

## Daftar Endpoint

### Pasien (`/patients`)
| Method | Endpoint | Kegunaan |
| :--- | :--- | :--- |
| `GET` | `/patients` | Ambil semua data pasien |
| `POST` | `/patients` | Daftar pasien baru (`name`, `phone`) |
| `GET` | `/patients/{id}` | Ambil 1 pasien berdasarkan `id` |
| `GET` | `/patients/{id}/appointments` | Ambil riwayat reservasi milik pasien |

### Dokter (`/doctors`)
| Method | Endpoint | Kegunaan |
| :--- | :--- | :--- |
| `GET` | `/doctors` | Ambil semua data dokter |
| `POST` | `/doctors` | Tambah dokter baru (`name`, `specialization`) |
| `GET` | `/doctors/{id}` | Ambil 1 dokter berdasarkan `id` |
| `DELETE` | `/doctors/{id}` | Hapus dokter (ditolak `409` jika masih punya jadwal/reservasi) |
| `GET` | `/doctors/{id}/schedules` | Ambil semua jadwal milik dokter |

### Layanan (`/services`)
| Method | Endpoint | Kegunaan |
| :--- | :--- | :--- |
| `GET` | `/services` | Ambil semua layanan klinik |
| `POST` | `/services` | Tambah layanan (`name` wajib, `price > 0`) |
| `GET` | `/services/{id}` | Ambil 1 layanan berdasarkan `id` |
| `PUT` | `/services/{id}` | Ubah `name` dan `price` layanan |

### Jadwal (`/schedules`)
| Method | Endpoint | Kegunaan |
| :--- | :--- | :--- |
| `GET` | `/schedules` | Ambil semua jadwal (bisa filter `?doctor_id=1`) |
| `POST` | `/schedules` | Buat jadwal (`doctor_id`, `day`, `start_time`, `end_time`, `max_quota`) |
| `GET` | `/schedules/{id}` | Ambil 1 jadwal berdasarkan `id` |
| `GET` | `/schedules/{id}/availability?date=YYYY-MM-DD` | Cek jumlah booking aktif dan sisa kuota di tanggal tertentu |

### Reservasi (`/appointments`)
| Method | Endpoint | Kegunaan |
| :--- | :--- | :--- |
| `GET` | `/appointments` | Ambil semua reservasi (bisa filter `?patient_id=`, `?schedule_id=`, `?date=`, `?status=`) |
| `POST` | `/appointments` | Buat reservasi baru (`patient_id`, `schedule_id`, `service_id`, `date`, `notes`) |
| `GET` | `/appointments/{id}` | Ambil 1 reservasi berdasarkan `id` |
| `PATCH` | `/appointments/{id}/status` | Ubah status reservasi (`BOOKED`, `COMPLETED`, atau `CANCELLED`) |

---

## Panduan Testing (`curl`)

Jalankan langkah-langkah di bawah secara berurutan dari kondisi server baru dinyalakan (asumsi berjalan di `http://localhost:8080`).

### 1. Cek data awal

Untuk memastikan server aktif dan data awal sudah termuat:

```bash
curl http://localhost:8080/patients
curl http://localhost:8080/doctors
curl http://localhost:8080/services
curl http://localhost:8080/schedules
```

Contoh output `GET /schedules`:

```json
[
  {
    "id": 1,
    "doctor_id": 1,
    "day": "Senin",
    "start_time": "08:00",
    "end_time": "12:00",
    "max_quota": 5
  }
]
```

---

### 2. Tambah pasien, dokter, dan layanan

Menambah pasien baru (`id: 2`), dokter baru (`id: 2`), layanan baru (`id: 2`), lalu mengubah harga layanan tersebut:

```bash
# Tambah pasien (dapat id: 2)
curl -X POST http://localhost:8080/patients \
  -H "Content-Type: application/json" \
  -d '{"name":"Andi Pratama","phone":"081298765432"}'

# Tambah dokter (dapat id: 2)
curl -X POST http://localhost:8080/doctors \
  -H "Content-Type: application/json" \
  -d '{"name":"dr. Maya Lestari","specialization":"Poli Gigi"}'

# Tambah layanan (dapat id: 2)
curl -X POST http://localhost:8080/services \
  -H "Content-Type: application/json" \
  -d '{"name":"Cabut Gigi","price":250000}'

# Ubah nama dan harga layanan id 2
curl -X PUT http://localhost:8080/services/2 \
  -H "Content-Type: application/json" \
  -d '{"name":"Cabut Gigi Dewasa","price":300000}'
```

---

### 3. Buat jadwal praktik dan tes jadwal bentrok

Membuat jadwal baru untuk dokter `2` pada hari `Rabu` jam `09:00`–`12:00` dengan batas `2` pasien (`max_quota: 2`). Jadwal ini akan mendapat `id: 2`.

```bash
# Berhasil (201 Created) -> schedule_id: 2
curl -i -X POST http://localhost:8080/schedules \
  -H "Content-Type: application/json" \
  -d '{"doctor_id":2,"day":"Rabu","start_time":"09:00","end_time":"12:00","max_quota":2}'
```

Sekarang coba tambahkan jadwal lain untuk dokter yang sama di hari `Rabu` pada jam yang tumpang tindih (`11:00`–`13:00`):

```bash
# Ditolak (409 Conflict) karena jam 11:00-12:00 bertumpuk dengan jadwal id 2
curl -i -X POST http://localhost:8080/schedules \
  -H "Content-Type: application/json" \
  -d '{"doctor_id":2,"day":"Rabu","start_time":"11:00","end_time":"13:00","max_quota":3}'
```

Output yang didapat:

```json
{"error":"Jadwal dokter bentrok dengan jadwal ID 2 (Rabu 09:00-12:00)"}
```

---

### 4. Buat reservasi, cek kesesuaian hari, dan tes kuota penuh

Pada langkah ini kita memakai `schedule_id: 2` (hari `Rabu`, kuota `2`).
Sebagai catatan, tanggal `2026-12-08` adalah hari **Selasa**, sedangkan `2026-12-09` adalah hari **Rabu**.

**a. Tes tanggal yang harinya tidak cocok dengan jadwal:**

```bash
# Ditolak (400 Bad Request) karena 2026-12-08 hari Selasa, bukan Rabu
curl -i -X POST http://localhost:8080/appointments \
  -H "Content-Type: application/json" \
  -d '{"patient_id":1,"schedule_id":2,"service_id":2,"date":"2026-12-08","notes":"Cek gigi"}'
```

**b. Buat 2 reservasi pada hari Rabu (`2026-12-09`) sampai kuota penuh:**

```bash
# Reservasi 1 -> id: 1, session_number: 1, total_fee: 300000
curl -i -X POST http://localhost:8080/appointments \
  -H "Content-Type: application/json" \
  -d '{"patient_id":1,"schedule_id":2,"service_id":2,"date":"2026-12-09","notes":"Gigi geraham sakit"}'

# Reservasi 2 -> id: 2, session_number: 2, total_fee: 300000
curl -i -X POST http://localhost:8080/appointments \
  -H "Content-Type: application/json" \
  -d '{"patient_id":2,"schedule_id":2,"service_id":2,"date":"2026-12-09","notes":"Pemeriksaan rutin"}'
```

Perhatikan bahwa field `doctor_id`, `session_number`, `total_fee`, dan `status` otomatis diisi oleh server:

```json
{
  "id": 1,
  "patient_id": 1,
  "doctor_id": 2,
  "schedule_id": 2,
  "service_id": 2,
  "date": "2026-12-09",
  "session_number": 1,
  "total_fee": 300000,
  "status": "BOOKED",
  "notes": "Gigi geraham sakit"
}
```

**c. Cek sisa kuota lalu tes booking ke-3 saat kuota sudah penuh:**

```bash
# Cek sisa kuota (remaining_quota: 0)
curl "http://localhost:8080/schedules/2/availability?date=2026-12-09"

# Reservasi 3 -> ditolak (409 Conflict)
curl -i -X POST http://localhost:8080/appointments \
  -H "Content-Type: application/json" \
  -d '{"patient_id":1,"schedule_id":2,"service_id":2,"date":"2026-12-09","notes":"Antre"}'
```

Output saat penuh:

```json
{"error":"Kuota jadwal untuk tanggal tersebut sudah penuh"}
```

---

### 5. Batalkan reservasi dan pakai ulang slot yang kosong

Batalkan reservasi `id: 1` (yang memegang `session_number: 1`). Setelah dibatalkan, kuota kembali tersedia `1` slot, dan pasien berikutnya akan langsung menempati `session_number: 1` tanpa bentrok dengan `session_number: 2` yang masih aktif.

```bash
# 1. Batalkan reservasi id 1
curl -i -X PATCH http://localhost:8080/appointments/1/status \
  -H "Content-Type: application/json" \
  -d '{"status":"CANCELLED"}'

# 2. Cek sisa kuota -> remaining_quota kembali menjadi 1
curl "http://localhost:8080/schedules/2/availability?date=2026-12-09"

# 3. Buat reservasi baru (id: 3) -> otomatis mendapat session_number: 1
curl -i -X POST http://localhost:8080/appointments \
  -H "Content-Type: application/json" \
  -d '{"patient_id":1,"schedule_id":2,"service_id":2,"date":"2026-12-09","notes":"Mengisi slot batal"}'
```

Jika mencoba mengaktifkan kembali reservasi `id: 1` yang sudah `CANCELLED`, server menolak agar kuota tidak terlampaui:

```bash
# Ditolak (409 Conflict)
curl -i -X PATCH http://localhost:8080/appointments/1/status \
  -H "Content-Type: application/json" \
  -d '{"status":"BOOKED"}'
```

---

### 6. Selesaikan reservasi dan filter riwayat

```bash
# Tandai reservasi id 2 sudah selesai
curl -X PATCH http://localhost:8080/appointments/2/status \
  -H "Content-Type: application/json" \
  -d '{"status":"COMPLETED"}'

# Lihat semua riwayat reservasi milik pasien id 1
curl http://localhost:8080/patients/1/appointments

# Filter hanya yang masih BOOKED pada tanggal 2026-12-09
curl "http://localhost:8080/appointments?date=2026-12-09&status=BOOKED"
```

---

### 7. Tes hapus dokter (integritas relasi)

Dokter yang sudah punya jadwal atau riwayat reservasi tidak boleh dihapus (`409 Conflict`), sedangkan dokter yang belum dipakai boleh dihapus (`200 OK`).

```bash
# Gagal (409 Conflict) karena dokter id 1 masih memiliki jadwal id 1
curl -i -X DELETE http://localhost:8080/doctors/1

# Tambah dokter baru tanpa jadwal (dapat id: 3), lalu hapus -> Berhasil (200 OK)
curl -X POST http://localhost:8080/doctors \
  -H "Content-Type: application/json" \
  -d '{"name":"dr. Sementara","specialization":"Umum"}'

curl -i -X DELETE http://localhost:8080/doctors/3
```

---

### 8. Tes respons error umum

Semua error—termasuk route salah atau parameter tidak valid—dikembalikan dalam format JSON `{"error": "..."}`:

```bash
# Route tidak ada -> 404 Not Found
curl -i http://localhost:8080/tidak-ada

# Method salah -> 405 Method Not Allowed
curl -i -X DELETE http://localhost:8080/patients/1

# Parameter id bukan angka -> 400 Bad Request
curl -i http://localhost:8080/patients/abc
```
