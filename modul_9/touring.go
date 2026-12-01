package main
import "fmt"
func main() {
	var n, motor int
	fmt.Scan(&n)
	motor = n / 2
	if n%2 == 1 {
		motor = motor + 1
	}
	fmt.Println(motor)
}

//program motor
//kamus
//	n, motor : integer
//algoritma
//	input(n)
//	motor := n div 2
//	if n mod 2 == 1 then
//		motor := motor + 1
//	endif
//	output(motor)
//endprogram