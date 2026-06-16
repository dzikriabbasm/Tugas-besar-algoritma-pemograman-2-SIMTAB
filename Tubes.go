package main

import "fmt"

const nmax int = 10

type SIMTAB struct {
	namaTagihan string
	nominal     int
	tanggalT    string
	kategori    string
	id          int
	status      string
}
type tabData [nmax]SIMTAB

func main() {
	var dataTagihan, input tabData
	var menu, jumlahTagihan int

	jumlahTagihan = 0
	dataTagihan[0] = SIMTAB{
		id:          1,
		namaTagihan: "Tagihan_listrik_bulan_februari",
		nominal:     100000,
		tanggalT:    "10-02-2025",
		kategori:    "Listrik",
		status:      "UNPAID",
	}
	dataTagihan[1] = SIMTAB{
		id:          2,
		namaTagihan: "Tagihan_iuran_RT_bulan_februari",
		nominal:     100000,
		tanggalT:    "15-02-2025",
		kategori:    "Iuran RT",
		status:      "DONE",
	}
	dataTagihan[2] = SIMTAB{
		id:          3,
		namaTagihan: "Tagihan_air_bulan_februari",
		nominal:     125000,
		tanggalT:    "20-02-2025",
		kategori:    "Air",
		status:      "UNPAID",
	}
	dataTagihan[3] = SIMTAB{
		id:          4,
		namaTagihan: "Tagihan_spotify_bulan_februari",
		nominal:     49999,
		tanggalT:    "21-02-2025",
		kategori:    "Langganan",
		status:      "DONE",
	}
	dataTagihan[4] = SIMTAB{
		id:          5,
		namaTagihan: "Tagihan_cicilan_motor_bulan_februari",
		nominal:     1276000,
		tanggalT:    "02-02-2025",
		kategori:    "Langganan",
		status:      "UNPAID",
	}
	if dataTagihan[0].namaTagihan != "" {
		for i := 0; i < nmax; i++ {
			if dataTagihan[i].namaTagihan != "" {
				jumlahTagihan++
			}
		}
	}

	menu = -1
	for menu != 0 {
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<<<<<<<<<<<<  PILIH MENU  >>>>>>>>>>>>>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")
		fmt.Println("1. Daftar Tagihan         ")
		fmt.Println("2. Short Tagihan          ")
		fmt.Println("3. Search Tagihan         ")
		fmt.Println("4. Statistik Tagihan      ")
		fmt.Println("0. Exit                   ")
		fmt.Println("===============================================================")
		fmt.Print("Masukan pilihanmu : ")
		fmt.Scan(&menu)
		fmt.Println()

		switch menu {
		case 1:
			daftarTagihan(dataTagihan, jumlahTagihan, input)
		case 2:
			shortTagihan(dataTagihan, jumlahTagihan)
		case 3:
			searchTagihan(dataTagihan, jumlahTagihan)
		case 4:
			statistikDataTagihan(dataTagihan, jumlahTagihan)
		}
	}
}

// program tampilan
func daftarTagihan(dataTagihan tabData, jumlahTagihan int, input tabData) {
	var aktifitas int
	aktifitas = -1
	for aktifitas != 0 {
		readDataTagihan(dataTagihan, jumlahTagihan)
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<<<<<<<<<<  DAFTAR TAGIHAN  >>>>>>>>>>>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")
		fmt.Println("1. ADD Data Tagihan         ")
		fmt.Println("2. Update Data Tagihan      ")
		fmt.Println("3. Delete Data Tagihan      ")
		fmt.Println("0. Exit                     ")
		fmt.Println("===============================================================")
		fmt.Print("Masukan pilihanmu : ")
		fmt.Scan(&aktifitas)
		fmt.Println()
		switch aktifitas {
		case 1:
			addDataTagihan(&dataTagihan, input, &jumlahTagihan)
		case 2:
			aktifitas = -1
			for aktifitas != 0 {
				readDataTagihan(dataTagihan, jumlahTagihan)
				fmt.Println("===============================================================")
				fmt.Println("<<<<<<<<<<<<<<<<<<<  UPDATE DATA TAGIHAN  >>>>>>>>>>>>>>>>>>>>>")
				fmt.Println("_______________________________________________________________")
				fmt.Println("1. Update Nama Tagihan      ")
				fmt.Println("2. Update Nominal Tagihan   ")
				fmt.Println("3. Update Tanggal Jatuh Tempo ")
				fmt.Println("4. Update Kategori Tagihan  ")
				fmt.Println("5. Update Status Tagihan    ")
				fmt.Println("0. Exit                     ")
				fmt.Println("===============================================================")
				fmt.Print("Masukan pilihanmu : ")
				fmt.Scan(&aktifitas)
				fmt.Println()

				switch aktifitas {
				case 1:
					updateDataTagihan(&dataTagihan, &jumlahTagihan, nmax, aktifitas)
				case 2:
					updateDataTagihan(&dataTagihan, &jumlahTagihan, nmax, aktifitas)
				case 3:
					updateDataTagihan(&dataTagihan, &jumlahTagihan, nmax, aktifitas)
				case 4:
					updateDataTagihan(&dataTagihan, &jumlahTagihan, nmax, aktifitas)
				case 5:
					updateDataTagihan(&dataTagihan, &jumlahTagihan, nmax, aktifitas)
				}
			}
		case 3:
			deleteDataTagihan(&dataTagihan, &jumlahTagihan)
		}
	}
}
func shortTagihan(dataTagihan tabData, jumlahTagihan int) {
	aktifitasss := -1
	for aktifitasss != 0 {
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<<<<<<<<<<<  SHORT TAGIHAN  >>>>>>>>>>>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")
		fmt.Println("1. Ascending      ")
		fmt.Println("2. Descending     ")
		fmt.Println("0. Exit           ")
		fmt.Println("===============================================================")
		fmt.Print("Masukan pilihanmu : ")
		fmt.Scan(&aktifitasss)
		fmt.Println()
		switch aktifitasss {
		case 1:
			aktifitassss := -1
			for aktifitassss != 0 {
				fmt.Println("===============================================================")
				fmt.Println("<<<<<<<<<<<<<<<<<<<<<<  SHORT TAGIHAN  >>>>>>>>>>>>>>>>>>>>>>>>")
				fmt.Println("_______________________________________________________________")
				fmt.Println("1. Nama Tagihan          ")
				fmt.Println("2. Nominal Tagihan       ")
				fmt.Println("3. Tanggal Jatuh Tempo   ")
				fmt.Println("4. Status Tagihan        ")
				fmt.Println("5. Kategori Tagihan      ")
				fmt.Println("0. Exit                  ")
				fmt.Println("===============================================================")
				fmt.Print("Masukan pilihanmu : ")
				fmt.Scan(&aktifitassss)
				fmt.Println()
				switch aktifitassss {
				case 1:
					selectShortAscend(dataTagihan, jumlahTagihan, aktifitassss)
				case 2:
					selectShortAscend(dataTagihan, jumlahTagihan, aktifitassss)
				case 3:
					selectShortAscend(dataTagihan, jumlahTagihan, aktifitassss)
				case 4:
					selectShortAscend(dataTagihan, jumlahTagihan, aktifitassss)
				case 5:
					selectShortAscend(dataTagihan, jumlahTagihan, aktifitassss)
				}
			}
		case 2:
			aktifitassss := -1
			for aktifitassss != 0 {
				fmt.Println("===============================================================")
				fmt.Println("<<<<<<<<<<<<<<<<<<<<<<  SHORT TAGIHAN  >>>>>>>>>>>>>>>>>>>>>>>>")
				fmt.Println("_______________________________________________________________")
				fmt.Println("1. Nama Tagihan          ")
				fmt.Println("2. Nominal Tagihan       ")
				fmt.Println("3. Tanggal Jatuh Tempo   ")
				fmt.Println("4. Status Tagihan        ")
				fmt.Println("5. Kategori Tagihan      ")
				fmt.Println("0. Exit                  ")
				fmt.Println("===============================================================")
				fmt.Print("Masukan pilihanmu : ")
				fmt.Scan(&aktifitassss)
				fmt.Println()
				switch aktifitassss {
				case 1:
					inserShortDescend(dataTagihan, jumlahTagihan, aktifitassss)
				case 2:
					inserShortDescend(dataTagihan, jumlahTagihan, aktifitassss)
				case 3:
					inserShortDescend(dataTagihan, jumlahTagihan, aktifitassss)
				case 4:
					inserShortDescend(dataTagihan, jumlahTagihan, aktifitassss)
				case 5:
					inserShortDescend(dataTagihan, jumlahTagihan, aktifitassss)
				}

			}
		}
	}
}
func searchTagihan(dataTagihan tabData, jumlahTagihan int) {
	aktifitassss := -1
	for aktifitassss != 0 {
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<<<<<<<<  SEARCH DATA TAGIHAN  >>>>>>>>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")
		fmt.Println("1. ID Tagihan                  ")
		fmt.Println("2. Nama Tagihan                ")
		fmt.Println("3. Nominal Tagihan             ")
		fmt.Println("4. Tanggal Jatuh Tempo Tagihan ")
		fmt.Println("5. Kategori Tagihan            ")
		fmt.Println("6. Status Tagihan              ")
		fmt.Println("0. Exit                        ")
		fmt.Println("===============================================================")
		fmt.Print("Masukan pilihanmu : ")
		fmt.Scan(&aktifitassss)
		fmt.Println()
		switch aktifitassss {
		case 1:
			findBinaryDataTagihan(dataTagihan, jumlahTagihan, aktifitassss)
		case 2:
			findBinaryDataTagihan(dataTagihan, jumlahTagihan, aktifitassss)
		case 3:
			findSequentDataTagihan(dataTagihan, jumlahTagihan, aktifitassss)
		case 4:
			findSequentDataTagihan(dataTagihan, jumlahTagihan, aktifitassss)
		case 5:
			findSequentDataTagihan(dataTagihan, jumlahTagihan, aktifitassss)
		case 6:
			findSequentDataTagihan(dataTagihan, jumlahTagihan, aktifitassss)
		}
	}
}

// program bantuan
func readDataTagihan(dataTagihan tabData, jumlahTagihan int) {
	fmt.Println()
	fmt.Println("____________________________________________________________________________________________________________")
	fmt.Println("                                                  Data Tagihan                                              ")
	fmt.Println("------------------------------------------------------------------------------------------------------------")
	fmt.Printf("%-4s %-40s %-15s %-15s %-15s %-10s\n", "NO", "Nama Tagihan", "Nominal", "Tanggal", "Kategori", "Status")
	fmt.Println("------------------------------------------------------------------------------------------------------------")
	for i := 0; i < jumlahTagihan; i++ {
		if dataTagihan[i].namaTagihan != "" {
			fmt.Printf("%-4d %-40s %-15s %-15s %-15s %s\n",
				dataTagihan[i].id,
				dataTagihan[i].namaTagihan,
				fmt.Sprintf("Rp %d", dataTagihan[i].nominal),
				dataTagihan[i].tanggalT,
				dataTagihan[i].kategori,
				dataTagihan[i].status)
		}
	}
	fmt.Println("____________________________________________________________________________________________________________")
	fmt.Println()
}
func readDataTagihanFind(dataTagihan tabData, cari int) {
	fmt.Printf("%-4d %-40s %-10d %-15s %-15s %s\n",
		dataTagihan[cari].id,
		dataTagihan[cari].namaTagihan,
		dataTagihan[cari].nominal,
		dataTagihan[cari].tanggalT,
		dataTagihan[cari].kategori,
		dataTagihan[cari].status)
}
func selectShortFind(dataTagihan *tabData, jumlahTagihan int, find int) {
	switch find {
	case 4:
		for i := 0; i < jumlahTagihan-1; i++ {
			for j := i + 1; j < jumlahTagihan; j++ {
				if dataTagihan[i].tanggalT > dataTagihan[j].tanggalT {
					temp := dataTagihan[i]
					dataTagihan[i] = dataTagihan[j]
					dataTagihan[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTagihan; i++ {
			dataTagihan[i].id = i + 1
		}
	case 5:
		for i := 0; i < jumlahTagihan-1; i++ {
			for j := i + 1; j < jumlahTagihan; j++ {
				if dataTagihan[i].kategori > dataTagihan[j].kategori {
					temp := dataTagihan[i]
					dataTagihan[i] = dataTagihan[j]
					dataTagihan[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTagihan; i++ {
			dataTagihan[i].id = i + 1
		}
	}
}
func findSequenUpdate(dataTagihan tabData, jumlahTagihan int, id int) int {
	for i := 0; i < jumlahTagihan; i++ {
		if dataTagihan[i].id == id {
			return i
		}
	}
	return -1
}

// program utama
func addDataTagihan(dataTagihan *tabData, input tabData, jumlahTagihan *int) {
	fmt.Println("===============================================================")
	fmt.Println("<<<<<<<<<<<<<<<<<<<<  INPUT DATA TAGIHAN  >>>>>>>>>>>>>>>>>>>>>")
	fmt.Println("_______________________________________________________________")
	fmt.Println("Masukan Nama Tagihan : ")
	fmt.Scan(&input[0].namaTagihan)
	fmt.Println("Masukan Nominal Tagihan : ")
	fmt.Scan(&input[0].nominal)
	fmt.Println("Masukan Tanggal Jatuh Tempo (dd-mm-yy) : ")
	fmt.Scan(&input[0].tanggalT)
	fmt.Println("Masukan Kategori Tagihan : ")
	fmt.Scan(&input[0].kategori)
	fmt.Println("Masukan Status Tagihan (DONE/UNPAID) : ")
	fmt.Scan(&input[0].status)

	//penyesuaian input ke array
	for i := 0; i < nmax; i++ {
		if dataTagihan[i].namaTagihan == "" {
			input[0].id = *jumlahTagihan + 1
			dataTagihan[i] = input[0]
			*jumlahTagihan++
			i = nmax
		}
	}
}
func updateDataTagihan(dataTagihan *tabData, jumlahTagihan *int, nmax int, upg int) {
	var id int
	switch upg {
	case 1:
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<<<<<<< UPDATE DATA NAMA TAGIHAN >>>>>>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")
		fmt.Println("")
		cek := -1
		for cek != 0 {
			fmt.Println("Masukan ID Tagihan yang ingin diupdate : ")
			fmt.Scan(&id)

			index := findSequenUpdate(*dataTagihan, *jumlahTagihan, id)
			if index == -1 {
				fmt.Println()
				fmt.Println("ID Tagihan tidak ditemukan.")
				fmt.Println()
			} else {
				fmt.Println("Masukan Nama Tagihan : ")
				fmt.Scan(&dataTagihan[index].namaTagihan)
				fmt.Println("Data Tagihan berhasil diupdate.")
				cek = 0
				for i := 0; i < nmax; i++ {
					if dataTagihan[index].id == dataTagihan[i].id {
						dataTagihan[i] = dataTagihan[index]
						i = nmax
					}
				}
			}
		}
	case 2:
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<<<<<< UPDATE DATA NOMINAL TAGIHAN >>>>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")
		fmt.Println("")

		cek := -1
		for cek != 0 {
			fmt.Println("Masukan ID Tagihan yang ingin diupdate : ")
			fmt.Scan(&id)

			index := findSequenUpdate(*dataTagihan, *jumlahTagihan, id)
			if index == -1 {
				fmt.Println()
				fmt.Println("ID Tagihan tidak ditemukan.")
				fmt.Println()
			} else {
				fmt.Println("Masukan Nominal Tagihan : ")
				fmt.Scan(&dataTagihan[index].nominal)
				fmt.Println("Data Tagihan berhasil diupdate.")
				cek = 0
				for i := 0; i < nmax; i++ {
					if dataTagihan[index].id == dataTagihan[i].id {
						dataTagihan[i] = dataTagihan[index]
						i = nmax
					}
				}
			}
		}
	case 3:
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<<<< UPDATE DATA TANGGAL JATUH TEMPO >>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")
		fmt.Println("")

		cek := -1
		for cek != 0 {
			fmt.Println("Masukan ID Tagihan yang ingin diupdate : ")
			fmt.Scan(&id)

			index := findSequenUpdate(*dataTagihan, *jumlahTagihan, id)
			if index == -1 {
				fmt.Println()
				fmt.Println("ID Tagihan tidak ditemukan.")
				fmt.Println()
			} else {
				fmt.Println("Masukan Tanggal Jatuh Tempo : ")
				fmt.Scan(&dataTagihan[index].tanggalT)
				fmt.Println("Data Tagihan berhasil diupdate.")
				cek = 0
				for i := 0; i < nmax; i++ {
					if dataTagihan[index].id == dataTagihan[i].id {
						dataTagihan[i] = dataTagihan[index]
						i = nmax
					}
				}
			}
		}
	case 4:
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<<<<<< UPDATE DATA KATEGORI TAGIHAN >>>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")
		fmt.Println("")

		cek := -1
		for cek != 0 {
			fmt.Println("Masukan ID Tagihan yang ingin diupdate : ")
			fmt.Scan(&id)

			index := findSequenUpdate(*dataTagihan, *jumlahTagihan, id)
			if index == -1 {
				fmt.Println()
				fmt.Println("ID Tagihan tidak ditemukan.")
				fmt.Println()
			} else {
				fmt.Println("Masukan Kategori Tagihan : ")
				fmt.Scan(&dataTagihan[index].kategori)
				fmt.Println("Data Tagihan berhasil diupdate.")
				cek = 0
				for i := 0; i < nmax; i++ {
					if dataTagihan[index].id == dataTagihan[i].id {
						dataTagihan[i] = dataTagihan[index]
						i = nmax
					}
				}
			}
		}
	case 5:
		fmt.Println("===============================================================")
		fmt.Println("<<<<<<<<<<<<<<< UPDATE DATA STATUS TAGIHAN >>>>>>>>>>>>>>>")
		fmt.Println("_______________________________________________________________")

		cek := -1
		for cek != 0 {
			fmt.Println("Masukan ID Tagihan yang ingin diupdate : ")
			fmt.Scan(&id)

			index := findSequenUpdate(*dataTagihan, *jumlahTagihan, id)
			if index == -1 {
				fmt.Println()
				fmt.Println("ID Tagihan tidak ditemukan.")
				fmt.Println()
			} else {
				fmt.Println("Masukan Status Tagihan : ")
				fmt.Scan(&dataTagihan[index].status)
				fmt.Println("Data Tagihan berhasil diupdate.")
				cek = 0
				for i := 0; i < nmax; i++ {
					if dataTagihan[index].id == dataTagihan[i].id {
						dataTagihan[i] = dataTagihan[index]
						i = nmax
					}
				}
			}
		}
	}
}
func deleteDataTagihan(dataTagihan *tabData, jumlahTagihan *int) {
	var id int
	fmt.Println("===============================================================")
	fmt.Println("<<<<<<<<<<<<<<<<<< DELETE DATA TAGIHAN >>>>>>>>>>>>>>>>>>>>>>>>")
	fmt.Println("_______________________________________________________________")
	fmt.Println("")
	cek := -1
	for cek != 0 {
		fmt.Println("Masukan ID Tagihan yang ingin dihapus : ")
		fmt.Scan(&id)
		index := findSequenUpdate(*dataTagihan, *jumlahTagihan, id)
		if index == -1 {
			fmt.Println()
			fmt.Println("ID Tagihan tidak ditemukan.")
			fmt.Println()
		} else {
			for i := 0; i < *jumlahTagihan; i++ {
				if i >= index {
					dataTagihan[i] = dataTagihan[i+1]
				}
			}
			*jumlahTagihan--
			fmt.Println("Data Tagihan berhasil dihapus.")

			for i := id - 1; i < *jumlahTagihan; i++ {
				dataTagihan[i].id = i + 1
			}
			cek = 0
		}
	}
}
func selectShortAscend(dataTagihan tabData, jumlahTagihan int, short int) {
	switch short {
	case 1:
		for i := 0; i < jumlahTagihan-1; i++ {
			for j := i + 1; j < jumlahTagihan; j++ {
				if dataTagihan[i].namaTagihan > dataTagihan[j].namaTagihan {
					temp := dataTagihan[i]
					dataTagihan[i] = dataTagihan[j]
					dataTagihan[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTagihan; i++ {
			dataTagihan[i].id = i + 1
		}
		readDataTagihan(dataTagihan, jumlahTagihan)
	case 2:
		for i := 0; i < jumlahTagihan-1; i++ {
			for j := i + 1; j < jumlahTagihan; j++ {
				if dataTagihan[i].nominal > dataTagihan[j].nominal {
					temp := dataTagihan[i]
					dataTagihan[i] = dataTagihan[j]
					dataTagihan[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTagihan; i++ {
			dataTagihan[i].id = i + 1
		}
		readDataTagihan(dataTagihan, jumlahTagihan)
	case 3:
		for i := 0; i < jumlahTagihan-1; i++ {
			for j := i + 1; j < jumlahTagihan; j++ {
				if dataTagihan[i].tanggalT > dataTagihan[j].tanggalT {
					temp := dataTagihan[i]
					dataTagihan[i] = dataTagihan[j]
					dataTagihan[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTagihan; i++ {
			dataTagihan[i].id = i + 1
		}
		readDataTagihan(dataTagihan, jumlahTagihan)
	case 4:
		for i := 0; i < jumlahTagihan-1; i++ {
			for j := i + 1; j < jumlahTagihan; j++ {
				if dataTagihan[i].status > dataTagihan[j].status {
					temp := dataTagihan[i]
					dataTagihan[i] = dataTagihan[j]
					dataTagihan[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTagihan; i++ {
			dataTagihan[i].id = i + 1
		}
		readDataTagihan(dataTagihan, jumlahTagihan)
	case 5:
		for i := 0; i < jumlahTagihan-1; i++ {
			for j := i + 1; j < jumlahTagihan; j++ {
				if dataTagihan[i].kategori > dataTagihan[j].kategori {
					temp := dataTagihan[i]
					dataTagihan[i] = dataTagihan[j]
					dataTagihan[j] = temp
				}
			}
		}
		for i := 0; i < jumlahTagihan; i++ {
			dataTagihan[i].id = i + 1
		}
		readDataTagihan(dataTagihan, jumlahTagihan)
	}
}
func inserShortDescend(dataTagihan tabData, jumlahTagihan int, short int) {
	switch short {
	case 1:
		for i := 1; i < jumlahTagihan; i++ {
			temp := dataTagihan[i]
			j := i
			for j > 0 && temp.namaTagihan > dataTagihan[j-1].namaTagihan {
				dataTagihan[j] = dataTagihan[j-1]
				j--
			}
			dataTagihan[j] = temp
		}
		for i := 0; i < jumlahTagihan; i++ {
			dataTagihan[i].id = i + 1
		}
		readDataTagihan(dataTagihan, jumlahTagihan)
	case 2:
		for i := 1; i < jumlahTagihan; i++ {
			temp := dataTagihan[i]
			j := i
			for j > 0 && temp.nominal > dataTagihan[j-1].nominal {
				dataTagihan[j] = dataTagihan[j-1]
				j--
			}
			dataTagihan[j] = temp
		}
		for i := 0; i < jumlahTagihan; i++ {
			dataTagihan[i].id = i + 1
		}
		readDataTagihan(dataTagihan, jumlahTagihan)
	case 3:
		for i := 1; i < jumlahTagihan; i++ {
			temp := dataTagihan[i]
			j := i
			for j > 0 && temp.tanggalT > dataTagihan[j-1].tanggalT {
				dataTagihan[j] = dataTagihan[j-1]
				j--
			}
			dataTagihan[j] = temp
		}
		for i := 0; i < jumlahTagihan; i++ {
			dataTagihan[i].id = i + 1
		}
		readDataTagihan(dataTagihan, jumlahTagihan)
	case 4:
		for i := 1; i < jumlahTagihan; i++ {
			temp := dataTagihan[i]
			j := i
			for j > 0 && temp.status > dataTagihan[j-1].status {
				dataTagihan[j] = dataTagihan[j-1]
				j--
			}
			dataTagihan[j] = temp
		}
		for i := 0; i < jumlahTagihan; i++ {
			dataTagihan[i].id = i + 1
		}
		readDataTagihan(dataTagihan, jumlahTagihan)
	case 5:
		for i := 1; i < jumlahTagihan; i++ {
			temp := dataTagihan[i]
			j := i
			for j > 0 && temp.kategori > dataTagihan[j-1].kategori {
				dataTagihan[j] = dataTagihan[j-1]
				j--
			}
			dataTagihan[j] = temp
		}
		readDataTagihan(dataTagihan, jumlahTagihan)
	}
}
func findSequentDataTagihan(dataTagihan tabData, jumlahTagihan int, find int) {
	var cek int
	min := 0
	switch find {
	case 3:
		var nominal int
		fmt.Print("Masukkan nominal tagihan yang dicari: ")
		fmt.Scan(&nominal)
		for i := 0; i < jumlahTagihan; i++ {
			if dataTagihan[i].nominal == nominal {
				if min == 0 {
					fmt.Println("____________________________________________________________________________________________________________")
					fmt.Println("                                                  Data Tagihan                                              ")
					fmt.Println("------------------------------------------------------------------------------------------------------------")
					fmt.Printf("%-4s %-40s %-10s %-15s %-15s %-10s\n", "NO", "Nama Tagihan", "Nominal", "Tanggal", "Kategori", "Status")
					fmt.Println("------------------------------------------------------------------------------------------------------------")
				}
				min = 1
				readDataTagihanFind(dataTagihan, i)
				cek++
			}
		}
		if cek == 0 {
			fmt.Println()
			fmt.Println("                  Data Tagihan tidak ditemukan!!                 ")
			fmt.Println()
		} else {
			fmt.Println("____________________________________________________________________________________________________________")
			fmt.Println()
		}
	case 4:
		var tanggal string
		fmt.Print("Masukkan tanggal tagihan yang dicari: ")
		fmt.Scan(&tanggal)
		for i := 0; i < jumlahTagihan; i++ {
			if dataTagihan[i].tanggalT == tanggal {
				if min == 0 {
					fmt.Println("____________________________________________________________________________________________________________")
					fmt.Println("                                                  Data Tagihan                                              ")
					fmt.Println("------------------------------------------------------------------------------------------------------------")
					fmt.Printf("%-4s %-40s %-10s %-15s %-15s %-10s\n", "NO", "Nama Tagihan", "Nominal", "Tanggal", "Kategori", "Status")
					fmt.Println("------------------------------------------------------------------------------------------------------------")
				}
				min = 1
				readDataTagihanFind(dataTagihan, i)
				cek++
			}
		}
		if cek == 0 {
			fmt.Println()
			fmt.Println("                  Data Tagihan tidak ditemukan!!                 ")
			fmt.Println()
		} else {
			fmt.Println("____________________________________________________________________________________________________________")
			fmt.Println()
		}
	case 5:
		var kategori string
		fmt.Print("Masukkan kategori tagihan yang dicari: ")
		fmt.Scan(&kategori)
		for i := 0; i < jumlahTagihan; i++ {
			if dataTagihan[i].kategori == kategori {
				if min == 0 {
					fmt.Println("____________________________________________________________________________________________________________")
					fmt.Println("                                                  Data Tagihan                                              ")
					fmt.Println("------------------------------------------------------------------------------------------------------------")
					fmt.Printf("%-4s %-40s %-10s %-15s %-15s %-10s\n", "NO", "Nama Tagihan", "Nominal", "Tanggal", "Kategori", "Status")
					fmt.Println("------------------------------------------------------------------------------------------------------------")
				}
				min = 1
				readDataTagihanFind(dataTagihan, i)
				cek++
			}
		}
		if cek == 0 {
			fmt.Println()
			fmt.Println("                  Data Tagihan tidak ditemukan!!                 ")
			fmt.Println()
		} else {
			fmt.Println("____________________________________________________________________________________________________________")
			fmt.Println()
		}
	case 6:
		var status string
		fmt.Print("Masukkan status tagihan yang dicari: ")
		fmt.Scan(&status)
		for i := 0; i < jumlahTagihan; i++ {
			if dataTagihan[i].status == status {
				if min == 0 {
					fmt.Println("____________________________________________________________________________________________________________")
					fmt.Println("                                                  Data Tagihan                                              ")
					fmt.Println("------------------------------------------------------------------------------------------------------------")
					fmt.Printf("%-4s %-40s %-10s %-15s %-15s %-10s\n", "NO", "Nama Tagihan", "Nominal", "Tanggal", "Kategori", "Status")
					fmt.Println("------------------------------------------------------------------------------------------------------------")
				}
				min = 1
				readDataTagihanFind(dataTagihan, i)
				cek++
			}
		}
		if cek == 0 {
			fmt.Println()
			fmt.Println("                  Data Tagihan tidak ditemukan!!                 ")
			fmt.Println()
		} else {
			fmt.Println("____________________________________________________________________________________________________________")
			fmt.Println()
		}
	}
}
func findBinaryDataTagihan(dataTagihan tabData, jumlahTagihan int, find int) {
	var first, last, mid int
	var test bool
	test = false
	switch find {
	case 1:
		var id int
		fmt.Print("Masukkan ID tagihan yang dicari: ")
		fmt.Scan(&id)
		selectShortFind(&dataTagihan, jumlahTagihan, find)
		first = 0
		last = jumlahTagihan - 1
		for first <= last {
			mid = (first + last) / 2
			if dataTagihan[mid].id == id {
				fmt.Println("____________________________________________________________________________________________________________")
				fmt.Println("                                                  Data Tagihan                                              ")
				fmt.Println("------------------------------------------------------------------------------------------------------------")
				fmt.Printf("%-4s %-40s %-10s %-15s %-15s %-10s\n", "NO", "Nama Tagihan", "Nominal", "Tanggal", "Kategori", "Status")
				fmt.Println("------------------------------------------------------------------------------------------------------------")
				readDataTagihanFind(dataTagihan, mid)
				test = true
				first = 3
				last = 1
				fmt.Println("____________________________________________________________________________________________________________")
				fmt.Println()
			} else if dataTagihan[mid].id < id {
				first = mid + 1
			} else {
				last = mid - 1
			}
		}
		if test == false {
			fmt.Println()
			fmt.Println("                  Data Tagihan tidak ditemukan!!                 ")
			fmt.Println()
		}
	case 2:
		var nama string
		fmt.Print("Masukkan nama tagihan yang dicari: ")
		fmt.Scan(&nama)
		selectShortFind(&dataTagihan, jumlahTagihan, find)
		first = 0
		last = jumlahTagihan - 1
		for first <= last {
			mid = (first + last) / 2
			if dataTagihan[mid].namaTagihan == nama {
				fmt.Println("____________________________________________________________________________________________________________")
				fmt.Println("                                                  Data Tagihan                                              ")
				fmt.Println("------------------------------------------------------------------------------------------------------------")
				fmt.Printf("%-4s %-40s %-10s %-15s %-15s %-10s\n", "NO", "Nama Tagihan", "Nominal", "Tanggal", "Kategori", "Status")
				fmt.Println("------------------------------------------------------------------------------------------------------------")
				readDataTagihanFind(dataTagihan, mid)
				fmt.Println("____________________________________________________________________________________________________________")
				fmt.Println()
				test = true
				first = 3
				last = 1
			} else if dataTagihan[mid].namaTagihan < nama {
				first = mid + 1
			} else {
				last = mid - 1
			}
		}
		if test == false {
			fmt.Println()
			fmt.Println("                  Data Tagihan tidak ditemukan!!                 ")
			fmt.Println()
		}
	}
}
func statistikDataTagihan(dataTagihan tabData, jumlahTagihan int) {
	var temp1, temp2, temp3 int
	for i := 0; i < jumlahTagihan; i++ {
		bil := dataTagihan[i].nominal
		temp1 = temp1 + bil

		if dataTagihan[i].status == "DONE" {
			temp2 = temp2 + bil
		} else {
			temp3 = temp3 + bil
		}
	}
	persentase := float64(temp2) / float64(temp1) * 100
	fmt.Println("===============================================================")
	fmt.Println("<<<<<<<<<<<<<<<<<< STATISTIK TAGIHAN >>>>>>>>>>>>>>>>>>>>>>>>>>")
	fmt.Println("_______________________________________________________________")
	fmt.Printf("Total Tagihan     : %d\n", temp1)
	fmt.Printf("Sudah Dibayar     : %d\n", temp2)
	fmt.Printf("Belum Dibayar     : %d\n", temp1-temp2)
	fmt.Printf("Persentase Dibayar: %.2f%%\n", persentase)
	fmt.Println("===============================================================")
	fmt.Println()

}
