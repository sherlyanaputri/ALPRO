package main
import "fmt"
func main() {
	var bilangan int
	var hasil bool
	fmt.Scan(&bilangan)
	hasil = bilangan%2 == 0 && bilangan < 0
	fmt.Println(hasil)
}

//program genapNegatif
//kamus
//	bilangan : integer
//	hasil : boolean
//algoritma
//	input(bilangan)
//	hasil := (bilangan mod 2 == 0) AND (bilangan < 0)
//	output(hasil)
//endprogram