// program modulTombol
// kamus :
//   warna, label        : string
//   baterai             : integer
//   car, frk            : boolean
//   tahan               : boolean
//   strip               : string
// algoritma :
//   Input(warna, label, baterai, car, frk)
//   if warna = biru and label = Abort then tahan <- true
//   else if baterai > 1 and label = Detonate then tahan <- false
//   else if warna = putih and car then tahan <- true
//   else if baterai > 2 and frk then tahan <- false
//   else if warna = kuning then tahan <- true
//   else if warna = merah and label = Hold then tahan <- false
//   else tahan <- true
//   endif
//   if tahan then
//       Input(strip)
//       Output(angka saat tombol dilepas)
//   else
//       Output("tekan dan langsung lepaskan")
//   endif
// endprogram
 
package main
import "fmt"
func main() {
	var warna, label, strip, jawab string
	var baterai int
	var car, frk bool
	fmt.Print("Warna tombol (biru/putih/kuning/merah/lainnya): ")
	fmt.Scan(&warna)
	fmt.Print("Tulisan tombol (abort/detonate/hold/lainnya): ")
	fmt.Scan(&label)
	fmt.Print("Jumlah baterai pada bom: ")
	fmt.Scan(&baterai)
	fmt.Print("Ada indikator CAR menyala? (y/n): ")
	fmt.Scan(&jawab)
	car = jawab == "y"
	fmt.Print("Ada indikator FRK menyala? (y/n): ")
	fmt.Scan(&jawab)
	frk = jawab == "y"
	var tahan bool
	if warna == "biru" && label == "abort" {
		tahan = true
	} else if baterai > 1 && label == "detonate" {
		tahan = false
	} else if warna == "putih" && car {
		tahan = true
	} else if baterai > 2 && frk {
		tahan = false
	} else if warna == "kuning" {
		tahan = true
	} else if warna == "merah" && label == "hold" {
		tahan = false
	} else {
		tahan = true
	}
	if tahan {
		fmt.Println("TEKAN dan TAHAN tombolnya.")
		fmt.Print("Warna strip yang menyala (biru/putih/kuning/lainnya): ")
		fmt.Scan(&strip)
		if strip == "biru" {
			fmt.Println("Lepaskan ketika hitung mundur ada angka 4 di posisi mana pun")
		} else if strip == "kuning" {
			fmt.Println("Lepaskan ketika hitung mundur ada angka 5 di posisi mana pun")
		} else {
			fmt.Println("Lepaskan ketika hitung mundur ada angka 1 di posisi mana pun")
		}
	} else {
		fmt.Println("TEKAN dan LANGSUNG LEPASKAN tombolnya.")
	}
}