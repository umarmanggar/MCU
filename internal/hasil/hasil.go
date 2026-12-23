// Package hasil mengurus hasil pemeriksaan penunjang (laboratorium dan radiologi).
package hasil

import (
	"fmt"
	"strings"

	"github.com/umarmanggar/MCU/internal/model"
	"github.com/umarmanggar/MCU/internal/tampilan"
)

// Kode menu pencarian.
const (
	cariByID int = iota + 1
	cariByJenis
	cariByNama
)

func pilihJenis() string { //?Function memilih jenis pemeriksaan penunjang
	fmt.Println("Jenis: 1. Lab  2. Radiologi")
	if tampilan.BacaRentang("Pilihan: ", 1, 2) == 1 {
		return model.JenisLab
	}
	return model.JenisRadiologi
}

// Tambah menyimpan hasil pemeriksaan baru. Status pasien ikut naik ke Dalam Pemeriksaan bila masih Terdaftar.
func Tambah(rs *model.Data) { //?Procedure Penunjang menginput hasil pemeriksaan
	var baru model.HasilPeriksa
	var slot, idxPasien int

	slot = rs.SlotHasil()
	if slot == -1 {
		tampilan.Gagal("Data hasil sudah penuh")
		return
	}
	tampilan.Judul("Input Hasil Pemeriksaan")
	idxPasien = rs.IndeksPasien(tampilan.BacaAngka("Masukkan ID Pasien: "))
	if idxPasien == -1 {
		tampilan.Gagal("Data Pasien tidak ditemukan")
		return
	}
	if rs.Pasien[idxPasien].Status != model.StatusTerdaftar && rs.Pasien[idxPasien].Status != model.StatusPemeriksaan {
		tampilan.Gagal("Hasil tidak dapat ditambahkan, status pasien: " + model.NamaStatus(rs.Pasien[idxPasien].Status))
		return
	}
	fmt.Println("Pasien:", rs.Pasien[idxPasien].Nama, "- Paket", rs.Pasien[idxPasien].Paket)
	baru.IDPasien = rs.Pasien[idxPasien].ID
	baru.Jenis = pilihJenis()
	baru.Pemeriksaan = tampilan.BacaTeks("Nama pemeriksaan (contoh: Darah rutin): ")
	baru.Hasil = tampilan.BacaTeks("Hasil: ")
	baru.ID = rs.IDBerikutHasil
	baru.Ada = true
	rs.IDBerikutHasil++
	rs.Hasil[slot] = baru
	if slot >= rs.NHasil {
		rs.NHasil = slot + 1
	}
	tampilan.Sukses(fmt.Sprintf("Hasil berhasil disimpan dengan ID %d", baru.ID))
	if rs.Pasien[idxPasien].Status == model.StatusTerdaftar {
		rs.Pasien[idxPasien].UbahStatus(model.StatusPemeriksaan)
	}
}

func terkunci(rs *model.Data, idx int) bool { //?Function true jika kunjungan pasien sudah selesai/batal sehingga hasil tidak boleh diubah
	var idxPasien int

	idxPasien = rs.IndeksPasien(rs.Hasil[idx].IDPasien)
	return idxPasien == -1 || rs.Pasien[idxPasien].Terkunci()
}

// Ubah mengubah jenis, nama pemeriksaan, atau isi hasil.
func Ubah(rs *model.Data) { //?Procedure mengubah hasil pemeriksaan
	var daftar []tampilan.OpsiMenu
	var idx, pilihan int

	idx = rs.IndeksHasil(tampilan.BacaAngka("Masukkan ID Hasil yang ingin diubah: "))
	if idx == -1 {
		tampilan.Gagal("Data Hasil tidak ditemukan")
		return
	}
	if terkunci(rs, idx) {
		tampilan.Gagal("Data terkunci karena kunjungan pasien sudah selesai/dibatalkan")
		return
	}
	daftar = []tampilan.OpsiMenu{
		{Label: "Jenis (Lab/Radiologi)", Kode: 1},
		{Label: "Nama pemeriksaan", Kode: 2},
		{Label: "Hasil", Kode: 3},
	}
	pilihan = tampilan.PilihMenu("Pilih data yang ingin diubah", daftar, "Batal")
	switch pilihan {
	case 1:
		rs.Hasil[idx].Jenis = pilihJenis()
	case 2:
		rs.Hasil[idx].Pemeriksaan = tampilan.BacaTeks("Masukkan Nama Pemeriksaan Baru: ")
	case 3:
		rs.Hasil[idx].Hasil = tampilan.BacaTeks("Masukkan Hasil Baru: ")
	default:
		return
	}
	tampilan.Sukses("Data berhasil diubah")
}

// Hapus menghapus hasil pemeriksaan yang belum terkunci.
func Hapus(rs *model.Data) { //?Procedure menghapus hasil pemeriksaan
	var idx int

	idx = rs.IndeksHasil(tampilan.BacaAngka("Masukkan ID Hasil yang ingin dihapus: "))
	if idx == -1 {
		tampilan.Gagal("Data Hasil tidak ditemukan")
	} else if terkunci(rs, idx) {
		tampilan.Gagal("Data terkunci karena kunjungan pasien sudah selesai/dibatalkan")
	} else if tampilan.Konfirmasi("Yakin hapus hasil " + rs.Hasil[idx].Pemeriksaan + "?") {
		rs.Hasil[idx].Ada = false
		tampilan.Sukses("Data Hasil berhasil dihapus")
	}
}

func cetakBaris(h model.HasilPeriksa) {
	fmt.Printf("  [H%d] %-9s %-18s : %s\n", h.ID, h.Jenis, tampilan.Potong(h.Pemeriksaan, 18), h.Hasil)
}

// cetakDenganPasien mencetak satu hasil. Nama pasien hanya dicetak saat berganti pasien (terakhir menyimpan ID pasien sebelumnya).
func cetakDenganPasien(rs *model.Data, h model.HasilPeriksa, terakhir *int) {
	var nama string
	var idx int

	if h.IDPasien != *terakhir {
		nama = "(pasien dihapus)"
		idx = rs.IndeksPasien(h.IDPasien)
		if idx != -1 {
			nama = rs.Pasien[idx].Nama
		}
		fmt.Printf("Pasien %d - %s\n", h.IDPasien, nama)
		*terakhir = h.IDPasien
	}
	cetakBaris(h)
}

// TampilkanUntukPasien menampilkan semua hasil milik satu pasien.
func TampilkanUntukPasien(rs *model.Data, idPasien int) { //?Procedure menampilkan hasil milik satu pasien
	var i, jumlah int

	jumlah = 0
	for i = 0; i < rs.NHasil; i++ {
		if rs.Hasil[i].Ada && rs.Hasil[i].IDPasien == idPasien {
			cetakBaris(rs.Hasil[i])
			jumlah++
		}
	}
	if jumlah == 0 {
		fmt.Println("  Belum ada hasil pemeriksaan")
	}
}

// TampilkanSemua menampilkan seluruh hasil pemeriksaan.
func TampilkanSemua(rs *model.Data) { //?Procedure menampilkan seluruh hasil pemeriksaan
	var i, jumlah, terakhir int

	fmt.Println("Daftar Semua Hasil Pemeriksaan:")
	jumlah = 0
	terakhir = 0
	for i = 0; i < rs.NHasil; i++ {
		if rs.Hasil[i].Ada {
			cetakDenganPasien(rs, rs.Hasil[i], &terakhir)
			jumlah++
		}
	}
	if jumlah == 0 {
		fmt.Println("Belum ada hasil pemeriksaan")
	}
}

// Cari menampilkan menu pencarian hasil pemeriksaan.
func Cari(rs *model.Data) { //?Procedure pencarian hasil pemeriksaan
	var daftar []tampilan.OpsiMenu
	var pilihan, i, jumlah, idPasien, terakhir int
	var jenis, kata string

	daftar = []tampilan.OpsiMenu{
		{Label: "Cari berdasarkan ID Pasien", Kode: cariByID},
		{Label: "Cari berdasarkan Jenis (Lab/Radiologi)", Kode: cariByJenis},
		{Label: "Cari berdasarkan Nama Pemeriksaan", Kode: cariByNama},
	}
	pilihan = tampilan.PilihMenu("Cari Hasil Pemeriksaan", daftar, "Kembali")
	jumlah = 0
	terakhir = 0
	switch pilihan {
	case cariByID:
		idPasien = tampilan.BacaAngka("Masukkan ID Pasien: ")
		for i = 0; i < rs.NHasil; i++ {
			if rs.Hasil[i].Ada && rs.Hasil[i].IDPasien == idPasien {
				cetakBaris(rs.Hasil[i])
				jumlah++
			}
		}
	case cariByJenis:
		jenis = pilihJenis()
		for i = 0; i < rs.NHasil; i++ {
			if rs.Hasil[i].Ada && rs.Hasil[i].Jenis == jenis {
				cetakDenganPasien(rs, rs.Hasil[i], &terakhir)
				jumlah++
			}
		}
	case cariByNama:
		kata = strings.ToLower(tampilan.BacaTeks("Masukkan nama pemeriksaan (boleh sebagian): "))
		for i = 0; i < rs.NHasil; i++ {
			if rs.Hasil[i].Ada && strings.Contains(strings.ToLower(rs.Hasil[i].Pemeriksaan), kata) {
				cetakDenganPasien(rs, rs.Hasil[i], &terakhir)
				jumlah++
			}
		}
	default:
		return
	}
	if jumlah == 0 {
		tampilan.Gagal("Data Hasil tidak ditemukan")
	}
}
