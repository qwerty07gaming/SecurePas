package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode"
)

type Akun struct {
	NamaLayanan    string
	Email          string
	KataSandi      string
	TanggalUpdate  string
}

var daftarAkun []Akun
var scanner = bufio.NewScanner(os.Stdin)

func input(prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func hitungKekuatan(sandi string) string {
	var punya_huruf_besar, punya_huruf_kecil, punya_angka, punya_simbol bool
	for _, c := range sandi {
		switch {
		case unicode.IsUpper(c):
			punya_huruf_besar = true
		case unicode.IsLower(c):
			punya_huruf_kecil = true
		case unicode.IsDigit(c):
			punya_angka = true
		default:
			punya_simbol = true
		}
	}
	skor := 0
	if len(sandi) >= 8 {
		skor++
	}
	if punya_huruf_besar {
		skor++
	}
	if punya_huruf_kecil {
		skor++
	}
	if punya_angka {
		skor++
	}
	if punya_simbol {
		skor++
	}
	if skor <= 2 {
		return "Lemah"
	} else if skor <= 4 {
		return "Sedang"
	}
	return "Kuat"
}

func tambahAkun() {
	layanan := input("Nama Layanan : ")
	email := input("Email        : ")
	sandi := input("Kata Sandi   : ")
	akun := Akun{
		NamaLayanan:   layanan,
		Email:         email,
		KataSandi:     sandi,
		TanggalUpdate: time.Now().Format("02-01-2006"),
	}
	daftarAkun = append(daftarAkun, akun)
	fmt.Println("Akun berhasil ditambahkan!")
}

func tampilkanSemua() {
	if len(daftarAkun) == 0 {
		fmt.Println("Belum ada akun tersimpan.")
		return
	}
	fmt.Println("\n===== DAFTAR AKUN =====")
	for i, a := range daftarAkun {
		fmt.Printf("[%d] Layanan: %s | Email: %s | Sandi: %s | Update: %s | Kekuatan: %s\n",
			i+1, a.NamaLayanan, a.Email, a.KataSandi, a.TanggalUpdate, hitungKekuatan(a.KataSandi))
	}
}

func ubahAkun() {
	tampilkanSemua()
	if len(daftarAkun) == 0 {
		return
	}
	var idx int
	fmt.Print("Masukkan nomor akun yang ingin diubah: ")
	fmt.Scan(&idx)
	scanner.Scan()
	if idx < 1 || idx > len(daftarAkun) {
		fmt.Println("Nomor tidak valid.")
		return
	}
	idx--
	daftarAkun[idx].NamaLayanan = input("Nama Layanan baru : ")
	daftarAkun[idx].Email = input("Email baru        : ")
	daftarAkun[idx].KataSandi = input("Kata Sandi baru   : ")
	daftarAkun[idx].TanggalUpdate = time.Now().Format("02-01-2006")
	fmt.Println("Akun berhasil diubah!")
}

func hapusAkun() {
	tampilkanSemua()
	if len(daftarAkun) == 0 {
		return
	}
	var idx int
	fmt.Print("Masukkan nomor akun yang ingin dihapus: ")
	fmt.Scan(&idx)
	scanner.Scan()
	if idx < 1 || idx > len(daftarAkun) {
		fmt.Println("Nomor tidak valid.")
		return
	}
	idx--
	daftarAkun = append(daftarAkun[:idx], daftarAkun[idx+1:]...)
	fmt.Println("Akun berhasil dihapus!")
}

func sequentialSearch(keyword string) {
	fmt.Println("\n--- Hasil Sequential Search ---")
	ditemukan := false
	for i, a := range daftarAkun {
		if strings.EqualFold(a.NamaLayanan, keyword) {
			fmt.Printf("Ditemukan di indeks [%d]: %s | %s\n", i, a.NamaLayanan, a.Email)
			ditemukan = true
		}
	}
	if !ditemukan {
		fmt.Println("Akun tidak ditemukan.")
	}
}

func selectionSort() {
	n := len(daftarAkun)
	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			if strings.ToLower(daftarAkun[j].NamaLayanan) < strings.ToLower(daftarAkun[minIdx].NamaLayanan) {
				minIdx = j
			}
		}
		daftarAkun[i], daftarAkun[minIdx] = daftarAkun[minIdx], daftarAkun[i]
	}
}

func binarySearch(keyword string) {
	selectionSort()
	fmt.Println("\n--- Hasil Binary Search (data sudah diurutkan) ---")
	low, high := 0, len(daftarAkun)-1
	for low <= high {
		mid := (low + high) / 2
		cmp := strings.Compare(strings.ToLower(daftarAkun[mid].NamaLayanan), strings.ToLower(keyword))
		if cmp == 0 {
			a := daftarAkun[mid]
			fmt.Printf("Ditemukan di indeks [%d]: %s | %s\n", mid, a.NamaLayanan, a.Email)
			return
		} else if cmp < 0 {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	fmt.Println("Akun tidak ditemukan.")
}

func insertionSort() {
	n := len(daftarAkun)
	for i := 1; i < n; i++ {
		kunci := daftarAkun[i]
		j := i - 1
		for j >= 0 && daftarAkun[j].TanggalUpdate > kunci.TanggalUpdate {
			daftarAkun[j+1] = daftarAkun[j]
			j--
		}
		daftarAkun[j+1] = kunci
	}
}

func menuCari() {
	keyword := input("Masukkan nama layanan yang dicari: ")
	fmt.Println("1. Sequential Search")
	fmt.Println("2. Binary Search")
	pilih := input("Pilih metode: ")
	switch pilih {
	case "1":
		sequentialSearch(keyword)
	case "2":
		binarySearch(keyword)
	default:
		fmt.Println("Pilihan tidak valid.")
	}
}

func menuUrut() {
	fmt.Println("1. Selection Sort (alfabetis)")
	fmt.Println("2. Insertion Sort (tanggal update)")
	pilih := input("Pilih metode: ")
	switch pilih {
	case "1":
		selectionSort()
		fmt.Println("Data berhasil diurutkan secara alfabetis.")
		tampilkanSemua()
	case "2":
		insertionSort()
		fmt.Println("Data berhasil diurutkan berdasarkan tanggal update.")
		tampilkanSemua()
	default:
		fmt.Println("Pilihan tidak valid.")
	}
}

func statistik() {
	total := len(daftarAkun)
	if total == 0 {
		fmt.Println("Belum ada akun.")
		return
	}
	lemah, sedang, kuat := 0, 0, 0
	for _, a := range daftarAkun {
		switch hitungKekuatan(a.KataSandi) {
		case "Lemah":
			lemah++
		case "Sedang":
			sedang++
		case "Kuat":
			kuat++
		}
	}
	fmt.Printf("\n===== STATISTIK =====\n")
	fmt.Printf("Total Akun  : %d\n", total)
	fmt.Printf("Kuat        : %d akun\n", kuat)
	fmt.Printf("Sedang      : %d akun\n", sedang)
	fmt.Printf("Lemah       : %d akun\n", lemah)
}

func main() {
	for {
		fmt.Println("\n====== SecurePass ======")
		fmt.Println("1. Tambah Akun")
		fmt.Println("2. Lihat Semua Akun")
		fmt.Println("3. Ubah Akun")
		fmt.Println("4. Hapus Akun")
		fmt.Println("5. Cari Akun")
		fmt.Println("6. Urutkan Akun")
		fmt.Println("7. Statistik")
		fmt.Println("0. Keluar")
		pilih := input("Pilih menu: ")
		switch pilih {
		case "1":
			tambahAkun()
		case "2":
			tampilkanSemua()
		case "3":
			ubahAkun()
		case "4":
			hapusAkun()
		case "5":
			menuCari()
		case "6":
			menuUrut()
		case "7":
			statistik()
		case "0":
			fmt.Println("Sampai jumpa!")
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
