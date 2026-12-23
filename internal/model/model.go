// Package model berisi tipe data, konstanta, dan aturan dasar yang dipakai seluruh aplikasi.
package model

import (
	"fmt"
	"strconv"
)

const NMAX int = 256

// Status alur kunjungan pasien.
const (
	StatusTerdaftar      int = 1
	StatusPemeriksaan    int = 2
	StatusMenungguDokter int = 3
	StatusSelesai        int = 4
	StatusBatal          int = 5
)

// Tindak lanjut (disposisi) setelah dokter menulis kesimpulan.
const (
	TindakBelum          int = 0
	TindakPulang         int = 1
	TindakKontrol        int = 2
	TindakRujukSpesialis int = 3
	TindakRujukInap      int = 4
)

const (
	JenisLab       string = "Lab"
	JenisRadiologi string = "Radiologi"
)

type Tanggal struct {
	Tanggal, Bulan, Tahun int
}

type Pasien struct {
	ID           int
	Nama         string
	Umur         int
	Waktu        Tanggal
	Paket        string
	Penjamin     string
	Biaya        int
	Status       int
	Kesimpulan   string
	TindakLanjut int
	Ada          bool
}

type PaketMCU struct {
	ID        int
	Nama      string
	Deskripsi string
	Biaya     int
	Ada       bool
}

type HasilPeriksa struct {
	ID          int
	IDPasien    int
	Jenis       string
	Pemeriksaan string
	Hasil       string
	Ada         bool
}

type Registrasi struct {
	Nama, UserID, Password, Peran string
	Aktif                         bool
}

type TabPasien [NMAX]Pasien
type TabPaket [NMAX]PaketMCU
type TabHasil [NMAX]HasilPeriksa
type TabRegistrasi [NMAX]Registrasi

// Data menyimpan seluruh data aplikasi beserta jumlahnya
// agar cukup satu pointer yang dikirim antar prosedur.
// N... adalah batas atas indeks terpakai (slot di bawahnya bisa kosong karena data dihapus).
type Data struct {
	Pengguna  TabRegistrasi
	NPengguna int
	Pasien    TabPasien
	NPasien   int
	Paket     TabPaket
	NPaket    int
	Hasil     TabHasil
	NHasil    int

	IDBerikutPasien int
	IDBerikutPaket  int
	IDBerikutHasil  int
}

// NewData membuat Data kosong dengan nomor ID pertama = 1.
func NewData() *Data {
	return &Data{IDBerikutPasien: 1, IDBerikutPaket: 1, IDBerikutHasil: 1}
}

func NamaStatus(status int) string { //?Function nama status alur
	switch status {
	case StatusTerdaftar:
		return "Terdaftar"
	case StatusPemeriksaan:
		return "Dalam Pemeriksaan"
	case StatusMenungguDokter:
		return "Menunggu Dokter"
	case StatusSelesai:
		return "Selesai"
	case StatusBatal:
		return "Dibatalkan"
	}
	return "-"
}

func NamaTindakLanjut(tindak int) string { //?Function nama tindak lanjut
	switch tindak {
	case TindakPulang:
		return "Pulang"
	case TindakKontrol:
		return "Kontrol ulang"
	case TindakRujukSpesialis:
		return "Rujuk poli spesialis"
	case TindakRujukInap:
		return "Rujuk rawat inap"
	}
	return "Belum ditentukan"
}

func NilaiTanggal(t Tanggal) int { //?Function mengubah tanggal menjadi angka yyyymmdd agar mudah dibandingkan
	return t.Tahun*10000 + t.Bulan*100 + t.Tanggal
}

func FormatTanggal(t Tanggal) string {
	return fmt.Sprintf("%02d-%02d-%04d", t.Tanggal, t.Bulan, t.Tahun)
}

func HariDalamBulan(bulan, tahun int) int {
	switch bulan {
	case 2:
		if (tahun%4 == 0 && tahun%100 != 0) || tahun%400 == 0 {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}

func TanggalValid(t Tanggal) bool {
	return t.Tahun >= 1900 && t.Tahun <= 2100 && t.Bulan >= 1 && t.Bulan <= 12 &&
		t.Tanggal >= 1 && t.Tanggal <= HariDalamBulan(t.Bulan, t.Tahun)
}

func FormatRupiah(n int) string { //?Function format angka menjadi Rp 1.000.000
	var teks, hasil string
	var i int

	teks = strconv.Itoa(n)
	hasil = ""
	for i = 0; i < len(teks); i++ {
		if i > 0 && (len(teks)-i)%3 == 0 {
			hasil += "."
		}
		hasil += string(teks[i])
	}
	return "Rp " + hasil
}
