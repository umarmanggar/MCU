package akses

import "testing"

func TestBoleh(t *testing.T) {
	semuaAksi := []int{PasienLihat, PasienKelola, PasienProses, PasienKesimpulan, PaketLihat,
		PaketKelola, HasilLihat, HasilKelola, AkunKelola, Ringkasan}

	// matriks hak akses; setiap peran hanya boleh aksi yang terdaftar
	boleh := map[string][]int{
		Admin:     {PasienLihat, PaketLihat, PaketKelola, HasilLihat, AkunKelola, Ringkasan},
		Petugas:   {PasienLihat, PasienKelola, PaketLihat, HasilLihat},
		Penunjang: {PasienLihat, PasienProses, PaketLihat, HasilLihat, HasilKelola},
		Dokter:    {PasienLihat, PasienKesimpulan, PaketLihat, HasilLihat},
	}
	for peran, daftar := range boleh {
		izin := map[int]bool{}
		for _, a := range daftar {
			izin[a] = true
		}
		for _, aksi := range semuaAksi {
			if got := Boleh(peran, aksi); got != izin[aksi] {
				t.Errorf("Boleh(%s, aksi %d) = %v, want %v", peran, aksi, got, izin[aksi])
			}
		}
	}
}

func TestPeranTidakDikenalDitolak(t *testing.T) {
	if Boleh("Tamu", PaketKelola) || Boleh("", AkunKelola) {
		t.Error("peran tidak dikenal tidak boleh punya akses kelola")
	}
	if Boleh(Admin, -1) {
		t.Error("aksi tidak dikenal harus ditolak")
	}
}
