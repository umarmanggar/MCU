package pasien

import (
	"fmt"
	"strings"

	"github.com/umarmanggar/MCU/internal/model"
	"github.com/umarmanggar/MCU/internal/tampilan"
)

// Kode menu pencarian.
const (
	cariByID int = iota + 1
	cariByNama
	cariByStatus
)

// Cari menampilkan menu pencarian pasien.
func Cari(rs *model.Data) { //?Procedure pencarian pasien
	var daftar []tampilan.OpsiMenu
	var pilihan, id, idx, i, jumlah, status int
	var kata string

	daftar = []tampilan.OpsiMenu{
		{Label: "Cari berdasarkan ID (Binary Search)", Kode: cariByID},
		{Label: "Cari berdasarkan Nama (Sequential Search)", Kode: cariByNama},
		{Label: "Cari berdasarkan Status (Sequential Search)", Kode: cariByStatus},
	}
	pilihan = tampilan.PilihMenu("Cari Pasien", daftar, "Kembali")
	switch pilihan {
	case cariByID:
		id = tampilan.BacaAngka("Masukkan ID Pasien: ")
		fmt.Println("(Data diurutkan berdasarkan ID terlebih dahulu agar Binary Search dapat dipakai)")
		insertionSort(rs, kunciID, true)
		idx = binarySearch(rs, id)
		if idx == -1 {
			tampilan.Gagal("Data Pasien tidak ditemukan")
		} else {
			tampilkanDetail(rs, idx)
		}
	case cariByNama:
		kata = strings.ToLower(tampilan.BacaTeks("Masukkan nama (boleh sebagian): "))
		jumlah = 0
		for i = 0; i < rs.NPasien; i++ {
			if rs.Pasien[i].Ada && strings.Contains(strings.ToLower(rs.Pasien[i].Nama), kata) {
				if jumlah == 0 {
					cetakJudul()
				}
				cetakBaris(rs.Pasien[i])
				jumlah++
			}
		}
		if jumlah == 0 {
			tampilan.Gagal("Data Pasien tidak ditemukan")
		}
	case cariByStatus:
		for i = model.StatusTerdaftar; i <= model.StatusBatal; i++ {
			fmt.Printf("%d. %s\n", i, model.NamaStatus(i))
		}
		status = tampilan.BacaRentang("Pilih status: ", model.StatusTerdaftar, model.StatusBatal)
		if !tampilkanDenganStatus(rs, status) {
			fmt.Println("Tidak ada pasien dengan status", model.NamaStatus(status))
		}
	}
}

func binarySearch(rs *model.Data, id int) int { //?Function Binary Search, data wajib sudah terurut menurut ID
	var kiri, kanan, tengah int

	kiri = 0
	kanan = rs.NPasien - 1
	for kiri <= kanan {
		tengah = (kiri + kanan) / 2
		if rs.Pasien[tengah].ID == id {
			return tengah
		} else if rs.Pasien[tengah].ID < id {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}
