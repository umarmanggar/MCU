package model

import "fmt"

// Pencarian, penghitungan, dan slot kosong pada Data.
// Indeks -1 berarti tidak ditemukan / penuh.

func (d *Data) IndeksPengguna(userID string) int { //?Function Sequential Search UserID
	var i int

	for i = 0; i < d.NPengguna; i++ {
		if d.Pengguna[i].UserID == userID {
			return i
		}
	}
	return -1
}

func (d *Data) IndeksPasien(id int) int { //?Function Sequential Search pasien berdasarkan ID
	var i int

	for i = 0; i < d.NPasien; i++ {
		if d.Pasien[i].Ada && d.Pasien[i].ID == id {
			return i
		}
	}
	return -1
}

func (d *Data) SlotPasien() int { //?Function mencari slot kosong pertama
	var i int

	for i = 0; i < NMAX; i++ {
		if !d.Pasien[i].Ada {
			return i
		}
	}
	return -1
}

func (d *Data) JumlahPasien() int {
	var i, jumlah int

	jumlah = 0
	for i = 0; i < d.NPasien; i++ {
		if d.Pasien[i].Ada {
			jumlah++
		}
	}
	return jumlah
}

func (d *Data) IndeksPaket(id int) int { //?Function Sequential Search paket berdasarkan ID
	var i int

	for i = 0; i < d.NPaket; i++ {
		if d.Paket[i].Ada && d.Paket[i].ID == id {
			return i
		}
	}
	return -1
}

func (d *Data) SlotPaket() int { //?Function mencari slot kosong pertama
	var i int

	for i = 0; i < NMAX; i++ {
		if !d.Paket[i].Ada {
			return i
		}
	}
	return -1
}

func (d *Data) JumlahPaket() int {
	var i, jumlah int

	jumlah = 0
	for i = 0; i < d.NPaket; i++ {
		if d.Paket[i].Ada {
			jumlah++
		}
	}
	return jumlah
}

func (d *Data) IndeksHasil(id int) int { //?Function Sequential Search hasil berdasarkan ID
	var i int

	for i = 0; i < d.NHasil; i++ {
		if d.Hasil[i].Ada && d.Hasil[i].ID == id {
			return i
		}
	}
	return -1
}

func (d *Data) SlotHasil() int { //?Function mencari slot kosong pertama
	var i int

	for i = 0; i < NMAX; i++ {
		if !d.Hasil[i].Ada {
			return i
		}
	}
	return -1
}

func (d *Data) JumlahHasilPasien(idPasien int) int {
	var i, jumlah int

	jumlah = 0
	for i = 0; i < d.NHasil; i++ {
		if d.Hasil[i].Ada && d.Hasil[i].IDPasien == idPasien {
			jumlah++
		}
	}
	return jumlah
}

// BolehPindahStatus adalah aturan perpindahan status alur kunjungan.
func BolehPindahStatus(dari, ke int) bool {
	switch dari {
	case StatusTerdaftar:
		return ke == StatusPemeriksaan || ke == StatusBatal
	case StatusPemeriksaan:
		return ke == StatusMenungguDokter || ke == StatusBatal
	case StatusMenungguDokter:
		return ke == StatusSelesai
	}
	return false
}

// UbahStatus mengubah status jika perpindahannya sah dan melaporkan hasilnya ke layar.
func (p *Pasien) UbahStatus(ke int) bool {
	if !BolehPindahStatus(p.Status, ke) {
		fmt.Println("\x1b[31mPerubahan status tidak diizinkan: " + NamaStatus(p.Status) + " -> " + NamaStatus(ke) + "\x1b[0m")
		return false
	}
	p.Status = ke
	fmt.Println("\x1b[32mStatus pasien sekarang: " + NamaStatus(ke) + "\x1b[0m")
	return true
}

// Terkunci true jika kunjungan sudah selesai atau dibatalkan sehingga datanya tidak boleh diubah.
func (p Pasien) Terkunci() bool {
	return p.Status >= StatusSelesai
}
