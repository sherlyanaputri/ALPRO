package main
import "fmt"
func main() {
	var bilangan int
	var teks string
	fmt.Scan(&bilangan)
	teks = "bukan positif"
	if bilangan > 0 {
		teks = "positif"
	}
	fmt.Println(teks)
}

//program bilanganPositif
//kamus
//	bilangan : integer
//	teks : string
//algoritma
//	input(bilangan)
//	teks := "bukan positif"
// 	if bilangan > 0 then
// 		teks := "positif"
// 	endif
// 	output(teks)
//endprogram