package main
import "fmt"
func main() {
	var x, y int
	fmt.Scan(&x, &y)
	for selesai := false; !selesai; {
		x = x - y
		fmt.Println(x)
		selesai = x <= 0
	}
	fmt.Println(x == 0)
}

/*
program Kelipatan
kamus
    x, y : integer
algoritma
    input(x, y)
    repeat
        x = x - y
        output(x)
    until x <= 0
    output(x == 0)
endprogram
*/
