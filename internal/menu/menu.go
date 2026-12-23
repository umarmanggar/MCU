// Package menu merangkai seluruh fitur menjadi alur aplikasi: menu awal, login, dan menu utama per peran.
package menu

import (
	"github.com/umarmanggar/MCU/internal/akun"
	"github.com/umarmanggar/MCU/internal/model"
	"github.com/umarmanggar/MCU/internal/tampilan"
)

// Kode menu awal dan menu setelah login.
const (
	awalSignUp int = iota + 1
	awalSignIn
)

const (
	loginMenuUtama int = iota + 1
	loginLogout
)

// Awal adalah menu pertama: sign up, sign in, atau keluar.
func Awal(rs *model.Data) { //?Procedure menu awal: sign up, sign in, exit
	var daftar []tampilan.OpsiMenu
	var idx int

	daftar = []tampilan.OpsiMenu{
		{Label: "📌 Sign Up", Kode: awalSignUp},
		{Label: "📌 Sign In", Kode: awalSignIn},
	}
	for {
		switch tampilan.PilihMenu("Selamat Datang", daftar, "❌ Exit") {
		case awalSignUp:
			akun.Daftar(rs)
		case awalSignIn:
			idx = akun.Masuk(rs)
			if idx != -1 {
				menuLogin(rs, idx)
			}
		default:
			tampilan.Keluar()
		}
	}
}

func menuLogin(rs *model.Data, idx int) { //?Procedure untuk menu setelah berhasil login
	var daftar []tampilan.OpsiMenu
	var info string

	daftar = []tampilan.OpsiMenu{
		{Label: "💻 Menu Utama", Kode: loginMenuUtama},
		{Label: "🔐 Logout", Kode: loginLogout},
	}
	info = "Masuk sebagai: " + rs.Pengguna[idx].Nama + " (" + rs.Pengguna[idx].Peran + ")"
	tampilan.Cls()
	switch tampilan.PilihMenuInfo("Login Berhasil", info, daftar, "❌ Keluar") {
	case loginMenuUtama:
		tampilan.Loading()
		Utama(rs, idx)
	case loginLogout:
		tampilan.Cls()
	default:
		tampilan.Keluar()
	}
}
