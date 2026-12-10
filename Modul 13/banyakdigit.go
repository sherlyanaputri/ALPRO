package main
import "fmt"
func main() {
	var x, banyak int
	fmt.Scan(&x)
	for selesai := false; !selesai; {
		x = x / 10
		banyak++
		selesai = x == 0
	}
	fmt.Println(banyak)
}

/*
program BanyakDigit
kamus
    x, banyak : integer
algoritma
    input(x)
    banyak = 0
    repeat
        x = x div 10
        banyak = banyak + 1
    until x == 0
    output(banyak)
endprogram
*/