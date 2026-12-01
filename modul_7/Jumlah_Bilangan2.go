//program jumlahanVersi2
//kamus
//	x, y, n : integer
// 	S : real
//algoritma
//	input(x, y)
//	n <- (y - x) + 1
//	S <- (n * (x + y)) / 2
//	output(S)
//endprogram

package main
import "fmt"
func main() {
	var x, y, n int
	var S float64
	fmt.Scan(&x, &y)
	n = (y - x) + 1
	S = float64(n * (x + y)) / 2
	fmt.Println(S)
}