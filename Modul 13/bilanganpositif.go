package main
import "fmt"
func main() {
	var bilangan int
	for selesai := false; !selesai; {
		fmt.Scan(&bilangan)
		selesai = bilangan > 0
	}
	fmt.Printf("%d adalah bilangan bulat positif\n", bilangan)
}

/*
program BilanganPositif
kamus
    bilangan : integer
algoritma
    repeat
        input(bilangan)
    until bilangan > 0
    output(bilangan, "adalah bilangan bulat positif")
endprogram
*/
