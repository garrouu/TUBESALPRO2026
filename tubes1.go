package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const NMAX int = 100
const consoleWidth int = 120 

type Warga struct {
	ID         int
	Nama       string
	Usia       int
	Desa       string
	Keahlian   string
	Pengalaman int
	Rating     float64
}

type TabData [NMAX]Warga

var idCounter int = 1

func cls() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func bacaInt(tanya string) int {
	var angka int
	for {
		fmt.Print(tanya)
		_, err := fmt.Scan(&angka)
		if err == nil {
			return angka
		}
		var buang string
		fmt.Scan(&buang)
		fmt.Println("				Input harus berupa angka. Coba lagi.")
	}
}

func bacaFloat(tanya string) float64 {
	var angka float64

	for {
		fmt.Print(tanya)

		_, err := fmt.Scan(&angka)

		if err == nil {
			if angka >= 1.0 && angka <= 5.0 {
				return angka
			}
			fmt.Println("				Rating harus antara 1.0 sampai 5.0. Coba lagi.")
		} else {
			fmt.Println("				Input harus berupa angka. Coba lagi.")
			fmt.Scanln()
		}
	}
}

func bacaKata(tanya string) string {
	var teks string
	fmt.Print(tanya)
	fmt.Scan(&teks)
	return teks
}

func jeda() {
	fmt.Println()
	fmt.Print("			Tekan Enter untuk kembali...")
	fmt.Scanln()
	fmt.Scanln()
}

func pad(lebarKotak int) string {
	sisa := (consoleWidth - lebarKotak) / 2
	if sisa < 0 {
		sisa = 0
	}
	return strings.Repeat(" ", sisa)
}

const lebarTabel int = 99

func header() {
	p := pad(lebarTabel)
	fmt.Printf("%s			┌─────────────────────────────────────────────────────────────────────────────────────────────────┐\n", p)
	fmt.Printf("%s			│                                                                                                 │\n", p)
	fmt.Printf("%s			│                                🗂️  DATA KEAHLIAN WARGA  🗃️                                      │\n", p)
	fmt.Printf("%s			│                           📋 Rekam Jejak Reputasi Pekerja Desa                                  │\n", p)
	fmt.Printf("%s			│                                                                                                 │\n", p)
	fmt.Printf("%s			└─────────────────────────────────────────────────────────────────────────────────────────────────┘\n", p)
}

func outputTabel(A TabData, n int, status *string) {
	cls()
	fmt.Println()
	header()
	fmt.Println()

	p := pad(lebarTabel)

	if n != 0 {
		fmt.Printf("%s			┌────┬──────────────────────┬───────┬──────────────────┬───────────────────┬────────────┬────────┐\n", p)
		fmt.Printf("%s			│ %-3s│ %-21s│ %-6s│ %-17s│ %-18s│ %-11s│ %-7s│\n", p,
						"No", "Nama", "Usia", "Desa", "Keahlian", "Pengalaman", "Rating")
		fmt.Printf("%s			├────┼──────────────────────┼───────┼──────────────────┼───────────────────┼────────────┼────────┤\n", p)
		cetakIsiTabel(A, n)
		fmt.Printf("%s			└────┴──────────────────────┴───────┴──────────────────┴───────────────────┴────────────┴────────┘\n", p)
	} else {
		fmt.Printf("%s			┌─────────────────────────────────────────────────────────────────────────────────────────────────┐\n", p)
		fmt.Printf("%s			│                               ⌕  Belum ada data warga                                           │\n", p)
		fmt.Printf("%s			└─────────────────────────────────────────────────────────────────────────────────────────────────┘\n", p)
	}

	fmt.Println()
	if *status != "" {
		fmt.Printf("%s%s\n", p, *status)
		*status = ""
	} else {
		fmt.Println()
	}
}

func cetakIsiTabel(A TabData, n int) {
	p := pad(lebarTabel)
	var i int
	for i = 0; i < n; i++ {
		fmt.Printf("%s			│ %-3d│ %-21s│ %-6d│ %-17s│ %-18s│ %-10d │ %-6.1f │\n", p,
			i+1, A[i].Nama, A[i].Usia, A[i].Desa, A[i].Keahlian, A[i].Pengalaman, A[i].Rating)
	}
}

func cetakHeaderHasilCari() {
	p := pad(lebarTabel)
	fmt.Printf("%s			┌────┬──────────────────────┬───────┬──────────────────┬───────────────────┬────────────┬────────┐\n", p)
	fmt.Printf("%s			│ %-3s│ %-21s│ %-6s│ %-17s│ %-18s│ %-11s│ %-7s│\n", p,
					"No", "Nama", "Usia", "Desa", "Keahlian", "Pengalaman", "Rating")
	fmt.Printf("%s			├────┼──────────────────────┼───────┼──────────────────┼───────────────────┼────────────┼────────┤\n", p)
}

func cetakBarisWarga(no int, w Warga) {
	p := pad(lebarTabel)
	fmt.Printf("%s			│ %-3d│ %-21s│ %-6d│ %-17s│ %-18s│ %-10d │ %-6.1f │\n", p,
		no, w.Nama, w.Usia, w.Desa, w.Keahlian, w.Pengalaman, w.Rating)
}

func cetakGarisBawahTabel() {
	p := pad(lebarTabel)
	fmt.Printf("%s			└────┴──────────────────────┴───────┴──────────────────┴───────────────────┴────────────┴────────┘\n", p)
}

const lebarAwal int = 65

func halamanAwal() {
	cls()
	fmt.Println()
	fmt.Println()
	fmt.Println()

	p := pad(lebarAwal)

	fmt.Printf("%s			┌───────────────────────────────────────────────────────────────┐\n", p)
	fmt.Printf("%s			│                                                               │\n", p)
	fmt.Printf("%s			│              💡 Selamat Datang di SkillHub 🛠️      	        │\n", p)
	fmt.Printf("%s			│                                                               │\n", p)
	fmt.Printf("%s			│          📋 Sistem Pendataan Keahlian, Pengalaman             │\n", p)
	fmt.Printf("%s			│                   & Reputasi Pekerja Desa		        │\n", p)
	fmt.Printf("%s			│                                                               │\n", p)
	fmt.Printf("%s			│           ✨ Keahlian Terdata, Kesempatan Terbuka.            │\n", p)
	fmt.Printf("%s			│                                                               │\n", p)
	fmt.Printf("%s			└───────────────────────────────────────────────────────────────┘\n", p)
	fmt.Println()
	fmt.Printf("%s			  [1] ▶  Masuk ke Menu Utama\n", p)
	fmt.Printf("%s			  [0] ✖  Keluar dari Program\n", p)
	fmt.Println()
	fmt.Printf("%s			  ╰┈➤  ", p)
}

func menuUtama(pilihan *int, A TabData, n int, status *string) {
	outputTabel(A, n, status)
	p := pad(lebarTabel)
	fmt.Printf("%s			[1]  ➕  Tambah Data Warga\n", p)
	fmt.Printf("%s			[2]  🔎  Cari Warga\n", p)
	fmt.Printf("%s			[3]  📶  Urutkan Data\n", p)
	fmt.Printf("%s			[4]  📝  Edit Data Warga\n", p)
	fmt.Printf("%s			[5]  🗑️  Hapus Data Warga\n", p)
	fmt.Printf("%s			[6]  📊  Laporan Rekapitulasi\n", p)
	fmt.Printf("%s			[0]  ⬅️   Kembali ke Halaman Awal\n", p)
	fmt.Println()
	fmt.Printf("%s			╰┈➤  ", p)
	fmt.Scan(pilihan)
}

//menambahkan data
func tambahWarga(A *TabData, n *int, status *string) {
	var lanjut bool = true

	for lanjut {
		outputTabel(*A, *n, status)
		p := pad(lebarTabel)
		fmt.Printf("%s			Ketik nama warga, atau 0 untuk kembali.\n", p)
		fmt.Println()
		fmt.Printf("%s			Nama            : ", p)

		var nama string
		fmt.Scan(&nama)

		if nama == "0" {
			lanjut = false
		} else {
			var w Warga
			w.ID = idCounter
			w.Nama = nama
			w.Usia = bacaInt(p + "			Usia            : ")
			w.Desa = bacaKata(p + "			Desa/Kelurahan  : ")
			w.Keahlian = bacaKata(p + "			Keahlian        : ")
			w.Pengalaman = bacaInt(p + "			Pengalaman (th) : ")
			w.Rating = bacaFloat(p + "			Rating (1.0-5.0): ")

			A[*n] = w
			*n++
			idCounter++

			*status = "			✅ Data warga berhasil ditambahkan."
		}
	}
}

//mencari data
func menuCari(A TabData, n int, status *string) {
	var pilihan int
	var lanjut bool = true

	for lanjut {
		outputTabel(A, n, status)
		p := pad(lebarTabel)
		fmt.Printf("%s			[1]  🔡  Cari Berdasarkan Nama \n", p)
		fmt.Printf("%s			[2]  🔑  Cari Berdasarkan Keahlian \n", p)
		fmt.Printf("%s			[0]  ⬅️   Kembali\n", p)
		fmt.Println()
		fmt.Printf("%s			╰┈➤  ", p)
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			sequentialSearchNama(A, n, status)
		case 2:
			binarySearchKeahlian(A, n, status)
		case 0:
			lanjut = false
		default:
			*status = "			⚠️  Pilihan tidak valid."
		}
	}
}

//mencari nama
func sequentialSearchNama(A TabData, n int, status *string) {
	outputTabel(A, n, status)
	p := pad(lebarTabel)
	fmt.Printf("%s			Kata kunci nama (0 untuk kembali): ", p)

	var keyword string
	fmt.Scan(&keyword)

	if keyword == "0" {
		return
	}

	keyword = strings.ToLower(keyword)

	cls()
	fmt.Println()
	header()
	fmt.Println()
	cetakHeaderHasilCari()

	var ditemukan bool = false
	var nHasil int = 0
	var i int

	for i = 0; i < n; i++ {
		if strings.Contains(strings.ToLower(A[i].Nama), keyword) {
			nHasil++
			cetakBarisWarga(nHasil, A[i])
			ditemukan = true
		}
	}

	cetakGarisBawahTabel()
	fmt.Println()

	if ditemukan {
		fmt.Printf("%s			Ditemukan %d data.\n", p, nHasil)
	} else {
		fmt.Printf("%s			⚠️  Warga dengan nama '%s' tidak ditemukan.\n", p, keyword)
	}

	fmt.Println()
	fmt.Printf("%s			Tekan Enter untuk kembali...", p)
	fmt.Scanln()
	fmt.Scanln()
}

//mencari berdasarkan keahlian (data)
func binarySearchKeahlian(A TabData, n int, status *string) {
	outputTabel(A, n, status)
	p := pad(lebarTabel)
	fmt.Printf("%s			Keahlian yang dicari (0 untuk kembali): ", p)

	var keyword string
	fmt.Scan(&keyword)

	if keyword ==	"0" {
		return
	}

	keyword = strings.ToLower(keyword)

	var salin TabData
	var i int
	for i = 0; i < n; i++ {
		salin[i] = A[i]
	}

	var j, minIdx int
	for i = 0; i < n-1; i++ {
		minIdx = i
		for j = i + 1; j < n; j++ {
			if strings.ToLower(salin[j].Keahlian) < strings.ToLower(salin[minIdx].Keahlian) {
				minIdx = j
			}
		}
		salin[i], salin[minIdx] = salin[minIdx], salin[i]
	}

	var kiri int = 0
	var kanan int = n - 1
	var tengah int
	var idxTengah int = -1

	for kiri <= kanan {
		tengah = (kiri + kanan) / 2
		keahlianTengah := strings.ToLower(salin[tengah].Keahlian)

		if keahlianTengah == keyword {
			idxTengah = tengah
			break
		} else if keahlianTengah < keyword {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	cls()
	fmt.Println()
	header()
	fmt.Println()

	if idxTengah == -1 {
		fmt.Printf("%			s⚠️  Keahlian '%s' tidak ditemukan.\n", p, keyword)
	} else {
		cetakHeaderHasilCari()

		var nHasil int = 0
		var k int
		for k = idxTengah - 1; k >= 0 && strings.ToLower(salin[k].Keahlian) == keyword; k-- {
			nHasil++
			cetakBarisWarga(nHasil, salin[k])
		}
		nHasil++
		cetakBarisWarga(nHasil, salin[idxTengah])
		for k = idxTengah + 1; k < n && strings.ToLower(salin[k].Keahlian) == keyword; k++ {
			nHasil++
			cetakBarisWarga(nHasil, salin[k])
		}

		cetakGarisBawahTabel()
		fmt.Println()
		fmt.Printf("%s			Ditemukan %d data dengan keahlian '%s'.\n", p, nHasil, keyword)
	}

	fmt.Println()
	fmt.Printf("%s			Tekan Enter untuk kembali...", p)
	fmt.Scanln()
	fmt.Scanln()
}

//fungsi sorting
func menuUrutkan(A *TabData, n int, status *string) {
	var pilihan int
	var lanjut bool = true

	for lanjut {
		outputTabel(*A, n, status)
		p := pad(lebarTabel)
		fmt.Printf("%s			[1]  ⬆️   Urutkan Rating Tertinggi \n", p)
		fmt.Printf("%s			[2]  ⬇️   Urutkan Pengalaman Terlama \n", p)
		fmt.Printf("%s			[0]  ⬅️   Kembali\n", p)
		fmt.Println()
		fmt.Printf("%s			╰┈➤  ", p)
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			selectionSortRating(A, n, status)
		case 2:
			insertionSortPengalaman(A, n, status)
		case 0:
			lanjut = false
		default:
			*status = "			⚠️  Pilihan tidak valid."
		}
	}
}

func selectionSortRating(A *TabData, n int, status *string) {
	var i, j, maxIdx int

	for i = 0; i < n-1; i++ {
		maxIdx = i
		for j = i + 1; j < n; j++ {
			if A[j].Rating > A[maxIdx].Rating {
				maxIdx = j
			}
		}
		A[i], A[maxIdx] = A[maxIdx], A[i]
	}

	*status = "			✅ Data diurutkan: Rating Tertinggi ke Terendah."
}

func insertionSortPengalaman(A *TabData, n int, status *string) {
	var i, j int
	var kunci Warga

	for i = 1; i < n; i++ {
		kunci = A[i]
		j = i - 1

		for j >= 0 && A[j].Pengalaman < kunci.Pengalaman {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = kunci
	}

	*status = "			✅ Data diurutkan: Pengalaman Terlama ke Tersingkat."
}

//fungsi untuk edit data
func editData(A *TabData, n int, status *string) {
	var lanjut bool = true

	for lanjut {
		outputTabel(*A, n, status)
		p := pad(lebarTabel)
		fmt.Printf("%s			Masukkan nomor data yang ingin diedit, atau 0 untuk kembali.\n", p)
		fmt.Println()

		var noData int
		fmt.Printf("%s			Nomor data: ", p)
		fmt.Scan(&noData)

		if noData == 0 {
			lanjut = false
		} else if noData < 1 || noData > n {
			*status = "			⚠️  Nomor data tidak valid."
		} else {
			idx := binarySearchNoUrut(*A, n, noData)

			if idx == -1 {
				*status = "			⚠️  Data tidak ditemukan."
			} else {
				outputTabel(*A, n, status)
				fmt.Printf("%s			Data yang akan diedit:\n", p)
				fmt.Printf("%s			Nama: %s | Usia: %d | Desa: %s | Keahlian: %s | Pengalaman: %d | Rating: %.1f\n",
								p, A[idx].Nama, A[idx].Usia, A[idx].Desa, A[idx].Keahlian, A[idx].Pengalaman, A[idx].Rating)
				fmt.Println()
				fmt.Printf("%s			Pilih kolom: nama | usia | desa | keahlian | pengalaman | rating | 0=kembali\n", p)
				fmt.Println()
				fmt.Printf("%s			Kolom: ", p)

				var kolom string
				fmt.Scan(&kolom)
				kolom = strings.ToLower(kolom)

				switch kolom {
				case "nama":
					fmt.Printf("%s			Nama baru: ", p)
					fmt.Scan(&A[idx].Nama)
					*status = "			✅ Nama berhasil diperbarui."
				case "usia":
					A[idx].Usia = bacaInt(p + "			Usia baru: ")
					*status = "			✅ Usia berhasil diperbarui."
				case "desa":
					fmt.Printf("%s			Desa baru: ", p)
					fmt.Scan(&A[idx].Desa)
					*status = "			✅ Desa berhasil diperbarui."
				case "keahlian":
					fmt.Printf("%s			Keahlian baru: ", p)
					fmt.Scan(&A[idx].Keahlian)
					*status = "			✅ Keahlian berhasil diperbarui."
				case "pengalaman":
					A[idx].Pengalaman = bacaInt(p + "			Pengalaman baru (tahun): ")
					*status = "			✅ Pengalaman berhasil diperbarui."
				case "rating":
					A[idx].Rating = bacaFloat(p + "			Rating baru (1.0-5.0): ")
					*status = "			✅ Rating berhasil diperbarui."
				case "0":
				default:
					*status = "			⚠️  Nama kolom tidak valid."
				}
			}
		}
	}
}

//fungsi hapus data
func hapusData(A *TabData, n *int, status *string) {
	var lanjut bool = true

	for lanjut {
		outputTabel(*A, *n, status)
		p := pad(lebarTabel)
		fmt.Printf("%s			Masukkan nomor data yang ingin dihapus, atau 0 untuk kembali.\n", p)
		fmt.Println()

		var noData int
		fmt.Printf("%s			Nomor data: ", p)
		fmt.Scan(&noData)

		if noData == 0 {
			lanjut = false
		} else if noData < 1 || noData > *n {
			*status = "			⚠️  Nomor data tidak valid."
		} else {
			idx := binarySearchNoUrut(*A, *n, noData)

			if idx == -1 {
				*status = "			⚠️  Data tidak ditemukan."
			} else {
				namaHapus := A[idx].Nama

				var i int
				for i = idx; i < *n-1; i++ {
					A[i] = A[i+1]
				}
				*n--

				*status = "			🗑️  Data '" + namaHapus + "' berhasil dihapus."
			}
		}
	}
}

//fungsi cari index dari nomor urut
func binarySearchNoUrut(A TabData, n int, noData int) int {
	var kiri int = 0
	var kanan int = n - 1
	var idx int = -1

	for kiri <= kanan && idx == -1 {
		tengah := (kiri + kanan) / 2

		if noData == tengah+1 {
			idx = tengah
		} else if noData < tengah+1 {
			kanan = tengah - 1
		} else {
			kiri = tengah + 1
		}
	}
	return idx
}

//Fungsi rekap keseluruhan
func laporan(A TabData, n int, status *string) {
	outputTabel(A, n, status)
	p := pad(lebarTabel)

	if n == 0 {
		fmt.Printf("%s			Belum ada data untuk ditampilkan.\n", p)
		fmt.Println()
		fmt.Printf("%s			Tekan Enter untuk kembali...", p)
		fmt.Scanln()
		fmt.Scanln()
		return
	}

	var totalRating float64
	var totalPengalaman int
	var wargaTertinggi Warga = A[0]
	var wargaTerlama Warga = A[0]

	var namaKeahlian [NMAX]string
	var jmlKeahlian [NMAX]int
	var nKeahlian int = 0

	var i int
	for i = 0; i < n; i++ {
		totalRating += A[i].Rating
		totalPengalaman += A[i].Pengalaman

		if A[i].Rating > wargaTertinggi.Rating {
			wargaTertinggi = A[i]
		}
		if A[i].Pengalaman > wargaTerlama.Pengalaman {
			wargaTerlama = A[i]
		}

		keahlianIni := strings.ToLower(A[i].Keahlian)
		var ketemu bool = false
		var k int
		for k = 0; k < nKeahlian; k++ {
			if namaKeahlian[k] == keahlianIni {
				jmlKeahlian[k]++
				ketemu = true
				break
			}
		}
		if !ketemu {
			namaKeahlian[nKeahlian] = keahlianIni
			jmlKeahlian[nKeahlian] = 1
			nKeahlian++
		}
	}

	rataRating := totalRating / float64(n)
	rataPengalaman := float64(totalPengalaman) / float64(n)

	var keahlianTerbanyak string
	var jmlTerbanyak int = 0
	var k int
	for k = 0; k < nKeahlian; k++ {
		if jmlKeahlian[k] > jmlTerbanyak {
			jmlTerbanyak = jmlKeahlian[k]
			keahlianTerbanyak = namaKeahlian[k]
		}
	}

	fmt.Printf("%s			┌──────────────────────────────────────────────────────────────────────────────────────────────────┐\n", p)
	fmt.Printf("%s			│                             📊  LAPORAN REKAPITULASI      	                                   │\n", p)
	fmt.Printf("%s			├──────────────────────────────────────────────────────────────────────────────────────────────────┤\n", p)
	fmt.Printf("%s			│  👥 Total Warga          : %-70d│\n", p, n)
	fmt.Printf("%s			│  ⭐ Rata-rata Rating     : %-70s│\n", p, fmt.Sprintf("%.2f / 5.0", rataRating))
	fmt.Printf("%s			│  🕐 Rata-rata Pengalaman : %-70s│\n", p, fmt.Sprintf("%.1f tahun", rataPengalaman))
	fmt.Printf("%s			│  🔨 Keahlian Terbanyak   : %-70s│\n", p, fmt.Sprintf("%s (%d orang)", keahlianTerbanyak, jmlTerbanyak))
	fmt.Printf("%s			├──────────────────────────────────────────────────────────────────────────────────────────────────┤\n", p)
	fmt.Printf("%s			│  🏆 Rating Tertinggi     : %-70s│\n", p, fmt.Sprintf("%s (%.1f)", wargaTertinggi.Nama, wargaTertinggi.Rating))
	fmt.Printf("%s			│  💼 Pengalaman Terlama   : %-70s│\n", p, fmt.Sprintf("%s (%d tahun)", wargaTerlama.Nama, wargaTerlama.Pengalaman))
	fmt.Printf("%s			├──────────────────────────────────────────────────────────────────────────────────────────────────┤\n", p)
	fmt.Printf("%s			│  📂 Rekap per Keahlian:                                                      	                   │\n", p)
	for k = 0; k < nKeahlian; k++ {
		fmt.Printf("%s			│     %-20s : %-70s│\n", p, namaKeahlian[k], fmt.Sprintf("%d orang", jmlKeahlian[k]))
	}
	fmt.Printf("%s			└──────────────────────────────────────────────────────────────────────────────────────────────────┘\n", p)

	fmt.Println()
	fmt.Printf("%s			  Tekan Enter untuk kembali...", p)
	fmt.Scanln()
	fmt.Scanln()
}

//data dummy
func dummyData(A *TabData, n *int) {
	var tambah = func(nama string, usia int, desa, keahlian string, pengalaman int, rating float64) {
		A[*n] = Warga{
			ID:         idCounter,
			Nama:       nama,
			Usia:       usia,
			Desa:       desa,
			Keahlian:   keahlian,
			Pengalaman: pengalaman,
			Rating:     rating,
		}
		idCounter++
		*n++
	}

	tambah("Budi.Santoso",    45, "Sukamaju",   "Tukang",   20, 4.8)
	tambah("Siti.Rahayu",     38, "Cikaret",    "Jahit",    12, 4.5)
	tambah("Ahmad.Fauzi",     52, "Cibunut",    "Petani",   30, 4.2)
	tambah("Dewi.Lestari",    29, "Sukaresmi",  "Catering", 7,  4.7)
	tambah("Hendra.Wijaya",   41, "Bojongsoang","Bengkel",  18, 4.3)
	tambah("Nurul.Hidayah",   33, "Pasirluyu",  "Jahit",    10, 4.6)
	tambah("Rudi.Hermawan",   47, "Cimahi",     "Tukang",   22, 4.1)
	tambah("Sri.Wahyuni",     36, "Margaasih",  "Catering", 9,  4.4)
	tambah("Dani.Permana",    55, "Padalarang", "Petani",   35, 3.9)
	tambah("Rina.Kusumawati", 31, "Lembang",    "Bengkel",  6,  4.0)
}

//UTAMA
func main() {
	var dataWarga TabData
	var nData int = 0
	var pilihan int
	var status string = ""

	dummyData(&dataWarga, &nData)

	for {
		halamanAwal()
		fmt.Scan(&pilihan)

		if pilihan == 0 {
			cls()
			p := pad(lebarAwal)
			fmt.Println()
			fmt.Printf("%s			Terima kasih telah menggunakan SkillDesa. 🙏\n", p)
			fmt.Println()
			return

		} else if pilihan == 1 {
			for pilihan != 0 {
				menuUtama(&pilihan, dataWarga, nData, &status)

				switch pilihan {
				case 1:
					tambahWarga(&dataWarga, &nData, &status)
				case 2:
					menuCari(dataWarga, nData, &status)
				case 3:
					menuUrutkan(&dataWarga, nData, &status)
				case 4:
					editData(&dataWarga, nData, &status)
				case 5:
					hapusData(&dataWarga, &nData, &status)
				case 6:
					laporan(dataWarga, nData, &status)
				case 0:
				default:
					status = "			⚠️  Pilihan tidak valid."
				}
			}
		}
	}
}
