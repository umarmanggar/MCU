// Package paket mengurus data paket MCU: CRUD, pencarian, dan pengurutan.
package paket

import (
	"fmt"
	"strings"

	"github.com/umarmanggar/MCU/internal/model"
	"github.com/umarmanggar/MCU/internal/tampilan"
)

func namaSudahAda(rs *model.Data, nama string, kecuali int) bool { //?Function true jika nama paket sudah dipakai paket lain
	var i int

	for i = 0; i < rs.NPaket; i++ {
		if i != kecuali && rs.Paket[i].Ada && strings.EqualFold(rs.Paket[i].Nama, nama) {
			return true
		}
	}
	return false
}

func dipakaiPasien(rs *model.Data, nama string) bool { //?Function true jika masih ada pasien yang memakai paket
	var i int

	for i = 0; i < rs.NPasien; i++ {
		if rs.Pasien[i].Ada && rs.Pasien[i].Paket == nama {
			return true
		}
	}
	return false
}

func bacaNama(rs *model.Data, kecuali int) string { //?Function membaca nama paket yang belum dipakai
	var nama string

	nama = tampilan.BacaTeks("Enter Package Name: ")
	for namaSudahAda(rs, nama, kecuali) {
		tampilan.Gagal("Nama paket sudah ada")
		nama = tampilan.BacaTeks("Enter Package Name: ")
	}
	return nama
}

// Tambah menambah data paket baru.
func Tambah(rs *model.Data) { //?Procedure untuk menambah data paket
	var baru model.PaketMCU
	var slot int

	slot = rs.SlotPaket()
	if slot == -1 {
		tampilan.Gagal("Data paket sudah penuh")
		return
	}
	tampilan.Judul("Input Data Paket")
	baru.Nama = bacaNama(rs, -1)
	baru.Deskripsi = tampilan.BacaTeks("Deskripsi isi paket: ")
	baru.Biaya = tampilan.BacaRentang("Biaya: ", 1, 1000000000)
	baru.ID = rs.IDBerikutPaket
	baru.Ada = true
	rs.IDBerikutPaket++
	rs.Paket[slot] = baru
	if slot >= rs.NPaket {
		rs.NPaket = slot + 1
	}
	tampilan.Sukses(fmt.Sprintf("Paket berhasil ditambahkan dengan ID %d", baru.ID))
}

// Ubah mengubah nama, deskripsi, atau biaya paket.
func Ubah(rs *model.Data) { //?procedure untuk mengubah data paket
	var daftar []tampilan.OpsiMenu
	var idx, i, pilihan int
	var namaLama string

	idx = rs.IndeksPaket(tampilan.BacaAngka("Masukkan ID Paket yang ingin diubah: "))
	if idx == -1 {
		tampilan.Gagal("Data Paket tidak ditemukan")
		return
	}
	daftar = []tampilan.OpsiMenu{
		{Label: "Nama", Kode: 1},
		{Label: "Deskripsi", Kode: 2},
		{Label: "Biaya", Kode: 3},
	}
	pilihan = tampilan.PilihMenu("Pilih data yang ingin diubah", daftar, "Batal")
	switch pilihan {
	case 1:
		namaLama = rs.Paket[idx].Nama
		rs.Paket[idx].Nama = bacaNama(rs, idx)
		for i = 0; i < rs.NPasien; i++ {
			if rs.Pasien[i].Ada && rs.Pasien[i].Paket == namaLama {
				rs.Pasien[i].Paket = rs.Paket[idx].Nama
			}
		}
	case 2:
		rs.Paket[idx].Deskripsi = tampilan.BacaTeks("Masukkan Deskripsi Baru: ")
	case 3:
		rs.Paket[idx].Biaya = tampilan.BacaRentang("Masukkan Biaya Baru: ", 1, 1000000000)
		fmt.Println("(Biaya pasien yang sudah terdaftar tidak berubah, hanya berlaku untuk pendaftaran baru)")
	default:
		return
	}
	tampilan.Sukses("Data berhasil diubah")
}

// Hapus menghapus paket yang tidak dipakai pasien mana pun.
func Hapus(rs *model.Data) { //?Procedure untuk menghapus data paket
	var idx int

	idx = rs.IndeksPaket(tampilan.BacaAngka("Masukkan ID Paket yang ingin dihapus: "))
	if idx == -1 {
		tampilan.Gagal("Data Paket tidak ditemukan")
	} else if dipakaiPasien(rs, rs.Paket[idx].Nama) {
		tampilan.Gagal("Paket tidak dapat dihapus karena masih dipakai pasien")
	} else if tampilan.Konfirmasi("Yakin hapus paket " + rs.Paket[idx].Nama + "?") {
		rs.Paket[idx].Ada = false
		tampilan.Sukses("Data Paket berhasil dihapus")
	}
}

func cetakBaris(k model.PaketMCU) { //?Satu paket: baris data, lalu deskripsi yang dibungkus agar tidak melebar
	var isi []string
	var i int

	fmt.Printf("%-4d %-14s %14s\n", k.ID, tampilan.Potong(k.Nama, 14), model.FormatRupiah(k.Biaya))
	isi = tampilan.Bungkus(k.Deskripsi, 56)
	for i = 0; i < len(isi); i++ {
		if i == 0 {
			fmt.Println("     Isi: " + isi[i])
		} else {
			fmt.Println("          " + isi[i])
		}
	}
}

// TampilkanSemua menampilkan seluruh paket.
func TampilkanSemua(rs *model.Data) { //?procedure untuk menampilkan seluruh data paket
	var i int

	fmt.Println("Daftar Semua Paket:")
	if rs.JumlahPaket() == 0 {
		fmt.Println("Belum ada data paket")
		return
	}
	fmt.Printf("%-4s %-14s %14s\n", "ID", "Nama", "Biaya")
	tampilan.GarisTabel(34)
	for i = 0; i < rs.NPaket; i++ {
		if rs.Paket[i].Ada {
			cetakBaris(rs.Paket[i])
		}
	}
}
