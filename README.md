# Aplikasi Penilaian Akademik dan Penentuan Kelulusan Mahasiswa

Program berbasis terminal (CLI) yang ditulis dengan bahasa **Go** untuk mengolah nilai beberapa mahasiswa pada beberapa mata kuliah, menghitung nilai akhir, mengonversi grade dan bobot, menghitung Indeks Prestasi (IP), serta menentukan status kelulusan dan predikat secara otomatis.

## Fitur Utama

- **Input Berurutan dengan Validasi**: Memastikan input teks tidak kosong, SKS berada pada rentang `1–6`, dan nilai komponen berada pada rentang `0–100`.
- **Perhitungan Nilai Akhir Berbobot**: Menghitung nilai akhir dari tiga komponen (Tugas, UTS, dan UAS).
- **Konversi Grade & Indeks Prestasi (IP)**: Menentukan grade, bobot mutu, dan menghitung IP berdasarkan total bobot dikali SKS.
- **Penentuan Status Kelulusan & Predikat**: Menentukan status `LULUS` / `TIDAK LULUS` lengkap dengan predikat atau alasan ketidaklulusan.
- **Laporan & Rekapitulasi Kelas**: Menampilkan transkrip hasil studi per mahasiswa dan rekap keseluruhan kelas (jumlah lulus, tidak lulus, rata-rata IP, IP tertinggi, dan IP terendah).

## Ketentuan Penilaian

### Bobot Komponen Nilai

| Komponen | Bobot |
| :--- | :---: |
| Tugas | 30% |
| UTS | 35% |
| UAS | 35% |

$$\text{Nilai Akhir} = (0.30 \times \text{Tugas}) + (0.35 \times \text{UTS}) + (0.35 \times \text{UAS})$$

### Skala Grade & Bobot Mutu

| Rentang Nilai Akhir | Grade | Bobot IP |
| :---: | :---: | :---: |
| `>= 85` | A | 4.0 |
| `75 – < 85` | AB | 3.5 |
| `65 – < 75` | B | 3.0 |
| `55 – < 65` | BC | 2.5 |
| `45 – < 55` | C | 2.0 |
| `30 – < 45` | D | 1.0 |
| `< 30` | E | 0.0 |

### Syarat Kelulusan & Predikat

Mahasiswa dinyatakan **LULUS** apabila memenuhi **IP >= 2.00** dan **tidak memiliki nilai E**.

| Kondisi | Status | Predikat / Keterangan |
| :--- | :---: | :--- |
| `IP >= 3.50` dan tanpa nilai E | LULUS | Cum Laude |
| `3.00 <= IP < 3.50` dan tanpa nilai E | LULUS | Sangat Memuaskan |
| `2.50 <= IP < 3.00` dan tanpa nilai E | LULUS | Memuaskan |
| `2.00 <= IP < 2.50` dan tanpa nilai E | LULUS | Cukup |
| `IP < 2.00` dan/atau ada nilai E | TIDAK LULUS | IP < 2.00 / Ada Nilai E |

## Struktur File

```text
.
├── main.go          # Source code utama aplikasi (Go)
└── README.md        # Dokumentasi project
```

## Prasyarat

- [Go](https://go.dev/dl/) versi 1.18 atau lebih baru.

## Cara Menjalankan

1. Clone repository ini:
   ```bash
   git clone https://github.com/Luminousorzz/Aplikasi-Penilaian-Akademik-dan-Penentuan-Kelulusan-Mahasiswa.git
   cd Aplikasi-Penilaian-Akademik-dan-Penentuan-Kelulusan-Mahasiswa
   ```
2. Jalankan program langsung dari terminal:
   ```bash
   go run main.go
   ```

## Contoh Output

```text
Laporan Hasil Studi Mahasiswa

1. Budi Santoso (2301001)
   Mata Kuliah            SKS   Tugas     UTS     UAS   Akhir  Grade  Bobot
   Algoritma Pemrograman    3   90.00   88.00   92.00   90.00      A   4.00
   Basis Data               3   85.00   80.00   84.00   82.90     AB   3.50
   Total SKS: 6 | IP: 3.75 | Status: LULUS | Keterangan: Cum Laude

2. Andi Wijaya (2301002)
   Mata Kuliah            SKS   Tugas     UTS     UAS   Akhir  Grade  Bobot
   Algoritma Pemrograman    3   80.00   75.00   78.00   77.55     AB   3.50
   Basis Data               3   20.00   25.00   20.00   21.75      E   0.00
   Total SKS: 6 | IP: 1.75 | Status: TIDAK LULUS | Keterangan: IP < 2.00 & Ada Nilai E

Rekapitulasi Kelulusan
No   NIM          Nama                     IP Status       Predikat/Ket
1    2301001      Budi Santoso           3.75 LULUS        Cum Laude
2    2301002      Andi Wijaya            1.75 TIDAK LULUS  IP < 2.00 & Ada Nilai E

Total Mahasiswa : 2
Lulus           : 1
Tidak Lulus     : 1
Rata-rata IP    : 2.75
IP Tertinggi    : 3.75 (Budi Santoso)
IP Terendah     : 1.75 (Andi Wijaya)
```
