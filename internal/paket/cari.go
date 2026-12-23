package paket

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
)

// Cari menampilkan menu pencarian paket.
func Cari(rs *model.Data) { //?Procedure pencarian paket
	var daftar []tampilan.OpsiMenu
	var pilihan, idx, i, jumlah, id int
	var kata string

	daftar = []tampilan.OpsiMenu{
		{Label: "Cari berdasarkan ID (Binary Search)", Kode: cariByID},
		{Label: "Cari berdasarkan Nama (Sequential Search)", Kode: cariByNama},
	}
	pilihan = tampilan.PilihMenu("Cari Paket", daftar, "Kembali")
	switch pilihan {
	case cariByID:
		id = tampilan.BacaAngka("Masukkan ID Paket: ")
		fmt.Println("(Data diurutkan berdasarkan ID terlebih dahulu agar Binary Search dapat dipakai)")
		insertionSort(rs, kunciID, true)
		idx = binarySearch(rs, id)
		if idx == -1 {
			tampilan.Gagal("Data Paket tidak ditemukan")
		} else {
			cetakBaris(rs.Paket[idx])
		}
	case cariByNama:
		kata = strings.ToLower(tampilan.BacaTeks("Masukkan nama paket (boleh sebagian): "))
		jumlah = 0
		for i = 0; i < rs.NPaket; i++ {
			if rs.Paket[i].Ada && strings.Contains(strings.ToLower(rs.Paket[i].Nama), kata) {
				cetakBaris(rs.Paket[i])
				jumlah++
			}
		}
		if jumlah == 0 {
			tampilan.Gagal("Data Paket tidak ditemukan")
		}
	}
}

func binarySearch(rs *model.Data, id int) int { //?Function Binary Search, data wajib sudah terurut menurut ID
	var kiri, kanan, tengah int

	kiri = 0
	kanan = rs.NPaket - 1
	for kiri <= kanan {
		tengah = (kiri + kanan) / 2
		if rs.Paket[tengah].ID == id {
			return tengah
		} else if rs.Paket[tengah].ID < id {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}
