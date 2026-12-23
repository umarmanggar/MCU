package pasien

import (
	"fmt"

	"github.com/umarmanggar/MCU/internal/model"
	"github.com/umarmanggar/MCU/internal/tampilan"
)

// Batalkan membatalkan kunjungan pasien (Petugas).
func Batalkan(rs *model.Data) { //?Procedure membatalkan pendaftaran pasien
	var idx int

	idx = rs.IndeksPasien(tampilan.BacaAngka("Masukkan ID Pasien yang dibatalkan: "))
	if idx == -1 {
		tampilan.Gagal("Data Pasien tidak ditemukan")
	} else if tampilan.Konfirmasi("Batalkan kunjungan " + rs.Pasien[idx].Nama + "?") {
		rs.Pasien[idx].UbahStatus(model.StatusBatal)
	}
}

// MulaiPemeriksaan memindahkan pasien dari Terdaftar ke Dalam Pemeriksaan (Penunjang).
func MulaiPemeriksaan(rs *model.Data) { //?Procedure Penunjang memulai pemeriksaan
	var idx int

	fmt.Println("Pasien yang menunggu diperiksa:")
	if !tampilkanDenganStatus(rs, model.StatusTerdaftar) {
		fmt.Println("Tidak ada pasien dengan status Terdaftar")
		return
	}
	idx = rs.IndeksPasien(tampilan.BacaAngka("Masukkan ID Pasien: "))
	if idx == -1 {
		tampilan.Gagal("Data Pasien tidak ditemukan")
	} else {
		rs.Pasien[idx].UbahStatus(model.StatusPemeriksaan)
	}
}

// SelesaikanPemeriksaan menyerahkan pasien ke dokter; wajib sudah ada minimal satu hasil (Penunjang).
func SelesaikanPemeriksaan(rs *model.Data) { //?Procedure Penunjang menyerahkan pasien ke dokter
	var idx int

	fmt.Println("Pasien yang sedang diperiksa:")
	if !tampilkanDenganStatus(rs, model.StatusPemeriksaan) {
		fmt.Println("Tidak ada pasien dengan status Dalam Pemeriksaan")
		return
	}
	idx = rs.IndeksPasien(tampilan.BacaAngka("Masukkan ID Pasien: "))
	if idx == -1 {
		tampilan.Gagal("Data Pasien tidak ditemukan")
	} else if rs.JumlahHasilPasien(rs.Pasien[idx].ID) == 0 {
		tampilan.Gagal("Belum ada hasil pemeriksaan yang diinput untuk pasien ini")
	} else {
		rs.Pasien[idx].UbahStatus(model.StatusMenungguDokter)
	}
}

func pilihTindakLanjut() int { //?Function memilih tindak lanjut
	var i int

	for i = model.TindakPulang; i <= model.TindakRujukInap; i++ {
		fmt.Printf("%d. %s\n", i, model.NamaTindakLanjut(i))
	}
	return tampilan.BacaRentang("Tindak lanjut: ", model.TindakPulang, model.TindakRujukInap)
}

// TulisKesimpulan mencatat kesimpulan dan tindak lanjut lalu menyelesaikan kunjungan (Dokter).
func TulisKesimpulan(rs *model.Data) { //?Procedure Dokter menulis kesimpulan dan tindak lanjut
	var idx int

	fmt.Println("Antrean pasien menunggu dokter:")
	if !tampilkanDenganStatus(rs, model.StatusMenungguDokter) {
		fmt.Println("Tidak ada pasien yang menunggu dokter")
		return
	}
	idx = rs.IndeksPasien(tampilan.BacaAngka("Masukkan ID Pasien: "))
	if idx == -1 {
		tampilan.Gagal("Data Pasien tidak ditemukan")
		return
	}
	if rs.Pasien[idx].Status != model.StatusMenungguDokter {
		tampilan.Gagal("Pasien tidak berada dalam antrean dokter")
		return
	}
	tampilkanDetail(rs, idx)
	rs.Pasien[idx].Kesimpulan = tampilan.BacaTeks("Kesimpulan dokter: ")
	rs.Pasien[idx].TindakLanjut = pilihTindakLanjut()
	rs.Pasien[idx].UbahStatus(model.StatusSelesai)
}
