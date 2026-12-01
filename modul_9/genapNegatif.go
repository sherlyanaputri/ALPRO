package main
import "fmt"
func main() {
	var bilangan int
	var teks string
	fmt.Scan(&bilangan)
	teks = "bukan"
		if bilangan%2 == 0 && bilangan < 0 {
			teks = "genap negatif"
		}
	fmt.Println(teks)
}

//program genapNegatif
//kamus
//	bilangan : integer
//	teks : string
//algoritma
//	input(bilangan)
//	teks := "bukan"
//	if bilangan mod 2 == 0 AND bilangan < 0 then
//		teks := "genap negatif"
//	endif
//	output(teks)
//endprogram