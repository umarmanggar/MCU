// Package pasien mengurus data pasien MCU: CRUD, pencarian, pengurutan, dan alur status kunjungan.
package pasien

import (
	"fmt"

	"github.com/umarmanggar/MCU/internal/hasil"
	"github.com/umarmanggar/MCU/internal/model"
	"github.com/umarmanggar/MCU/internal/paket"
	"github.com/umarmanggar/MCU/internal/tampilan"
)

func pilihPenjamin() string { //?Function memilih penjamin biaya
	fmt.Println("Penjamin: 1. Pribadi  2. Perusahaan  3. Asuransi")
	switch tampilan.BacaRentang("Pilihan: ", 1, 3) {
	case 1:
		return "Pribadi"
	case 2:
		return "Perusahaan"
	}
	return "Asuransi"
}

// Tambah mendaftarkan pasien baru dengan status Terdaftar.
func Tambah(rs *model.Data) { //?Procedure untuk menambah data pasien
	var baru model.Pasien
	var slot, idxPaket int

	slot = rs.SlotPasien()
	if slot == -1 {
		tampilan.Gagal("Data pasien sudah penuh")
		return
	}
	tampilan.Judul("Input Data Pasien")
	paket.TampilkanSemua(rs)
	idxPaket = rs.IndeksPaket(tampilan.BacaAngka("Masukkan ID Paket: "))
	if idxPaket == -1 {
		tampilan.Gagal("Paket tidak tersedia")
		return
	}
	baru.Nama = tampilan.BacaTeks("Enter Patient Name: ")
	baru.Umur = tampilan.BacaRentang("Enter Patient Age: ", 0, 120)
	baru.Penjamin = pilihPenjamin()
	baru.Waktu = tampilan.BacaTanggal("Tanggal pemeriksaan (yyyy mm dd): ")
	baru.Paket = rs.Paket[idxPaket].Nama
	baru.Biaya = rs.Paket[idxPaket].Biaya
	baru.ID = rs.IDBerikutPasien
	baru.Status = model.StatusTerdaftar
	baru.TindakLanjut = model.TindakBelum
	baru.Ada = true
	rs.IDBerikutPasien++
	rs.Pasien[slot] = baru
	if slot >= rs.NPasien {
		rs.NPasien = slot + 1
	}
	tampilan.Sukses(fmt.Sprintf("Pasien berhasil didaftarkan dengan ID %d", baru.ID))
}

// Ubah mengubah data pasien selama kunjungannya belum selesai atau dibatalkan.
func Ubah(rs *model.Data) { //?Procedure untuk mengubah data pasien
	var idx, idxPaket, pilihan int
	var daftar []tampilan.OpsiMenu

	idx = rs.IndeksPasien(tampilan.BacaAngka("Masukkan ID Pasien yang ingin diubah: "))
	if idx == -1 {
		tampilan.Gagal("Data Pasien tidak ditemukan")
		return
	}
	if rs.Pasien[idx].Terkunci() {
		tampilan.Gagal("Data terkunci karena kunjungan sudah " + model.NamaStatus(rs.Pasien[idx].Status))
		return
	}
	daftar = []tampilan.OpsiMenu{
		{Label: "Nama", Kode: 1},
		{Label: "Umur", Kode: 2},
		{Label: "Paket", Kode: 3},
		{Label: "Tanggal Pemeriksaan", Kode: 4},
		{Label: "Penjamin", Kode: 5},
	}
	pilihan = tampilan.PilihMenu("Pilih data yang ingin diubah", daftar, "Batal")
	switch pilihan {
	case 1:
		rs.Pasien[idx].Nama = tampilan.BacaTeks("Masukkan Nama Baru: ")
	case 2:
		rs.Pasien[idx].Umur = tampilan.BacaRentang("Masukkan Umur Baru: ", 0, 120)
	case 3:
		if rs.Pasien[idx].Status != model.StatusTerdaftar {
			tampilan.Gagal("Paket hanya dapat diubah sebelum pemeriksaan dimulai")
			return
		}
		paket.TampilkanSemua(rs)
		idxPaket = rs.IndeksPaket(tampilan.BacaAngka("Masukkan ID Paket Baru: "))
		if idxPaket == -1 {
			tampilan.Gagal("Paket tidak tersedia")
			return
		}
		rs.Pasien[idx].Paket = rs.Paket[idxPaket].Nama
		rs.Pasien[idx].Biaya = rs.Paket[idxPaket].Biaya
	case 4:
		rs.Pasien[idx].Waktu = tampilan.BacaTanggal("Masukkan Tanggal Baru (yyyy mm dd): ")
	case 5:
		rs.Pasien[idx].Penjamin = pilihPenjamin()
	default:
		return
	}
	tampilan.Sukses("Data berhasil diubah")
}

// Hapus menghapus pasien beserta hasil pemeriksaannya.
func Hapus(rs *model.Data) { //?Procedure untuk menghapus data pasien
	var idx, i, jumlahHasil, id int

	id = tampilan.BacaAngka("Masukkan ID Pasien yang ingin dihapus: ")
	idx = rs.IndeksPasien(id)
	if idx == -1 {
		tampilan.Gagal("Data Pasien tidak ditemukan")
		return
	}
	if !tampilan.Konfirmasi("Yakin hapus pasien " + rs.Pasien[idx].Nama + " beserta hasil pemeriksaannya?") {
		return
	}
	rs.Pasien[idx].Ada = false
	jumlahHasil = 0
	for i = 0; i < rs.NHasil; i++ {
		if rs.Hasil[i].Ada && rs.Hasil[i].IDPasien == id {
			rs.Hasil[i].Ada = false
			jumlahHasil++
		}
	}
	tampilan.Sukses(fmt.Sprintf("Data Pasien berhasil dihapus, %d hasil pemeriksaan ikut dihapus", jumlahHasil))
}

// Lebar kolom tabel pasien: ID 4, Nama 17, Umur 4, Paket 9, Tanggal 10, Status 17, Biaya 12 (+ spasi) = 79.
func cetakBaris(p model.Pasien) {
	fmt.Printf("%-4d %-17s %-4d %-9s %-10s %-17s %12s\n",
		p.ID, tampilan.Potong(p.Nama, 17), p.Umur, tampilan.Potong(p.Paket, 9),
		model.FormatTanggal(p.Waktu), model.NamaStatus(p.Status), model.FormatRupiah(p.Biaya))
}

func cetakJudul() {
	fmt.Printf("%-4s %-17s %-4s %-9s %-10s %-17s %12s\n", "ID", "Nama", "Umur", "Paket", "Tanggal", "Status", "Biaya")
	tampilan.GarisTabel(79)
}

// TampilkanSemua menampilkan seluruh pasien.
func TampilkanSemua(rs *model.Data) { //?Procedure untuk menampilkan seluruh data pasien
	var i int

	fmt.Println("Daftar Semua Pasien:")
	if rs.JumlahPasien() == 0 {
		fmt.Println("Belum ada data pasien")
		return
	}
	cetakJudul()
	for i = 0; i < rs.NPasien; i++ {
		if rs.Pasien[i].Ada {
			cetakBaris(rs.Pasien[i])
		}
	}
}

func tampilkanDenganStatus(rs *model.Data, status int) bool { //?Function menampilkan pasien dengan status tertentu, true jika ada
	var i, jumlah int

	jumlah = 0
	for i = 0; i < rs.NPasien; i++ {
		if rs.Pasien[i].Ada && rs.Pasien[i].Status == status {
			if jumlah == 0 {
				cetakJudul()
			}
			cetakBaris(rs.Pasien[i])
			jumlah++
		}
	}
	return jumlah > 0
}

func tampilkanAlur(status int) { //?Procedure menampilkan posisi pasien pada alur kunjungan
	var alur [4]string
	var i int

	alur = [4]string{"Terdaftar", "Dalam Pemeriksaan", "Menunggu Dokter", "Selesai"}
	if status == model.StatusBatal {
		fmt.Printf("%-14s: \x1b[31mDibatalkan\x1b[0m\n", "Alur")
		return
	}
	fmt.Printf("%-14s: ", "Alur")
	for i = 0; i < 4; i++ {
		if i+1 < status {
			fmt.Print("\x1b[90m✔ " + alur[i] + "\x1b[0m")
		} else if i+1 == status {
			fmt.Print("\x1b[32m[" + alur[i] + "]\x1b[0m")
		} else {
			fmt.Print(alur[i])
		}
		if i < 3 {
			fmt.Print(" > ")
		}
	}
	fmt.Println()
}

func tampilkanDetail(rs *model.Data, idx int) { //?Procedure menampilkan detail satu pasien
	var p model.Pasien

	p = rs.Pasien[idx]
	tampilan.Judul("Detail Pasien")
	fmt.Printf("%-14s: %d\n", "ID", p.ID)
	fmt.Printf("%-14s: %s (%d tahun)\n", "Nama", p.Nama, p.Umur)
	fmt.Printf("%-14s: %s - %s\n", "Paket", p.Paket, model.FormatRupiah(p.Biaya))
	fmt.Printf("%-14s: %s\n", "Penjamin", p.Penjamin)
	fmt.Printf("%-14s: %s\n", "Tanggal", model.FormatTanggal(p.Waktu))
	fmt.Printf("%-14s: %s\n", "Status", model.NamaStatus(p.Status))
	tampilkanAlur(p.Status)
	fmt.Printf("%-14s:\n", "Hasil")
	hasil.TampilkanUntukPasien(rs, p.ID)
	if p.Status == model.StatusSelesai {
		fmt.Printf("%-14s: %s\n", "Kesimpulan", p.Kesimpulan)
		fmt.Printf("%-14s: %s\n", "Tindak lanjut", model.NamaTindakLanjut(p.TindakLanjut))
	}
	tampilan.GarisTabel(60)
}

// CekStatus menampilkan status dan detail kunjungan satu pasien.
func CekStatus(rs *model.Data) { //?Procedure cek status pasien berdasarkan ID
	var idx int

	idx = rs.IndeksPasien(tampilan.BacaAngka("Masukkan ID Pasien: "))
	if idx == -1 {
		tampilan.Gagal("Data Pasien tidak ditemukan")
	} else {
		tampilkanDetail(rs, idx)
	}
}
