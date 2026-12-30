package main

import "fmt"

type Tim struct {
	nama    string
	poin    int
	gm      int // Gol Memasukkan (Goals For)
	gk      int // Gol Kemasukan (Goals Against)
	selisih int // Selisih Gol (Goal Difference)
}

const NMAX = 20

// Fungsi mencari posisi tim berdasarkan nama
func cariIndeksTim(daftar [NMAX]Tim, n int, target string) int {
	for i := 0; i < n; i++ {
		if daftar[i].nama == target {
			return i
		}
	}
	return -1
}

func main() {
	var daftarTim [NMAX]Tim
	var nTim, nTanding int
	var namaA, namaB string
	var skorA, skorB int

	fmt.Print("Jumlah tim peserta: ")
	fmt.Scan(&nTim)

	for i := 0; i < nTim; i++ {
		fmt.Printf("Nama tim ke-%d: ", i+1)
		fmt.Scan(&daftarTim[i].nama)
	}

	fmt.Print("\nJumlah pertandingan: ")
	fmt.Scan(&nTanding)

	for i := 0; i < nTanding; i++ {
		fmt.Printf("Pertandingan ke-%d (TimA SkorA TimB SkorB): ", i+1)
		fmt.Scan(&namaA, &skorA, &namaB, &skorB)

		idxA := cariIndeksTim(daftarTim, nTim, namaA)
		idxB := cariIndeksTim(daftarTim, nTim, namaB)

		if idxA != -1 && idxB != -1 {
			daftarTim[idxA].gm += skorA
			daftarTim[idxA].gk += skorB
			daftarTim[idxB].gm += skorB
			daftarTim[idxB].gk += skorA

			if skorA > skorB {
				daftarTim[idxA].poin += 3
			} else if skorB > skorA {
				daftarTim[idxB].poin += 3
			} else {
				daftarTim[idxA].poin += 1
				daftarTim[idxB].poin += 1
			}
		}
	}

	// Hitung selisih gol & cari pemenang
	idxJuara := 0
	fmt.Println("\n=== HASIL AKHIR KLASEMEN ===")
	for i := 0; i < nTim; i++ {
		daftarTim[i].selisih = daftarTim[i].gm - daftarTim[i].gk
		fmt.Printf("%-12s | Poin: %2d | GM: %2d | GK: %2d | Selisih: %+3d\n",
			daftarTim[i].nama, daftarTim[i].poin, daftarTim[i].gm, daftarTim[i].gk, daftarTim[i].selisih)

		// Aturan penentuan pemenang: Poin -> Selisih Gol -> Produktivitas Gol (GM)
		menangPoin := daftarTim[i].poin > daftarTim[idxJuara].poin
		seriPoinUnggulSelisih := daftarTim[i].poin == daftarTim[idxJuara].poin && daftarTim[i].selisih > daftarTim[idxJuara].selisih
		seriSelisihUnggulGM := daftarTim[i].poin == daftarTim[idxJuara].poin && daftarTim[i].selisih == daftarTim[idxJuara].selisih && daftarTim[i].gm > daftarTim[idxJuara].gm

		if menangPoin || seriPoinUnggulSelisih || seriSelisihUnggulGM {
			idxJuara = i
		}
	}

	fmt.Printf("\nPemenang: %s (Poin: %d, Selisih Gol: %+d)\n",
		daftarTim[idxJuara].nama, daftarTim[idxJuara].poin, daftarTim[idxJuara].selisih)
}
