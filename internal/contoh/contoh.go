// Package contoh mengisi data contoh agar semua peran langsung bisa dicoba.
// Untuk mematikannya cukup hapus pemanggilan contoh.Isi di cmd/mcu/main.go.
package contoh

import (
	"github.com/umarmanggar/MCU/internal/akses"
	"github.com/umarmanggar/MCU/internal/model"
)

func akun(rs *model.Data, nama, userID, password, peran string) {
	rs.Pengguna[rs.NPengguna] = model.Registrasi{Nama: nama, UserID: userID, Password: password, Peran: peran, Aktif: true}
	rs.NPengguna++
}

func paket(rs *model.Data, nama, deskripsi string, biaya int) {
	rs.Paket[rs.NPaket] = model.PaketMCU{ID: rs.IDBerikutPaket, Nama: nama, Deskripsi: deskripsi, Biaya: biaya, Ada: true}
	rs.IDBerikutPaket++
	rs.NPaket++
}

// pasien mengembalikan ID pasien yang dibuat. idxPaket adalah indeks paket contoh (mulai 0).
func pasien(rs *model.Data, nama string, umur, idxPaket int, penjamin string, waktu model.Tanggal, status int) int {
	rs.Pasien[rs.NPasien] = model.Pasien{
		ID: rs.IDBerikutPasien, Nama: nama, Umur: umur, Waktu: waktu,
		Paket: rs.Paket[idxPaket].Nama, Penjamin: penjamin, Biaya: rs.Paket[idxPaket].Biaya,
		Status: status, Ada: true,
	}
	rs.IDBerikutPasien++
	rs.NPasien++
	return rs.Pasien[rs.NPasien-1].ID
}

func hasil(rs *model.Data, idPasien int, jenis, pemeriksaan, isi string) {
	rs.Hasil[rs.NHasil] = model.HasilPeriksa{ID: rs.IDBerikutHasil, IDPasien: idPasien, Jenis: jenis, Pemeriksaan: pemeriksaan, Hasil: isi, Ada: true}
	rs.IDBerikutHasil++
	rs.NHasil++
}

// Isi mengisi akun, paket, pasien, dan hasil contoh.
func Isi(rs *model.Data) { //?Procedure mengisi data contoh
	var id int

	akun(rs, "Administrator", "admin", "admin123", akses.Admin)
	akun(rs, "Petugas Pendaftaran", "petugas", "petugas123", akses.Petugas)
	akun(rs, "Petugas Penunjang", "penunjang", "penunjang123", akses.Penunjang)
	akun(rs, "dr. Dokter MCU", "dokter", "dokter123", akses.Dokter)

	paket(rs, "Basic", "Pemeriksaan fisik, tinggi/berat badan, tekanan darah, darah rutin, gula darah", 350000)
	paket(rs, "Standar", "Semua isi Basic + kolesterol, asam urat, fungsi hati dan ginjal, urine lengkap, rontgen dada, EKG", 900000)
	paket(rs, "Eksekutif", "Semua isi Standar + USG perut, treadmill, tes mata dan THT, konsultasi dokter spesialis", 2500000)

	id = pasien(rs, "Ani Lestari", 28, 0, "Pribadi", model.Tanggal{Tanggal: 20, Bulan: 12, Tahun: 2026}, model.StatusSelesai)
	rs.Pasien[rs.NPasien-1].Kesimpulan = "Kondisi sehat. Pertahankan pola hidup sehat."
	rs.Pasien[rs.NPasien-1].TindakLanjut = model.TindakPulang
	hasil(rs, id, model.JenisLab, "Darah rutin", "Hb 13,5 g/dL, leukosit 7.000/uL (normal)")
	hasil(rs, id, model.JenisLab, "Gula darah puasa", "92 mg/dL (normal)")

	id = pasien(rs, "Budi Santoso", 41, 1, "Perusahaan", model.Tanggal{Tanggal: 22, Bulan: 12, Tahun: 2026}, model.StatusMenungguDokter)
	hasil(rs, id, model.JenisLab, "Kolesterol total", "245 mg/dL (tinggi)")
	hasil(rs, id, model.JenisLab, "Asam urat", "6,1 mg/dL (normal)")
	hasil(rs, id, model.JenisRadiologi, "Rontgen dada", "Tidak tampak kelainan")

	id = pasien(rs, "Dedi Pratama", 35, 0, "Pribadi", model.Tanggal{Tanggal: 23, Bulan: 12, Tahun: 2026}, model.StatusPemeriksaan)
	hasil(rs, id, model.JenisLab, "Darah rutin", "Hb 15,1 g/dL (normal)")

	pasien(rs, "Citra Dewi", 52, 2, "Asuransi", model.Tanggal{Tanggal: 23, Bulan: 12, Tahun: 2026}, model.StatusTerdaftar)
}
