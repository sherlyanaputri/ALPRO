package main
import "fmt"
func main() {
	var belanja, diskon, potongan, total int
	fmt.Scan(&belanja, &diskon)
	potongan = belanja * diskon / 100
	total = belanja - potongan
	fmt.Println(total)
}