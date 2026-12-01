//program cekSuhu
//kamus
//	suhu : real/float
//algoritma
//	input(suhu)
//	if suhu >= 28 then
//		output("Suhu udara panas")
//	endif
//endprogram
package main
import "fmt"
func main() {
	var suhu float64
	fmt.Scan(&suhu)
	if suhu >= 28 {
		fmt.Println("Suhu udara panas")
	}
}