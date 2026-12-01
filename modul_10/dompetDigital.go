//program cekSaldo
//kamus
//	s, p : integer
//algoritma
//	input(s, p)
//	if (s >= 0 and s <= 1000000) and (p >= 0 and p <= 1000000) then
//		if s >= p then
//			output("Pembayaran Berhasil")
//		else
//			output("Saldo Tidak Cukup")
//		endif
//	endif
//endprogram

package main
import "fmt"
func main() {
	var s, p int
	fmt.Scan(&s, &p)
	if (s >= 0 && s <= 1000000) && (p >= 0 && p <= 1000000) {
		if s >= p {
			fmt.Print("Pembayaran Berhasil")
		} else if s == p {
			fmt.Print("Saldo Anda Pas")
		} else {
			fmt.Print("Saldo Tidak Cukup")
		}
	}
}
//cek lagi ada yang salah