> 🧩 **Backend:** Golang + Fiber + PostgreSQL + Elasticsearch


## ⚙️ BACKEND CONTEXT — *Media Monitoring API (Go + Fiber + PostgreSQL + Elasticsearch)*

### 🎯 Tujuan

REST API untuk:

* 🔑 autentikasi JWT (super admin / client)
* 👥 manajemen user (PostgreSQL)
* 🔎 analisis dan query berita dari Elasticsearch
* 📊 endpoint analitik (sentimen, trending, entity)
* 🧠 summary harian dan alert (opsional)

---

### 🧰 Stack Teknis

| Layer          | Tech                       |
| -------------- | -------------------------- |
| Framework      | **Fiber v3**               |
| ORM            | **GORM**                   |
| DB             | **PostgreSQL 15**          |
| Search         | **Elasticsearch 8+**       |
| Auth           | **JWT (access + refresh)** |
| Background Job | **Cron + goroutine**       |
| Config         | **Viper / dotenv**         |
| Docker         | docker-compose.yml         |

---

### 🧩 Struktur Database (PostgreSQL)

#### `users`

| Field         | Type                        | Notes             |
| ------------- | --------------------------- | ----------------- |
| id            | uuid                        | PK                |
| email         | varchar(255)                | unique            |
| password_hash | text                        | bcrypt            |
| full_name     | varchar(255)                |                   |
| role          | enum('superadmin','client') | role based access |
| organization  | varchar(255)                | optional          |
| created_at    | timestamp                   |                   |
| last_login    | timestamp                   |                   |

#### `clients`

| Field         | Type         | Notes                      |
| ------------- | ------------ | -------------------------- |
| id            | uuid         | PK                         |
| name          | varchar(255) | Nama instansi/brand        |
| contact_email | varchar(255) |                            |
| created_by    | uuid         | FK → users.id (superadmin) |
| created_at    | timestamp    |                            |

#### `alerts` *(opsional)*

| Field        | Type         | Notes                 |
| ------------ | ------------ | --------------------- |
| id           | uuid         | PK                    |
| client_id    | uuid         | FK                    |
| keyword      | varchar(255) | misal “Pramono Anung” |
| sentiment    | varchar(20)  | filter                |
| is_triggered | bool         |                       |
| created_at   | timestamp    |                       |

---

### 📦 Struktur Folder Project

```
media-monitoring-api/
├── cmd/
│   └── main.go
├── config/
│   └── config.go
├── internal/
│   ├── user/
│   │   ├── handler.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   └── service.go
│   ├── elastic/
│   │   ├── client.go
│   │   ├── query.go
│   │   └── model.go
│   ├── analytics/
│   │   ├── handler.go
│   │   └── service.go
│   └── middleware/
│       ├── auth.go
│       └── roles.go
├── pkg/
│   ├── jwt/
│   ├── logger/
│   └── utils/
├── go.mod
├── go.sum
└── Dockerfile
```

---

### 🛠️ Endpoint Utama

| Route                      | Method | Deskripsi                        |
| -------------------------- | ------ | -------------------------------- |
| `/api/auth/login`          | POST   | Login → JWT Token                |
| `/api/auth/register`       | POST   | (Superadmin saja) buat user baru |
| `/api/users`               | GET    | Daftar user (superadmin saja)    |
| `/api/clients`             | CRUD   | Kelola client (superadmin saja)  |
| `/api/analytics/trend`     | GET    | Aggregasi berita per hari        |
| `/api/analytics/sentiment` | GET    | Distribusi sentimen              |
| `/api/analytics/media`     | GET    | Ranking media                    |
| `/api/analytics/entities`  | GET    | Top entities                     |
| `/api/search`              | GET    | Full-text search                 |
| `/api/summary/daily`       | GET    | Ringkasan otomatis               |

---

### 🧠 Contoh Query Elasticsearch dari Backend

```go
// contoh: trend per hari
query := map[string]any{
  "size": 0,
  "aggs": map[string]any{
    "trend_per_day": map[string]any{
      "date_histogram": map[string]any{
        "field": "publish_date",
        "calendar_interval": "day",
      },
    },
  },
}
```


## Example News data in Elastic 
GET online-news-{year}-{month}/_search
{
        "_index": "online-news-2025-11",
        "_id": "f97e43f7e97341a157bd0280642bf8225732b596852e60af68f017cc2ae5d3c0",
        "_score": 1,
        "_source": {
          "title": "DPRD Jakarta Tetapkan Pramono-Rano Jadi Gubernur dan Wakil Gubernur Periode 2025-2030",
          "author": "Atiek Ishlahiyah Al-Hamasy",
          "publish_date": "14 Jan 2025 13:34 WIB · Metro",
          "headline_image": "https://cdn-dam.kompas.id/images/2025/01/14/735bed8dbeb981706e12979151ad9636-WhatsApp_Image_2025_01_14_at_12.41.30.jpeg",
          "content": "JAKARTA, KOMPAS — Dewan Perwakilan Rakyat Daerah Jakarta resmi mengumumkan penetapan Pramono Anung-Rano Karno sebagai pasangan gubernur dan wakil gubernur terpilih Jakarta periode 2025-2030 dalam Rapat Paripurna DPRD Jakarta pada Selasa (14/1/2025). Setelah penetapan, DPRD Jakarta selanjutnya akan berkirim surat kepada Presiden untuk pelantikan gubernur-wakil gubernur terpilih. Ketua DPRD Jakarta Khoirudin mengatakan, penetapan ini didasarkan dari hasil perolehan suara pada Pilkada Jakarta November 2024 lalu. Kemenangan Pramono-Rano juga menjadi bukti partisipasi aktif warga Jakarta dalam kontestasi politik yang telah berlangsung lancar dan damai. ”Melalui Rapat Paripurna DPRD Jakarta, secara resmi kami umumkan penetapan pasangan calon gubernur dan wakil gubernur Jakarta nomor urut 3, Saudara Pramono Anung Wibowo-Rano Karno, dengan perolehan suara sebanyak 2.183.239 atau 50,07 persen,” kata Khoirudin, Selasa (14/1/2025).Penetapan Hasil Pilkada Diyakini Tanpa GejolakDalam rapat paripurna ini, hadir Penjabat Gubernur Jakarta Teguh Setyabudi, Ketua KPU Jakarta Wahyu Dinata dan jajarannya, serta Ketua Tim Transisi Pramono-Rano, Ima Mahdiah.Pasangan gubernur dan wakil gubernur terpilih Jakarta Pramono Anung dan Rano Karno tidak hadir dalam acara tersebut. Meski tak hadir, hal tersebut tidak memengaruhi hasil penetapan.”Pak Pram sedang ke luar kota. Sementara Pak Rano sedang umrah. Rapat paripurna penetapan gubernur dan wakil gubernur sebatas formalitas sebelum parlemen bersurat ke Kemendagri sehingga tak ada kewajiban untuk Pram-Rano hadir dalam rapat paripurna,” tuturnya.KOMPAS/RONY ARIYANTO NUGROHO Pendukung Pramono Anung-Rano Karno mengenakan hiasan kepala dalam acara syukuran kemenangan Pramono-Rano di Rumah Bersama Relawan Pramono Anung-Rano Karno Jalan Diponegoro, Jakarta, Sabtu (14/12/2024). Khoiruddin menilai, suara yang masuk ke KPU Jakarta merupakan bukti nyata dari partisipasi aktif masyarakat Jakarta dalam pemilihan kepala daerah yang telah berjalan lancar, aman, dan damai.Iklan - Gulir ke Bawah untuk melajutkan Iklan”Sekali lagi, kami mengucapkan selamat kepada pasangan calon gubernur dan wakil gubernur Jakarta terpilih. Semoga amanah yang diberikan masyarakat Jakarta dapat dijalankan dengan baik serta mampu membangun perubahan positif yang nyata bagi kemajuan Jakarta,” ujar Khoirudin.Ia mengatakan, meski tantangan yang akan dihadapi Jakarta tidak ringan, dengan komitmen dan kerja keras serta sinergi antara eksekutif dan legislatif, dirinya yakin Jakarta dapat menjadi kota yang lebih maju bagi seluruh masyarakat Jakarta.Pramono-Rano Resmi Ditetapkan sebagai Gubernur dan Wakil Gubernur Jakarta 2024-2029Setelah penetapan, DPRD Jakarta selanjutnya akan berkirim surat kepada Presiden untuk pelantikan gubernur-wakil gubernur terpilih. Kemudian, Pramono-Rano akan dilantik sebagai Gubernur dan Wakil Gubernur Jakarta pada 7 Februari 2025.Jadwal pelantikan tersebut merujuk Peraturan Presiden Nomor 80 Tahun 2024 tentang Tata Cara Pelantikan Gubernur dan Wakil Gubernur, Bupati dan Wakil Bupati, serta Wali Kota dan Wakil Wali Kota. Adapun Pramono-Rano Karno akan dilantik sebagai kepala daerah oleh Presiden atau pemerintah pusat. ”Kalau jadwal yang sudah diumumkan sebelumnya, insya Allah tanggal 7 Februari (pelantikan). Namun, jika ada regulasi baru dari pemerintah, kami akan ikuti,” ujar Khoirudin.PEMPROV JAKARTAPenjabat Gubernur Jakarta Teguh Setyabudi (kedua dari kiri) dan jajaran Pemerintah Provinsi Jakarta serta KPU Jakarta berfoto bersama dalam Rapat Paripurna DPRD Jakarta di Gedung DPRD Jakarta, Selasa (14/1/2025). LancarPenjabat Gubernur Jakarta Teguh Setyabudi memastikan komunikasi dengan tim transisi Pramono Anung dan Rano Karno berjalan lancar. Ia menegaskan bahwa Pemprov Jakarta siap memberikan dukungan penuh agar proses transisi pemerintahan berjalan optimal dan mulus.”Hubungan kami baik. Kebetulan pada saat penetapan gubernur dan wakil gubernur terpilih di KPU, saya juga sudah komunikasi dengan Pak Pramono Anung. Kemudian, dari dari Jumat lalu, Bu Ima selaku ketua tim transisi juga sudah komunikasi dengan saya,” ujar Teguh.Iklan - Gulir ke Bawah untuk melajutkan IklanIa menuturkan, pihaknya juga telah bertemu dengan tim transisi Pram-Rano pada Senin (13/1/2025) sore. Namun, pertemuan tersebut masih bersifat umum dan belum membahas secara rinci program-program prioritas. Diskusi lanjutan akan dilaksanakan Kamis mendatang untuk memperdalam pembahasan mengenai program kerja pemerintahan Pramono-Rano.Kemudian, Teguh juga mengapresiasi sikap Pramono Anung dan Rano Karno yang dinilai sangat bijaksana dalam proses transisi ini. ”Saya ucapkan selamat kepada pasangan Pramono Anung-Rano Karno yang sudah terpilih dan harapannya kami bisa bekerja sama dengan tim transisi pemerintahan yang telah dibentuk,” katanya.",
          "url": "https://www.kompas.id/artikel/dprd-jakarta-resmi-tetapkan-pramono-rano-jadi-gubernur-dan-wakil-gubernur-periode-2025-2030?open_from=Search_Result_Page",
          "source": "kompasid",
          "extracted_at": "2025-11-05T01:09:14.070995",
          "tags": [],
          "kafka_timestamp": "2025-11-05T01:09:15.594791",
          "producer_version": "1.0.0",
          "cleaned_text": "JAKARTA, KOMPAS  Dewan Perwakilan Rakyat Daerah Jakarta resmi mengumumkan penetapan Pramono Anung-Rano Karno sebagai pasangan gubernur dan wakil gubernur terpilih Jakarta periode 2025-2030 dalam Rapat Paripurna DPRD Jakarta pada Selasa 1412025. Setelah penetapan, DPRD Jakarta selanjutnya akan berkirim surat kepada Presiden untuk pelantikan gubernur-wakil gubernur terpilih. Ketua DPRD Jakarta Khoirudin mengatakan, penetapan ini didasarkan dari hasil perolehan suara pada Pilkada Jakarta November 2024 lalu. Kemenangan Pramono-Rano juga menjadi bukti partisipasi aktif warga Jakarta dalam kontestasi politik yang telah berlangsung lancar dan damai. Melalui Rapat Paripurna DPRD Jakarta, secara resmi kami umumkan penetapan pasangan calon gubernur dan wakil gubernur Jakarta nomor urut 3, Saudara Pramono Anung Wibowo-Rano Karno, dengan perolehan suara sebanyak 2.183.239 atau 50,07 persen, kata Khoirudin, Selasa 1412025.Penetapan Hasil Pilkada Diyakini Tanpa GejolakDalam rapat paripurna ini, hadir Penjabat Gubernur Jakarta Teguh Setyabudi, Ketua KPU Jakarta Wahyu Dinata dan jajarannya, serta Ketua Tim Transisi Pramono-Rano, Ima Mahdiah.Pasangan gubernur dan wakil gubernur terpilih Jakarta Pramono Anung dan Rano Karno tidak hadir dalam acara tersebut. Meski tak hadir, hal tersebut tidak memengaruhi hasil penetapan.Pak Pram sedang ke luar kota. Sementara Pak Rano sedang umrah. Rapat paripurna penetapan gubernur dan wakil gubernur sebatas formalitas sebelum parlemen bersurat ke Kemendagri sehingga tak ada kewajiban untuk Pram-Rano hadir dalam rapat paripurna, tuturnya.KOMPASRONY ARIYANTO NUGROHO Pendukung Pramono Anung-Rano Karno mengenakan hiasan kepala dalam acara syukuran kemenangan Pramono-Rano di Rumah Bersama Relawan Pramono Anung-Rano Karno Jalan Diponegoro, Jakarta, Sabtu 14122024. Khoiruddin menilai, suara yang masuk ke KPU Jakarta merupakan bukti nyata dari partisipasi aktif masyarakat Jakarta dalam pemilihan kepala daerah yang telah berjalan lancar, aman, dan damai.Iklan - Gulir ke Bawah untuk melajutkan IklanSekali lagi, kami mengucapkan selamat kepada pasangan calon gubernur dan wakil gubernur Jakarta terpilih. Semoga amanah yang diberikan masyarakat Jakarta dapat dijalankan dengan baik serta mampu membangun perubahan positif yang nyata bagi kemajuan Jakarta, ujar Khoirudin.Ia mengatakan, meski tantangan yang akan dihadapi Jakarta tidak ringan, dengan komitmen dan kerja keras serta sinergi antara eksekutif dan legislatif, dirinya yakin Jakarta dapat menjadi kota yang lebih maju bagi seluruh masyarakat Jakarta.Pramono-Rano Resmi Ditetapkan sebagai Gubernur dan Wakil Gubernur Jakarta 2024-2029Setelah penetapan, DPRD Jakarta selanjutnya akan berkirim surat kepada Presiden untuk pelantikan gubernur-wakil gubernur terpilih. Kemudian, Pramono-Rano akan dilantik sebagai Gubernur dan Wakil Gubernur Jakarta pada 7 Februari 2025.Jadwal pelantikan tersebut merujuk Peraturan Presiden Nomor 80 Tahun 2024 tentang Tata Cara Pelantikan Gubernur dan Wakil Gubernur, Bupati dan Wakil Bupati, serta Wali Kota dan Wakil Wali Kota. Adapun Pramono-Rano Karno akan dilantik sebagai kepala daerah oleh Presiden atau pemerintah pusat. Kalau jadwal yang sudah diumumkan sebelumnya, insya Allah tanggal 7 Februari pelantikan. Namun, jika ada regulasi baru dari pemerintah, kami akan ikuti, ujar Khoirudin.PEMPROV JAKARTAPenjabat Gubernur Jakarta Teguh Setyabudi kedua dari kiri dan jajaran Pemerintah Provinsi Jakarta serta KPU Jakarta berfoto bersama dalam Rapat Paripurna DPRD Jakarta di Gedung DPRD Jakarta, Selasa 1412025. LancarPenjabat Gubernur Jakarta Teguh Setyabudi memastikan komunikasi dengan tim transisi Pramono Anung dan Rano Karno berjalan lancar. Ia menegaskan bahwa Pemprov Jakarta siap memberikan dukungan penuh agar proses transisi pemerintahan berjalan optimal dan mulus.Hubungan kami baik. Kebetulan pada saat penetapan gubernur dan wakil gubernur terpilih di KPU, saya juga sudah komunikasi dengan Pak Pramono Anung. Kemudian, dari dari Jumat lalu, Bu Ima selaku ketua tim transisi juga sudah komunikasi dengan saya, ujar Teguh.Iklan - Gulir ke Bawah untuk melajutkan IklanIa menuturkan, pihaknya juga telah bertemu dengan tim transisi Pram-Rano pada Senin 1312025 sore. Namun, pertemuan tersebut masih bersifat umum dan belum membahas secara rinci program-program prioritas. Diskusi lanjutan akan dilaksanakan Kamis mendatang untuk memperdalam pembahasan mengenai program kerja pemerintahan Pramono-Rano.Kemudian, Teguh juga mengapresiasi sikap Pramono Anung dan Rano Karno yang dinilai sangat bijaksana dalam proses transisi ini. Saya ucapkan selamat kepada pasangan Pramono Anung-Rano Karno yang sudah terpilih dan harapannya kami bisa bekerja sama dengan tim transisi pemerintahan yang telah dibentuk, katanya.",
          "summary": "menurut ketua dprd jakarta khoirudin, penetapan ini didasarkan dari hasil perolehan suara pada pilkada jakarta november mendatang. kemenangan pramono - rano juga menjadi bukti partisipasi aktif warga jakarta dalam kontestasi politik yang aktif masyarakat jakarta dalam pemilihan kepala daerah yang telah berjalan lancar, aman, dan damai. iklan - gulir ke bawah untuk melajutkan iklansekali lagi, kami mengucapkan selamat kepada pasangan calon dari jumat lalu, bu ima selaku ketua tim transisi juga sudah komunikasi dengan saya, kata teguh. namun, pertemuan tersebut masih bersifat umum dan belum membahas secara rinci program - program prioritas.",
          "language": "id",
          "flow_type": "annotate",
          "cleaned_timestamp": 1762407328.543545,
          "sentiment": "positif",
          "sentiment_confidence": 0.9999,
          "emotion": "Netral",
          "emotion_confidence": 0.9998
        }