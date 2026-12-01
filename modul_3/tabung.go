package main
import (
	"fmt"
	"math"
)
type tabung struct {
	jari2, tinggi float64
	luas, volume  float64
}
func main() {
	var t tabung
	fmt.Scan(&t.jari2, &t.tinggi)
	t.luas = 2 * math.Pi * t.jari2 * t.tinggi
	t.volume = math.Pi * t.jari2 * t.jari2 * t.tinggi
	fmt.Printf("%.2f\n%.2f\n", t.luas, t.volume)
}