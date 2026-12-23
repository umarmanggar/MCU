package model

import "testing"

func TestBolehPindahStatus(t *testing.T) {
	tests := []struct {
		dari, ke int
		boleh    bool
	}{
		{StatusTerdaftar, StatusPemeriksaan, true},
		{StatusTerdaftar, StatusBatal, true},
		{StatusTerdaftar, StatusSelesai, false},
		{StatusPemeriksaan, StatusMenungguDokter, true},
		{StatusPemeriksaan, StatusSelesai, false},
		{StatusMenungguDokter, StatusSelesai, true},
		{StatusMenungguDokter, StatusBatal, false},
		{StatusSelesai, StatusPemeriksaan, false},
		{StatusBatal, StatusTerdaftar, false},
	}
	for _, tt := range tests {
		if got := BolehPindahStatus(tt.dari, tt.ke); got != tt.boleh {
			t.Errorf("BolehPindahStatus(%s, %s) = %v, want %v", NamaStatus(tt.dari), NamaStatus(tt.ke), got, tt.boleh)
		}
	}
}

func TestUbahStatusMenolakLompatan(t *testing.T) {
	p := Pasien{Status: StatusTerdaftar}
	if p.UbahStatus(StatusSelesai) {
		t.Fatal("status tidak boleh loncat dari Terdaftar ke Selesai")
	}
	if p.Status != StatusTerdaftar {
		t.Fatalf("status berubah menjadi %s padahal ditolak", NamaStatus(p.Status))
	}
	if !p.UbahStatus(StatusPemeriksaan) || p.Status != StatusPemeriksaan {
		t.Fatal("perpindahan sah ditolak")
	}
}

func TestTerkunci(t *testing.T) {
	for status, want := range map[int]bool{
		StatusTerdaftar: false, StatusPemeriksaan: false, StatusMenungguDokter: false,
		StatusSelesai: true, StatusBatal: true,
	} {
		if got := (Pasien{Status: status}).Terkunci(); got != want {
			t.Errorf("Terkunci(%s) = %v, want %v", NamaStatus(status), got, want)
		}
	}
}

func TestTanggalValid(t *testing.T) {
	tests := []struct {
		t     Tanggal
		valid bool
	}{
		{Tanggal{23, 12, 2026}, true},
		{Tanggal{29, 2, 2024}, true},  // tahun kabisat
		{Tanggal{29, 2, 2026}, false}, // bukan kabisat
		{Tanggal{29, 2, 1900}, false}, // 1900 bukan kabisat
		{Tanggal{31, 4, 2026}, false},
		{Tanggal{1, 13, 2026}, false},
		{Tanggal{0, 1, 2026}, false},
	}
	for _, tt := range tests {
		if got := TanggalValid(tt.t); got != tt.valid {
			t.Errorf("TanggalValid(%+v) = %v, want %v", tt.t, got, tt.valid)
		}
	}
}

func TestFormatRupiah(t *testing.T) {
	for n, want := range map[int]string{0: "Rp 0", 999: "Rp 999", 1000: "Rp 1.000", 350000: "Rp 350.000", 2500000: "Rp 2.500.000"} {
		if got := FormatRupiah(n); got != want {
			t.Errorf("FormatRupiah(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestPencarianDanSlot(t *testing.T) {
	d := NewData()
	d.Pasien[0] = Pasien{ID: 7, Ada: true}
	d.Pasien[1] = Pasien{ID: 8, Ada: false} // sudah dihapus
	d.Pasien[2] = Pasien{ID: 9, Ada: true}
	d.NPasien = 3

	if d.IndeksPasien(9) != 2 {
		t.Error("pasien 9 seharusnya di indeks 2")
	}
	if d.IndeksPasien(8) != -1 {
		t.Error("pasien yang dihapus tidak boleh ditemukan")
	}
	if d.JumlahPasien() != 2 {
		t.Errorf("JumlahPasien = %d, want 2", d.JumlahPasien())
	}
	if d.SlotPasien() != 1 {
		t.Errorf("SlotPasien = %d, want 1 (slot bekas hapus dipakai ulang)", d.SlotPasien())
	}
}
