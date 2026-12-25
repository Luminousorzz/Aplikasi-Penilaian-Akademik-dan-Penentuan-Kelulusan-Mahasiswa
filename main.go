package main

import "fmt"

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
	NIM        string
	Nama       string
	Nilai      []NilaiMatkul
	IP         float64
	Status     string
	Predikat   string
	KodeStatus byte
	AdaE       bool
}

func inputNilai(prompt string) float64 {
	var nilai float64
	for {
		fmt.Print(prompt)
		fmt.Scan(&nilai)
		if nilai >= 0 && nilai <= 100 {
			break
		}
		fmt.Println("Nilai harus berada di rentang 0 sampai 100.")
	}
	return nilai
}

func konversiGrade(akhir float64) string {
	if akhir >= 85 {
		return "A"
	} else if akhir >= 75 {
		return "AB"
	} else if akhir >= 65 {
		return "B"
	} else if akhir >= 55 {
		return "BC"
	} else if akhir >= 45 {
		return "C"
	} else if akhir >= 30 {
		return "D"
	}
	return "E"
}

func konversiBobot(grade string) float64 {
	switch grade {
	case "A":
		return 4.0
	case "AB":
		return 3.5
	case "B":
		return 3.0
	case "BC":
		return 2.5
	case "C":
		return 2.0
	case "D":
		return 1.0
	default:
		return 0.0
	}
}

func tentukanKelulusan(ip float64, adaE bool) (string, string, byte) {
	if ip < 2.0 || adaE {
		if adaE && ip < 2.0 {
			return "TIDAK LULUS", "IP < 2.00 & Ada Nilai E", 'T'
		} else if adaE {
			return "TIDAK LULUS", "Ada Nilai E", 'T'
		}
		return "TIDAK LULUS", "IP < 2.00", 'T'
	}

	if ip >= 3.5 {
		return "LULUS", "Cum Laude", 'L'
	} else if ip >= 3.0 {
		return "LULUS", "Sangat Memuaskan", 'L'
	} else if ip >= 2.5 {
		return "LULUS", "Memuaskan", 'L'
	}
	return "LULUS", "Cukup", 'L'
}

func main() {
	var jumlahMatkul, jumlahMhs, totalSKS int
	var totalLulus, totalTidakLulus int
	var idxTertinggi, idxTerendah int
	var jumlahIP, rataRataIP float64
	var simbolPersen rune = '%'

	fmt.Println("Aplikasi Penilaian Akademik dan Penentuan Kelulusan Mahasiswa")
	fmt.Printf("Bobot Penilaian : Tugas 30%c, UTS 35%c, UAS 35%c\n", simbolPersen, simbolPersen, simbolPersen)
	fmt.Println("Syarat Lulus    : IP >= 2.00 dan tidak ada nilai E")
	fmt.Println("Catatan         : Untuk nama lebih dari satu kata, gunakan tanda _")
	fmt.Println()

	fmt.Print("Masukkan jumlah mata kuliah : ")
	fmt.Scan(&jumlahMatkul)
	for jumlahMatkul < 1 {
		fmt.Println("Jumlah mata kuliah minimal 1.")
		fmt.Print("Masukkan jumlah mata kuliah : ")
		fmt.Scan(&jumlahMatkul)
	}

	daftarMatkul := make([]MataKuliah, jumlahMatkul)
	totalSKS = 0

	fmt.Println("\nInput Data Mata Kuliah")
	for i := 0; i < jumlahMatkul; i++ {
		fmt.Printf("\nMata Kuliah ke-%d\n", i+1)
		fmt.Print("  Nama Mata Kuliah : ")
		fmt.Scan(&daftarMatkul[i].Nama)

		fmt.Print("  Jumlah SKS (1-6) : ")
		fmt.Scan(&daftarMatkul[i].SKS)
		for daftarMatkul[i].SKS < 1 || daftarMatkul[i].SKS > 6 {
			fmt.Println("  SKS harus di antara 1 sampai 6.")
			fmt.Print("  Jumlah SKS (1-6) : ")
			fmt.Scan(&daftarMatkul[i].SKS)
		}

		totalSKS += daftarMatkul[i].SKS
	}

	fmt.Println()
	fmt.Print("Masukkan jumlah mahasiswa   : ")
	fmt.Scan(&jumlahMhs)
	for jumlahMhs < 1 {
		fmt.Println("Jumlah mahasiswa minimal 1.")
		fmt.Print("Masukkan jumlah mahasiswa   : ")
		fmt.Scan(&jumlahMhs)
	}

	daftarMhs := make([]Mahasiswa, jumlahMhs)

	fmt.Println("\nInput Data & Nilai Mahasiswa")
	for i := 0; i < jumlahMhs; i++ {
		fmt.Printf("\nMahasiswa ke-%d\n", i+1)
		fmt.Print("  NIM  : ")
		fmt.Scan(&daftarMhs[i].NIM)
		fmt.Print("  Nama : ")
		fmt.Scan(&daftarMhs[i].Nama)

		daftarMhs[i].Nilai = make([]NilaiMatkul, jumlahMatkul)
		totalBobotSKS := 0.0
		adaE := false

		for j := 0; j < jumlahMatkul; j++ {
			fmt.Printf("  [%s - %d SKS]\n", daftarMatkul[j].Nama, daftarMatkul[j].SKS)
			tugas := inputNilai("    Nilai Tugas (0-100) : ")
			uts := inputNilai("    Nilai UTS   (0-100) : ")
			uas := inputNilai("    Nilai UAS   (0-100) : ")

			akhir := (tugas * 0.30) + (uts * 0.35) + (uas * 0.35)
			grade := konversiGrade(akhir)
			bobot := konversiBobot(grade)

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
		daftarMhs[i].Status, daftarMhs[i].Predikat, daftarMhs[i].KodeStatus = tentukanKelulusan(daftarMhs[i].IP, adaE)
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

		fmt.Printf("   Total SKS: %d | IP: %.2f | Status: %s (%c) | Keterangan: %s\n",
			totalSKS, mhs.IP, mhs.Status, mhs.KodeStatus, mhs.Predikat)
	}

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

	rataRataIP = jumlahIP / float64(jumlahMhs)

	fmt.Println("\nRekapitulasi Kelulusan")
	fmt.Printf("%-4s %-12s %-20s %6s %-4s %-12s %-20s\n",
		"No", "NIM", "Nama", "IP", "Kode", "Status", "Predikat/Ket")

	for j := 0; j < jumlahMhs; j++ {
		mhs := daftarMhs[j]
		fmt.Printf("%-4d %-12s %-20s %6.2f %-4c %-12s %-20s\n",
			j+1, mhs.NIM, mhs.Nama, mhs.IP, mhs.KodeStatus, mhs.Status, mhs.Predikat)
	}

	fmt.Println()
	fmt.Printf("Total Mahasiswa : %d\n", jumlahMhs)
	fmt.Printf("Lulus           : %d\n", totalLulus)
	fmt.Printf("Tidak Lulus     : %d\n", totalTidakLulus)
	fmt.Printf("Rata-rata IP    : %.2f\n", rataRataIP)
	fmt.Printf("IP Tertinggi    : %.2f (%s)\n", daftarMhs[idxTertinggi].IP, daftarMhs[idxTertinggi].Nama)
	fmt.Printf("IP Terendah     : %.2f (%s)\n", daftarMhs[idxTerendah].IP, daftarMhs[idxTerendah].Nama)
}
