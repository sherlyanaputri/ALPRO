package main
import "fmt"
func main() {
	var x, y int
	var xFaktorY, yFaktorX bool
	fmt.Scan(&x, &y)
	xFaktorY = y%x == 0
	yFaktorX = x%y == 0
	fmt.Println(xFaktorY, yFaktorX)
}

//program faktorDuaBilangan
//kamus
//	x, y : integer
//	xFaktorY, yFaktorX : boolean
//algoritma
//	input(x, y)
//	xFaktorY := y mod x == 0
//	yFaktorX := x mod y == 0
//	output(xFaktorY, yFaktorX)
//endprogram