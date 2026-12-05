// program kabel
// kamus :
//   n, digit       : integer
//   w              : array of string
//   merah, biru, kuning, putih, hitam : integer
//   ganjil         : boolean
//   potong         : integer
// algoritma :
//   Input(n, w, digit)
//   hitung jumlah tiap warna
//   if n = 3 then
//       if merah = 0 then potong <- 2
//       else if kabel terakhir putih then potong <- n
//       else if biru > 1 then potong <- posisi biru terakhir
//       else potong <- n
//       endif
//   endif
//   (n = 4, 5, 6 mengikuti aturan di manual hlm. 5)
//   Output(potong)
// endprogram

package main
import "fmt"
func hitung(w []string, warna string) int {
	jumlah := 0
	for _, x := range w {
		if x == warna {
			jumlah++
		}
	}
	return jumlah
}
func terakhir(w []string, warna string) int {
	idx := 0
	for i, x := range w {
		if x == warna {
			idx = i + 1
		}
	}
	return idx
}
func main() {
	var n, digit int
	fmt.Print("Jumlah kabel (3-6): ")
	fmt.Scan(&n)
	if n < 3 || n > 6 {
		fmt.Println("Jumlah kabel harus 3 sampai 6")
		return
	}
	w := make([]string, n)
	fmt.Println("Warna kabel dari atas ke bawah (merah/biru/kuning/putih/hitam):")
	for i := 0; i < n; i++ {
		fmt.Printf("Kabel %d: ", i+1)
		fmt.Scan(&w[i])
	}
	fmt.Print("Digit terakhir nomor seri: ")
	fmt.Scan(&digit)
	ganjil := digit%2 == 1
	merah := hitung(w, "merah")
	biru := hitung(w, "biru")
	kuning := hitung(w, "kuning")
	putih := hitung(w, "putih")
	hitam := hitung(w, "hitam")
	last := w[n-1]
	potong := 0
	if n == 3 {
		if merah == 0 {
			potong = 2
		} else if last == "putih" {
			potong = n
		} else if biru > 1 {
			potong = terakhir(w, "biru")
		} else {
			potong = n
		}
	} else if n == 4 {
		if merah > 1 && ganjil {
			potong = terakhir(w, "merah")
		} else if last == "kuning" && merah == 0 {
			potong = 1
		} else if biru == 1 {
			potong = 1
		} else if kuning > 1 {
			potong = n
		} else {
			potong = 2
		}
	} else if n == 5 {
		if last == "hitam" && ganjil {
			potong = 4
		} else if merah == 1 && kuning > 1 {
			potong = 1
		} else if hitam == 0 {
			potong = 2
		} else {
			potong = 1
		}
	} else { // n == 6
		if kuning == 0 && ganjil {
			potong = 3
		} else if kuning == 1 && putih > 1 {
			potong = 4
		} else if merah == 0 {
			potong = n
		} else {
			potong = 4
		}
	}
	fmt.Printf("Potong kabel ke-%d\n", potong)
}