// Package akun mengurus pendaftaran, login, dan pengelolaan akun pengguna.
package akun

import (
	"fmt"
	"strings"

	"github.com/umarmanggar/MCU/internal/akses"
	"github.com/umarmanggar/MCU/internal/model"
	"github.com/umarmanggar/MCU/internal/tampilan"
)

// Kode menu kelola akun.
const (
	kaTampil int = iota + 1
	kaTambah
	kaUbah
	kaHapus
	kaCari
)

func Daftar(rs *model.Data) { //?Procedure sign up: akun baru menunggu persetujuan Admin
	var baru model.Registrasi

	if rs.NPengguna >= model.NMAX {
		tampilan.Gagal("Data pengguna sudah penuh")
		return
	}
	tampilan.Judul("Data Registrasi")
	baru.Nama = tampilan.BacaTeks("Masukkan Nama Anda: ")
	baru.UserID = bacaUserID(rs)
	baru.Password = bacaPassword()
	baru.Aktif = false
	rs.Pengguna[rs.NPengguna] = baru
	rs.NPengguna++
	tampilan.Sukses("Registrasi selesai. Akun Anda menunggu persetujuan Admin sebelum dapat digunakan.")
}

func bacaUserID(rs *model.Data) string { //?Function membaca UserID yang belum dipakai
	var userID string
	var valid bool

	valid = false
	for !valid {
		userID = tampilan.BacaTeks("Masukkan UserID Anda: ")
		if strings.Contains(userID, " ") {
			tampilan.Gagal("UserID tidak boleh mengandung spasi")
		} else if rs.IndeksPengguna(userID) != -1 {
			tampilan.Gagal("UserID Tidak VALID (sudah dipakai)")
		} else {
			valid = true
		}
	}
	return userID
}

func bacaPassword() string { //?Function membaca password baru: minimal 6 karakter dan harus diketik dua kali
	var password string

	for {
		password = tampilan.BacaPassword("Buat Password Anda (min. 6 karakter): ")
		if len(password) < 6 {
			tampilan.Gagal("Password terlalu pendek")
		} else if tampilan.BacaPassword("Ulangi Password: ") == password {
			return password
		} else {
			tampilan.Gagal("Password tidak sama, coba lagi")
		}
	}
}

func pilihPeran() string { //?Function memilih peran akun
	fmt.Println("Peran: 1. Admin  2. Petugas  3. Penunjang  4. Dokter")
	switch tampilan.BacaRentang("Pilihan: ", 1, 4) {
	case 1:
		return akses.Admin
	case 2:
		return akses.Petugas
	case 3:
		return akses.Penunjang
	}
	return akses.Dokter
}

// Masuk memproses login dan mengembalikan indeks akun yang berhasil masuk, atau -1 jika tidak jadi masuk.
func Masuk(rs *model.Data) int { //?Procedure untuk menampilkan login
	var daftar []tampilan.OpsiMenu
	var userID string
	var idx int

	userID = tampilan.BacaBaris("Masukkan UserID Anda: ")
	idx = rs.IndeksPengguna(userID)
	if idx == -1 {
		tampilan.Cls()
		daftar = []tampilan.OpsiMenu{
			{Label: "📝 Registrasi", Kode: 1},
			{Label: "🏠 Login", Kode: 2},
		}
		switch tampilan.PilihMenuInfo("Akun Tidak Ditemukan", "UserID \""+userID+"\" belum terdaftar", daftar, "❌ Keluar") {
		case 1:
			Daftar(rs)
		case 2:
			return Masuk(rs)
		default:
			tampilan.Keluar()
		}
		return -1
	}
	if !rs.Pengguna[idx].Aktif {
		fmt.Println("\x1b[31mAkun belum aktif. Hubungi Admin untuk persetujuan.\x1b[0m")
		return -1
	}
	if !passwordBenar(rs.Pengguna[idx].Password) {
		fmt.Println("\x1b[31mPassword salah 3 kali, kembali ke menu awal\x1b[0m")
		tampilan.Jeda(1)
		return -1
	}
	return idx
}

func passwordBenar(passwordAsli string) bool { //?Function meminta password maksimal 3 kali percobaan
	var input string
	var percobaan int

	for percobaan = 0; percobaan < 3; percobaan++ {
		input = tampilan.BacaPassword("Masukkan Password: ")
		tampilan.Jeda(1)
		if input == passwordAsli {
			return true
		}
		tampilan.Gagal("Password salah")
	}
	return false
}

// Kelola adalah menu kelola akun (khusus Admin). userSaya mencegah Admin mengubah atau menghapus akunnya sendiri.
func Kelola(rs *model.Data, userSaya string) { //?Procedure menu kelola akun
	var daftar []tampilan.OpsiMenu
	var pilihan int

	daftar = []tampilan.OpsiMenu{
		{Label: "Tampilkan Semua Akun", Kode: kaTampil},
		{Label: "Tambah Akun", Kode: kaTambah},
		{Label: "Ubah Akun (peran, aktif/nonaktif, password)", Kode: kaUbah},
		{Label: "Hapus Akun", Kode: kaHapus},
		{Label: "Cari Akun", Kode: kaCari},
	}
	pilihan = -1
	for pilihan != 0 {
		pilihan = tampilan.PilihMenu("Kelola Akun", daftar, "Kembali")
		switch pilihan {
		case kaTampil:
			tampilkanSemua(rs)
		case kaTambah:
			tambah(rs)
		case kaUbah:
			ubah(rs, userSaya)
		case kaHapus:
			hapus(rs, userSaya)
		case kaCari:
			cari(rs)
		}
	}
}

func tambah(rs *model.Data) { //?Procedure Admin menambah akun langsung aktif
	var baru model.Registrasi

	if rs.NPengguna >= model.NMAX {
		tampilan.Gagal("Data pengguna sudah penuh")
		return
	}
	baru.Nama = tampilan.BacaTeks("Nama: ")
	baru.UserID = bacaUserID(rs)
	baru.Password = bacaPassword()
	baru.Peran = pilihPeran()
	baru.Aktif = true
	rs.Pengguna[rs.NPengguna] = baru
	rs.NPengguna++
	tampilan.Sukses("Akun berhasil ditambahkan")
}

func cetak(no int, akun model.Registrasi) {
	var peran, status string

	peran = akun.Peran
	status = "Aktif"
	if peran == "" {
		peran = "(belum ditentukan)"
	}
	if !akun.Aktif {
		status = "Menunggu persetujuan"
	}
	fmt.Printf("%-4d %-20s %-14s %-18s %s\n", no, tampilan.Potong(akun.Nama, 20), tampilan.Potong(akun.UserID, 14), peran, status)
}

func tampilkanSemua(rs *model.Data) { //?Procedure menampilkan seluruh akun
	var i int

	fmt.Println("Daftar Semua Akun:")
	fmt.Printf("%-4s %-20s %-14s %-18s %s\n", "No", "Nama", "UserID", "Peran", "Status")
	tampilan.GarisTabel(76)
	for i = 0; i < rs.NPengguna; i++ {
		cetak(i+1, rs.Pengguna[i])
	}
}

func ubah(rs *model.Data, userSaya string) { //?Procedure mengubah akun
	var daftar []tampilan.OpsiMenu
	var idx, pilihan int

	idx = rs.IndeksPengguna(tampilan.BacaTeks("UserID akun yang ingin diubah: "))
	if idx == -1 {
		tampilan.Gagal("Akun tidak ditemukan")
		return
	}
	daftar = []tampilan.OpsiMenu{
		{Label: "Tetapkan peran (sekaligus mengaktifkan akun)", Kode: 1},
		{Label: "Aktifkan / nonaktifkan akun", Kode: 2},
		{Label: "Reset password", Kode: 3},
	}
	pilihan = tampilan.PilihMenu("Ubah Akun "+rs.Pengguna[idx].UserID, daftar, "Batal")
	if (pilihan == 1 || pilihan == 2) && rs.Pengguna[idx].UserID == userSaya {
		tampilan.Gagal("Peran dan status akun sendiri tidak dapat diubah")
		return
	}
	switch pilihan {
	case 1:
		rs.Pengguna[idx].Peran = pilihPeran()
		rs.Pengguna[idx].Aktif = true
		tampilan.Sukses("Peran ditetapkan dan akun aktif")
	case 2:
		if rs.Pengguna[idx].Aktif {
			rs.Pengguna[idx].Aktif = false
			tampilan.Sukses("Akun dinonaktifkan")
		} else if rs.Pengguna[idx].Peran == "" {
			tampilan.Gagal("Tetapkan peran terlebih dahulu")
		} else {
			rs.Pengguna[idx].Aktif = true
			tampilan.Sukses("Akun diaktifkan")
		}
	case 3:
		rs.Pengguna[idx].Password = bacaPassword()
		tampilan.Sukses("Password berhasil diubah")
	}
}

func hapus(rs *model.Data, userSaya string) { //?Procedure menghapus akun dengan menggeser data
	var idx, i int

	idx = rs.IndeksPengguna(tampilan.BacaTeks("UserID akun yang ingin dihapus: "))
	if idx == -1 {
		tampilan.Gagal("Akun tidak ditemukan")
	} else if rs.Pengguna[idx].UserID == userSaya {
		tampilan.Gagal("Akun yang sedang dipakai tidak dapat dihapus")
	} else if tampilan.Konfirmasi("Yakin hapus akun " + rs.Pengguna[idx].UserID + "?") {
		for i = idx; i < rs.NPengguna-1; i++ {
			rs.Pengguna[i] = rs.Pengguna[i+1]
		}
		rs.Pengguna[rs.NPengguna-1] = model.Registrasi{}
		rs.NPengguna--
		tampilan.Sukses("Akun berhasil dihapus")
	}
}

func cari(rs *model.Data) { //?Procedure Sequential Search akun berdasarkan nama atau UserID
	var kata string
	var i, jumlah int

	kata = strings.ToLower(tampilan.BacaTeks("Kata kunci (nama / UserID): "))
	jumlah = 0
	for i = 0; i < rs.NPengguna; i++ {
		if strings.Contains(strings.ToLower(rs.Pengguna[i].Nama), kata) || strings.Contains(strings.ToLower(rs.Pengguna[i].UserID), kata) {
			cetak(i+1, rs.Pengguna[i])
			jumlah++
		}
	}
	if jumlah == 0 {
		tampilan.Gagal("Akun tidak ditemukan")
	}
}
