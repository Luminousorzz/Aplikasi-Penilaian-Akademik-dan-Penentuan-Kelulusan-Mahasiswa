package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type MataKuliah struct {
	Nama string
	SKS  int
}

type NilaiMatkul struct {
	Tugas float64
	UTS   float64
	UAS   float64
	Akhir float64
	Grade string
	Bobot float64
}

type Mahasiswa struct {
	NIM      string
	Nama     string
	Nilai    []NilaiMatkul
	IP       float64
	Status   string
	Predikat string
	AdaE     bool
}

func inputTeks(reader *bufio.Reader, prompt string) string {
	for {
		fmt.Print(prompt)
		teks, _ := reader.ReadString('\n')
		teks = strings.TrimSpace(teks)
		if teks != "" {
			return teks
		}
		fmt.Println("Input tidak boleh kosong, silakan coba lagi.")
	}
}

func inputInt(reader *bufio.Reader, prompt string, min int, max int) int {
	for {
		fmt.Print(prompt)
		teks, _ := reader.ReadString('\n')
		teks = strings.TrimSpace(teks)
		angka, err := strconv.Atoi(teks)
		if err != nil {
			fmt.Println("Input harus berupa bilangan bulat.")
		} else if angka < min || (max > 0 && angka > max) {
			if max > 0 {
				fmt.Printf("Nilai harus di antara %d sampai %d.\n", min, max)
			} else {
				fmt.Printf("Nilai minimal adalah %d.\n", min)
			}
		} else {
			return angka
		}
	}
}

func inputNilai(reader *bufio.Reader, prompt string) float64 {
	for {
		fmt.Print(prompt)
		teks, _ := reader.ReadString('\n')
		teks = strings.TrimSpace(teks)
		nilai, err := strconv.ParseFloat(teks, 64)
		if err != nil {
			fmt.Println("Input harus berupa angka.")
		} else if nilai < 0 || nilai > 100 {
			fmt.Println("Nilai harus berada di rentang 0 sampai 100.")
		} else {
			return nilai
		}
	}
}

func konversiNilai(akhir float64) (string, float64) {
	if akhir >= 85 {
		return "A", 4.0
	} else if akhir >= 75 {
		return "AB", 3.5
	} else if akhir >= 65 {
		return "B", 3.0
	} else if akhir >= 55 {
		return "BC", 2.5
	} else if akhir >= 45 {
		return "C", 2.0
	} else if akhir >= 30 {
		return "D", 1.0
	}
	return "E", 0.0
}

func tentukanKelulusan(ip float64, adaE bool) (string, string) {
	if ip < 2.0 || adaE {
		if adaE && ip < 2.0 {
			return "TIDAK LULUS", "IP < 2.00 & Ada Nilai E"
		} else if adaE {
			return "TIDAK LULUS", "Ada Nilai E"
		}
		return "TIDAK LULUS", "IP < 2.00"
	}

	if ip >= 3.5 {
		return "LULUS", "Cum Laude"
	} else if ip >= 3.0 {
		return "LULUS", "Sangat Memuaskan"
	} else if ip >= 2.5 {
		return "LULUS", "Memuaskan"
	}
	return "LULUS", "Cukup"
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Aplikasi Penilaian Akademik dan Penentuan Kelulusan Mahasiswa")
	fmt.Println("Bobot Penilaian : Tugas 30%, UTS 35%, UAS 35%")
	fmt.Println("Syarat Lulus    : IP >= 2.00 dan tidak ada nilai E")
	fmt.Println()

	jumlahMatkul := inputInt(reader, "Masukkan jumlah mata kuliah : ", 1, 0)
	daftarMatkul := make([]MataKuliah, jumlahMatkul)
	totalSKS := 0

	fmt.Println("\nInput Data Mata Kuliah")
	for i := 0; i < jumlahMatkul; i++ {
		fmt.Printf("\nMata Kuliah ke-%d\n", i+1)
		daftarMatkul[i].Nama = inputTeks(reader, "  Nama Mata Kuliah : ")
		daftarMatkul[i].SKS = inputInt(reader, "  Jumlah SKS (1-6) : ", 1, 6)
		totalSKS += daftarMatkul[i].SKS
	}

	fmt.Println()
	jumlahMhs := inputInt(reader, "Masukkan jumlah mahasiswa   : ", 1, 0)
	daftarMhs := make([]Mahasiswa, jumlahMhs)

	fmt.Println("\nInput Data & Nilai Mahasiswa")
	for i := 0; i < jumlahMhs; i++ {
		fmt.Printf("\nMahasiswa ke-%d\n", i+1)
		daftarMhs[i].NIM = inputTeks(reader, "  NIM  : ")
		daftarMhs[i].Nama = inputTeks(reader, "  Nama : ")
		daftarMhs[i].Nilai = make([]NilaiMatkul, jumlahMatkul)

		totalBobotSKS := 0.0
		adaE := false

		for j := 0; j < jumlahMatkul; j++ {
			fmt.Printf("  [%s - %d SKS]\n", daftarMatkul[j].Nama, daftarMatkul[j].SKS)
			tugas := inputNilai(reader, "    Nilai Tugas (0-100) : ")
			uts := inputNilai(reader, "    Nilai UTS   (0-100) : ")
			uas := inputNilai(reader, "    Nilai UAS   (0-100) : ")

			akhir := (tugas * 0.30) + (uts * 0.35) + (uas * 0.35)
			grade, bobot := konversiNilai(akhir)

			if grade == "E" {
				adaE = true
			}

			daftarMhs[i].Nilai[j] = NilaiMatkul{
				Tugas: tugas,
				UTS:   uts,
				UAS:   uas,
				Akhir: akhir,
				Grade: grade,
				Bobot: bobot,
			}

			totalBobotSKS += bobot * float64(daftarMatkul[j].SKS)
		}

		daftarMhs[i].IP = totalBobotSKS / float64(totalSKS)
		daftarMhs[i].AdaE = adaE
		daftarMhs[i].Status, daftarMhs[i].Predikat = tentukanKelulusan(daftarMhs[i].IP, adaE)
	}

	fmt.Println("\nLaporan Hasil Studi Mahasiswa")

	for i := 0; i < jumlahMhs; i++ {
		mhs := daftarMhs[i]
		fmt.Printf("\n%d. %s (%s)\n", i+1, mhs.Nama, mhs.NIM)
		fmt.Printf("   %-22s %3s %7s %7s %7s %7s %6s %6s\n",
			"Mata Kuliah", "SKS", "Tugas", "UTS", "UAS", "Akhir", "Grade", "Bobot")

		for j := 0; j < jumlahMatkul; j++ {
			mk := daftarMatkul[j]
			n := mhs.Nilai[j]
			fmt.Printf("   %-22s %3d %7.2f %7.2f %7.2f %7.2f %6s %6.2f\n",
				mk.Nama, mk.SKS, n.Tugas, n.UTS, n.UAS, n.Akhir, n.Grade, n.Bobot)
		}

		fmt.Printf("   Total SKS: %d | IP: %.2f | Status: %s | Keterangan: %s\n",
			totalSKS, mhs.IP, mhs.Status, mhs.Predikat)
	}

	totalLulus := 0
	totalTidakLulus := 0
	jumlahIP := 0.0
	idxTertinggi := 0
	idxTerendah := 0

	i := 0
	for i < jumlahMhs {
		if daftarMhs[i].Status == "LULUS" {
			totalLulus++
		} else {
			totalTidakLulus++
		}

		jumlahIP += daftarMhs[i].IP

		if daftarMhs[i].IP > daftarMhs[idxTertinggi].IP {
			idxTertinggi = i
		}
		if daftarMhs[i].IP < daftarMhs[idxTerendah].IP {
			idxTerendah = i
		}
		i++
	}

	rataRataIP := jumlahIP / float64(jumlahMhs)

	fmt.Println("\nRekapitulasi Kelulusan")
	fmt.Printf("%-4s %-12s %-20s %6s %-12s %-20s\n",
		"No", "NIM", "Nama", "IP", "Status", "Predikat/Ket")

	for j := 0; j < jumlahMhs; j++ {
		mhs := daftarMhs[j]
		fmt.Printf("%-4d %-12s %-20s %6.2f %-12s %-20s\n",
			j+1, mhs.NIM, mhs.Nama, mhs.IP, mhs.Status, mhs.Predikat)
	}

	fmt.Println()
	fmt.Printf("Total Mahasiswa : %d\n", jumlahMhs)
	fmt.Printf("Lulus           : %d\n", totalLulus)
	fmt.Printf("Tidak Lulus     : %d\n", totalTidakLulus)
	fmt.Printf("Rata-rata IP    : %.2f\n", rataRataIP)
	fmt.Printf("IP Tertinggi    : %.2f (%s)\n", daftarMhs[idxTertinggi].IP, daftarMhs[idxTertinggi].Nama)
	fmt.Printf("IP Terendah     : %.2f (%s)\n", daftarMhs[idxTerendah].IP, daftarMhs[idxTerendah].Nama)
}
