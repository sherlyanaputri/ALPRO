package main
import "fmt"
func main() {
	type book struct {
		BookTitle   string
		Genre       string
		ReleaseYear int
		Rating      float64
	}
	var b1, b2 book
	fmt.Scan(&b1.BookTitle, &b2.BookTitle)
	fmt.Scan(&b1.Genre, &b2.Genre)
	fmt.Scan(&b1.ReleaseYear, &b2.ReleaseYear)
	fmt.Scan(&b1.Rating, &b2.Rating)
	fmt.Println("--- Book 1 ---")
	fmt.Println(b1.BookTitle)
	fmt.Println(b1.Genre)
	fmt.Println(b1.ReleaseYear)
	fmt.Println(b1.Rating)
	fmt.Println("--- Book 2 ---")
	fmt.Println(b2.BookTitle)
	fmt.Println(b2.Genre)
	fmt.Println(b2.ReleaseYear)
	fmt.Println(b2.Rating)
}