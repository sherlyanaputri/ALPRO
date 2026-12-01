package main
import "fmt"
func main() {
	var kadarPH float64
	fmt.Scan(&kadarPH)
	switch {
	case kadarPH >= 6.5 && kadarPH <= 8.6 :
		fmt.Println("Air Layak Minum")
	case (kadarPH < 6.5 || kadarPH > 8.6) && (kadarPH >= 0 && kadarPH <= 14) :
		fmt.Println("Air Tidak Layak Minum")
	default:
		fmt.Println("Kadar PH air tidak sesuai")
	}
}

/* 
program KadarPH
kamus
	kadarPH : real
algoritma
	input(kadarPH)
	if kadarPH >= 6.5 and kadarPH <= 8.6 then
		output("Air Layak Minum")
	else if (kadarPH < 6.5 or kadarPH > 8.6) and (kadarPH >= 0 and kadarPH <= 14) then
		output("Air Tidak Layak Minum")
	else
		output("Kadar PH Tidak Sesuai")
	endif
endprogram
*/