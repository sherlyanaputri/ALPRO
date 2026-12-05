// program modulUrutanKabel
// kamus :
//   cMerah, cBiru, cHitam : integer   (hitungan kemunculan kumulatif)
//   warna, tujuan         : string    (warna kabel, terhubung ke A/B/C)
//   tabel                 : string tiap kemunculan berisi huruf yang boleh dipotong
// algoritma :
//   cMerah, cBiru, cHitam <- 0
//   repeat
//       Input(warna, tujuan)
//       if warna = merah then cMerah <- cMerah + 1, ambil tabelMerah[cMerah]
//       else if warna = biru then cBiru <- cBiru + 1, ambil tabelBiru[cBiru]
//       else if warna = hitam then cHitam <- cHitam + 1, ambil tabelHitam[cHitam]
//       endif
//       if tujuan ada di tabel then Output("POTONG")
//       else Output("JANGAN potong")
//       endif
//   until warna = selesai
// endprogram

package main
import (
	"bufio"
	"fmt"
	"os"
	"strings"
)
func baca(r *bufio.Reader) string {
	s, _ := r.ReadString('\n')
	return strings.TrimSpace(s)
}
func main() {
	reader := bufio.NewReader(os.Stdin)
	tabelMerah := []string{"C", "B", "A", "AC", "B", "AC", "ABC", "AB", "B"}
	tabelBiru := []string{"B", "AC", "B", "A", "B", "BC", "C", "AC", "A"}
	tabelHitam := []string{"ABC", "AC", "B", "AC", "B", "BC", "AB", "C", "C"}
	cMerah, cBiru, cHitam := 0, 0, 0
	fmt.Println("Ketik: <warna> <tujuan A/B/C>, contoh: merah C")
	fmt.Println("Ketik 'selesai' untuk berhenti. Hitungan berlanjut antar panel.")
	for {
		fmt.Print("\nKabel: ")
		in := baca(reader)
		if strings.ToLower(in) == "selesai" {
			break
		}
		f := strings.Fields(strings.ToLower(in))
		if len(f) != 2 {
			fmt.Println("Format: warna tujuan")
			continue
		}
		warna := f[0]
		tujuan := strings.ToUpper(f[1])
		izin := ""
		if warna == "merah" {
			if cMerah >= 9 {
				fmt.Println("Kabel merah sudah melebihi 9")
				continue
			}
			izin = tabelMerah[cMerah]
			cMerah++
			fmt.Printf("(merah ke-%d) ", cMerah)
		} else if warna == "biru" {
			if cBiru >= 9 {
				fmt.Println("Kabel biru sudah melebihi 9")
				continue
			}
			izin = tabelBiru[cBiru]
			cBiru++
			fmt.Printf("(biru ke-%d) ", cBiru)
		} else if warna == "hitam" {
			if cHitam >= 9 {
				fmt.Println("Kabel hitam sudah melebihi 9")
				continue
			}
			izin = tabelHitam[cHitam]
			cHitam++
			fmt.Printf("(hitam ke-%d) ", cHitam)
		} else {
			fmt.Println("Warna harus merah/biru/hitam")
			continue
		}
		if strings.Contains(izin, tujuan) {
			fmt.Println("POTONG")
		} else {
			fmt.Println("JANGAN potong")
		}
	}
}