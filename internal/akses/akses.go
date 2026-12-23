// Package akses menyimpan peran pengguna dan aturan hak aksesnya di satu tempat.
package akses

const (
	Admin     string = "Admin"
	Petugas   string = "Petugas"
	Penunjang string = "Penunjang"
	Dokter    string = "Dokter"
)

// Aksi adalah daftar kemampuan yang dikontrol aksesnya.
const (
	PasienLihat int = iota
	PasienKelola
	PasienProses
	PasienKesimpulan
	PaketLihat
	PaketKelola
	HasilLihat
	HasilKelola
	AkunKelola
	Ringkasan
)

// Boleh mengecek apakah peran boleh melakukan aksi.
//
//	Admin     : kelola paket dan akun, lihat pasien dan hasil, ringkasan
//	Petugas   : kelola pasien, lihat paket dan hasil
//	Penunjang : kelola hasil, proses pemeriksaan, lihat pasien dan paket
//	Dokter    : tulis kesimpulan, lihat pasien, paket, dan hasil
func Boleh(peran string, aksi int) bool {
	switch aksi {
	case PasienLihat, PaketLihat, HasilLihat:
		return true
	case PasienKelola:
		return peran == Petugas
	case PasienProses, HasilKelola:
		return peran == Penunjang
	case PasienKesimpulan:
		return peran == Dokter
	case PaketKelola, AkunKelola, Ringkasan:
		return peran == Admin
	}
	return false
}
