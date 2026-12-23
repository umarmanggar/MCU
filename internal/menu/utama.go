package menu

import (
	"fmt"

	"github.com/umarmanggar/MCU/internal/akses"
	"github.com/umarmanggar/MCU/internal/akun"
	"github.com/umarmanggar/MCU/internal/hasil"
	"github.com/umarmanggar/MCU/internal/model"
	"github.com/umarmanggar/MCU/internal/paket"
	"github.com/umarmanggar/MCU/internal/pasien"
	"github.com/umarmanggar/MCU/internal/tampilan"
)

// Kode menu utama.
const (
	mInput int = iota + 1
	mUbah
	mHapus
	mTampil
	mCari
	mUrut
	mStatus
	mProses
	mAkun
	mRingkasan
)

// Kode jenis data.
const (
	entPasien int = iota + 1
	entPaket
	entHasil
)

// Kode proses pasien.
const (
	kpBatal int = iota + 1
	kpMulai
	kpSelesai
	kpKesimpulan
)

func daftarMenuUtama(peran string) []tampilan.OpsiMenu { //?Function menyusun menu utama sesuai hak akses peran
	var daftar []tampilan.OpsiMenu

	if akses.Boleh(peran, akses.PasienKelola) || akses.Boleh(peran, akses.PaketKelola) || akses.Boleh(peran, akses.HasilKelola) {
		daftar = append(daftar,
			tampilan.OpsiMenu{Label: "Input Data", Kode: mInput},
			tampilan.OpsiMenu{Label: "Ubah Data", Kode: mUbah},
			tampilan.OpsiMenu{Label: "Hapus Data", Kode: mHapus})
	}
	daftar = append(daftar,
		tampilan.OpsiMenu{Label: "Tampilkan Data", Kode: mTampil},
		tampilan.OpsiMenu{Label: "Cari Data", Kode: mCari},
		tampilan.OpsiMenu{Label: "Urutkan Data", Kode: mUrut},
		tampilan.OpsiMenu{Label: "Cek Status Pasien", Kode: mStatus})
	if akses.Boleh(peran, akses.PasienKelola) || akses.Boleh(peran, akses.PasienProses) || akses.Boleh(peran, akses.PasienKesimpulan) {
		daftar = append(daftar, tampilan.OpsiMenu{Label: "Proses Pasien", Kode: mProses})
	}
	if akses.Boleh(peran, akses.AkunKelola) {
		daftar = append(daftar, tampilan.OpsiMenu{Label: "Kelola Akun", Kode: mAkun})
	}
	if akses.Boleh(peran, akses.Ringkasan) {
		daftar = append(daftar, tampilan.OpsiMenu{Label: "Ringkasan", Kode: mRingkasan})
	}
	return daftar
}

// Utama menampilkan menu utama sesuai peran akun yang sedang login (rs.Pengguna[idx]).
func Utama(rs *model.Data, idx int) {
	var pilihan int
	var peran, nama, userID string

	peran = rs.Pengguna[idx].Peran
	nama = rs.Pengguna[idx].Nama
	userID = rs.Pengguna[idx].UserID
	pilihan = -1
	for pilihan != 0 {
		pilihan = tampilan.PilihMenuInfo("Menu Utama", "Masuk sebagai: "+nama+" ("+peran+")", daftarMenuUtama(peran), "Logout")
		switch pilihan {
		case mInput:
			menuInputData(rs, peran)
		case mUbah:
			menuUbahData(rs, peran)
		case mHapus:
			deleteData(rs, peran)
		case mTampil:
			menampilkanData(rs, peran)
		case mCari:
			menuCari(rs, peran)
		case mUrut:
			sortingData(rs, peran)
		case mStatus:
			pasien.CekStatus(rs)
		case mProses:
			menuProses(rs, peran)
		case mAkun:
			akun.Kelola(rs, userID)
		case mRingkasan:
			ringkasan(rs)
		}
	}
	tampilan.Cls()
}

// pilihEntitas hanya menawarkan jenis data yang boleh diakses peran untuk aksi tersebut.
func pilihEntitas(judul, peran string, aksiPasien, aksiPaket, aksiHasil int) int {
	var daftar []tampilan.OpsiMenu

	if akses.Boleh(peran, aksiPasien) {
		daftar = append(daftar, tampilan.OpsiMenu{Label: "Data Pasien", Kode: entPasien})
	}
	if akses.Boleh(peran, aksiPaket) {
		daftar = append(daftar, tampilan.OpsiMenu{Label: "Data Paket", Kode: entPaket})
	}
	if akses.Boleh(peran, aksiHasil) {
		daftar = append(daftar, tampilan.OpsiMenu{Label: "Hasil Pemeriksaan", Kode: entHasil})
	}
	return tampilan.PilihMenu(judul, daftar, "Kembali")
}

func menuInputData(rs *model.Data, peran string) {
	switch pilihEntitas("Menu Input Data", peran, akses.PasienKelola, akses.PaketKelola, akses.HasilKelola) {
	case entPasien:
		pasien.Tambah(rs)
	case entPaket:
		paket.Tambah(rs)
	case entHasil:
		hasil.Tambah(rs)
	}
}

func menuUbahData(rs *model.Data, peran string) {
	switch pilihEntitas("Menu Ubah Data", peran, akses.PasienKelola, akses.PaketKelola, akses.HasilKelola) {
	case entPasien:
		pasien.Ubah(rs)
	case entPaket:
		paket.Ubah(rs)
	case entHasil:
		hasil.Ubah(rs)
	}
}

func deleteData(rs *model.Data, peran string) { //?Procedure untuk menghapus data
	switch pilihEntitas("Menu Hapus Data", peran, akses.PasienKelola, akses.PaketKelola, akses.HasilKelola) {
	case entPasien:
		pasien.Hapus(rs)
	case entPaket:
		paket.Hapus(rs)
	case entHasil:
		hasil.Hapus(rs)
	}
}

func menampilkanData(rs *model.Data, peran string) {
	switch pilihEntitas("Menu Tampilkan Data", peran, akses.PasienLihat, akses.PaketLihat, akses.HasilLihat) {
	case entPasien:
		pasien.TampilkanSemua(rs)
	case entPaket:
		paket.TampilkanSemua(rs)
	case entHasil:
		hasil.TampilkanSemua(rs)
	}
}

func menuCari(rs *model.Data, peran string) {
	switch pilihEntitas("Menu Cari Data", peran, akses.PasienLihat, akses.PaketLihat, akses.HasilLihat) {
	case entPasien:
		pasien.Cari(rs)
	case entPaket:
		paket.Cari(rs)
	case entHasil:
		hasil.Cari(rs)
	}
}

func sortingData(rs *model.Data, peran string) {
	switch pilihEntitas("Menu Urutkan Data", peran, akses.PasienLihat, akses.PaketLihat, -1) {
	case entPasien:
		pasien.Urutkan(rs)
	case entPaket:
		paket.Urutkan(rs)
	}
}

func menuProses(rs *model.Data, peran string) { //?Procedure alur status pasien sesuai peran
	var daftar []tampilan.OpsiMenu

	if akses.Boleh(peran, akses.PasienKelola) {
		daftar = append(daftar, tampilan.OpsiMenu{Label: "Batalkan Pendaftaran Pasien", Kode: kpBatal})
	}
	if akses.Boleh(peran, akses.PasienProses) {
		daftar = append(daftar,
			tampilan.OpsiMenu{Label: "Mulai Pemeriksaan", Kode: kpMulai},
			tampilan.OpsiMenu{Label: "Selesaikan Pemeriksaan (serahkan ke Dokter)", Kode: kpSelesai})
	}
	if akses.Boleh(peran, akses.PasienKesimpulan) {
		daftar = append(daftar, tampilan.OpsiMenu{Label: "Tulis Kesimpulan dan Tindak Lanjut", Kode: kpKesimpulan})
	}
	switch tampilan.PilihMenu("Proses Pasien", daftar, "Kembali") {
	case kpBatal:
		pasien.Batalkan(rs)
	case kpMulai:
		pasien.MulaiPemeriksaan(rs)
	case kpSelesai:
		pasien.SelesaikanPemeriksaan(rs)
	case kpKesimpulan:
		pasien.TulisKesimpulan(rs)
	}
}

func ringkasan(rs *model.Data) { //?Procedure ringkasan jumlah pasien per status dan estimasi pendapatan
	var perStatus [model.StatusBatal + 1]int
	var i, total int

	total = 0
	for i = 0; i < rs.NPasien; i++ {
		if rs.Pasien[i].Ada {
			perStatus[rs.Pasien[i].Status]++
			if rs.Pasien[i].Status != model.StatusBatal {
				total += rs.Pasien[i].Biaya
			}
		}
	}
	tampilan.Judul("Ringkasan")
	fmt.Printf("%-22s: %d\n", "Total pasien", rs.JumlahPasien())
	for i = model.StatusTerdaftar; i <= model.StatusBatal; i++ {
		fmt.Printf("  %-20s: %d\n", model.NamaStatus(i), perStatus[i])
	}
	fmt.Printf("%-22s: %d\n", "Total paket", rs.JumlahPaket())
	fmt.Printf("%-22s: %s\n", "Estimasi pendapatan", model.FormatRupiah(total))
	fmt.Println("(tidak termasuk kunjungan yang dibatalkan)")
}
