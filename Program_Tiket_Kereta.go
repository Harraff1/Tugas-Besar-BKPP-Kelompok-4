package main

import "fmt"

func main() {
	// Deklarasi variabel
	var nama, ruteText, kelasText, periodeText string
	var usia, rute, kelas, periode int
	var hargaDasar, tambahanKelas, tambahan float64
	var diskon, hargaAwal, total float64

	fmt.Println("====================================")
	fmt.Println("    PENJUALAN TIKET KERETA API")
	fmt.Println("====================================")

	// Input data penumpang
	fmt.Print("Masukkan nama penumpang: ")
	fmt.Scanf("%s", &nama)

	fmt.Print("Masukkan usia penumpang: ")
	fmt.Scan(&usia)

	// Pemeriksaan usia
	for usia < 0 {
		fmt.Println("Usia tidak valid, silakan ulangi!")
		fmt.Print("Masukkan usia penumpang: ")
		fmt.Scan(&usia)
	}

	// Pilihan rute
	fmt.Println("\n===== PILIHAN RUTE =====")
	fmt.Println("1. Jakarta - Bandung (Rp100.000)")
	fmt.Println("2. Jakarta - Semarang (Rp200.000)")

	for {
		fmt.Print("Pilih rute: ")
		fmt.Scan(&rute)

		if rute == 1 {
			hargaDasar = 100000
			ruteText = "Jakarta - Bandung"
			break
		} else if rute == 2 {
			hargaDasar = 200000
			ruteText = "Jakarta - Semarang"
			break
		} else {
			fmt.Println("Pilihan rute tidak valid, silakan ulangi!")
			continue
		}
	}

	// Pilihan kelas
	fmt.Println("\n===== PILIHAN KELAS =====")
	fmt.Println("1. Ekonomi")
	fmt.Println("2. Bisnis")

	for {
		fmt.Print("Pilih kelas: ")
		fmt.Scan(&kelas)

		if kelas == 1 {
			tambahanKelas = 0
			kelasText = "Ekonomi"
			break
		} else if kelas == 2 {
			tambahanKelas = 50000
			kelasText = "Bisnis"
			break
		} else {
			fmt.Println("Pilihan kelas tidak valid, silakan ulangi!")
			continue
		}
	}

	// Pilihan periode keberangkatan
	fmt.Println("\n===== PERIODE KEBERANGKATAN =====")
	fmt.Println("1. Weekday (Senin - Jumat)")
	fmt.Println("2. Weekend (Sabtu - Minggu)")

	for {
		fmt.Print("Pilih periode: ")
		fmt.Scan(&periode)

		if periode == 1 {
			tambahan = 0
			periodeText = "Weekday"
			break
		} else if periode == 2 {
			tambahan = 0.20
			periodeText = "Weekend"
			break
		} else {
			fmt.Println("Pilihan periode tidak valid, silakan ulangi!")
			continue
		}
	}

	// Perhitungan harga tiket
	hargaAwal = hargaDasar + tambahanKelas
	hargaAwal = hargaAwal + (hargaAwal * tambahan)

	// Pemeriksaan diskon berdasarkan usia
	if usia < 5 {
		diskon = 0.50
	} else {
		diskon = 0
	}

	// Perhitungan total harga
	total = hargaAwal - (hargaAwal * diskon)

	// Menampilkan struk pembelian
	fmt.Println("\n====================================")
	fmt.Println("          STRUK PEMBELIAN")
	fmt.Println("====================================")
	fmt.Println("Nama Penumpang :", nama)
	fmt.Println("Usia            :", usia, "tahun")
	fmt.Println("Rute            :", ruteText)
	fmt.Println("Kelas           :", kelasText)
	fmt.Println("Periode         :", periodeText)
	fmt.Printf("Harga Awal      : Rp%.0f\n", hargaAwal)
	fmt.Printf("Diskon          : %.0f%%\n", diskon*100)
	fmt.Printf("Total Harga     : Rp%.0f\n", total)
	fmt.Println("====================================")
	fmt.Println("Terima kasih telah menggunakan aplikasi")
}
