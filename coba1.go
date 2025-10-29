package main

import (
	"fmt"
	"os"
)

type Kegiatan struct {
	ID            int
	NamaKegiatan  string
	Hari          string
	JumlahPeserta int
}

var daftarKegiatan []Kegiatan
var nextID = 1

func main() {
	for {
		fmt.Println("\n=== Manajemen Jadwal Kegiatan UKM ===")
		fmt.Println("1. Tambah Kegiatan")
		fmt.Println("2. Lihat Semua Kegiatan")
		fmt.Println("3. Hitung Total Peserta")
		fmt.Println("4. Update Kegiatan")
		fmt.Println("5. Hapus Kegiatan")
		fmt.Println("6. Cari Kegiatan")
		fmt.Println("7. Statistik Kegiatan per Hari")
		fmt.Println("8. Keluar")
		fmt.Print("Pilih menu: ")

		var pilihan int
		fmt.Scanln(&pilihan)

		switch pilihan {
		case 1:
			tambahKegiatan()
		case 2:
			tampilkanSemuaKegiatan()
		case 3:
			hitungTotalPeserta()
		case 4:
			updateKegiatan()
		case 5:
			hapusKegiatan()
		case 6:
			cariKegiatan()
		case 7:
			statistikHari()
		case 8:
			os.Exit(0)
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}

func tambahKegiatan() {
	var kegiatan Kegiatan
	kegiatan.ID = nextID
	nextID++

	fmt.Print("Masukkan Nama Kegiatan: ")
	fmt.Scanln(&kegiatan.NamaKegiatan)

	fmt.Print("Masukkan Hari: ")
	fmt.Scanln(&kegiatan.Hari)

	fmt.Print("Masukkan Jumlah Peserta: ")
	fmt.Scanln(&kegiatan.JumlahPeserta)

	daftarKegiatan = append(daftarKegiatan, kegiatan)
	fmt.Println("Kegiatan berhasil ditambahkan!")
}

func tampilkanSemuaKegiatan() {
	if len(daftarKegiatan) == 0 {
		fmt.Println("Belum ada kegiatan yang terdaftar.")
		return
	}

	fmt.Println("\nDaftar Kegiatan UKM:")
	fmt.Println("ID\tNama Kegiatan\tHari\tJumlah Peserta")
	for _, kegiatan := range daftarKegiatan {
		fmt.Printf("%d\t%s\t%s\t%d\n", kegiatan.ID, kegiatan.NamaKegiatan, kegiatan.Hari, kegiatan.JumlahPeserta)
	}
}

func hitungTotalPeserta() {
	total := 0
	for _, kegiatan := range daftarKegiatan {
		total += kegiatan.JumlahPeserta
	}
	fmt.Printf("Total jumlah peserta semua kegiatan: %d\n", total)
}

func updateKegiatan() {
	tampilkanSemuaKegiatan()
	if len(daftarKegiatan) == 0 {
		return
	}

	var id int
	fmt.Print("Masukkan ID kegiatan yang akan diupdate: ")
	fmt.Scanln(&id)

	for i, kegiatan := range daftarKegiatan {
		if kegiatan.ID == id {
			fmt.Print("Masukkan Nama Kegiatan baru: ")
			fmt.Scanln(&daftarKegiatan[i].NamaKegiatan)

			fmt.Print("Masukkan Hari baru: ")
			fmt.Scanln(&daftarKegiatan[i].Hari)

			fmt.Print("Masukkan Jumlah Peserta baru: ")
			fmt.Scanln(&daftarKegiatan[i].JumlahPeserta)

			fmt.Println("Kegiatan berhasil diupdate!")
			return
		}
	}
	fmt.Println("Kegiatan dengan ID tersebut tidak ditemukan.")
}

func hapusKegiatan() {
	tampilkanSemuaKegiatan()
	if len(daftarKegiatan) == 0 {
		return
	}

	var id int
	fmt.Print("Masukkan ID kegiatan yang akan dihapus: ")
	fmt.Scanln(&id)

	for i, kegiatan := range daftarKegiatan {
		if kegiatan.ID == id {
			daftarKegiatan = append(daftarKegiatan[:i], daftarKegiatan[i+1:]...)
			fmt.Println("Kegiatan berhasil dihapus!")
			return
		}
	}
	fmt.Println("Kegiatan dengan ID tersebut tidak ditemukan.")
}

func cariKegiatan() {
	var keyword string
	fmt.Print("Masukkan nama kegiatan atau hari yang ingin dicari: ")
	fmt.Scanln(&keyword)

	found := false
	fmt.Println("Hasil Pencarian:")
	fmt.Println("ID\tNama Kegiatan\tHari\tJumlah Peserta")
	for _, kegiatan := range daftarKegiatan {
		if kegiatan.NamaKegiatan == keyword || kegiatan.Hari == keyword {
			fmt.Printf("%d\t%s\t%s\t%d\n", kegiatan.ID, kegiatan.NamaKegiatan, kegiatan.Hari, kegiatan.JumlahPeserta)
			found = true
		}
	}

	if !found {
		fmt.Println("Tidak ditemukan kegiatan dengan kriteria tersebut.")
	}
}

func statistikHari() {
	statistik := make(map[string]int)
	totalKegiatan := 0

	for _, kegiatan := range daftarKegiatan {
		statistik[kegiatan.Hari]++
		totalKegiatan++
	}

	if totalKegiatan == 0 {
		fmt.Println("Belum ada kegiatan yang terdaftar.")
		return
	}

	fmt.Println("\nStatistik Kegiatan per Hari:")
	for hari, jumlah := range statistik {
		fmt.Printf("%s: %d kegiatan\n", hari, jumlah)
	}
}
