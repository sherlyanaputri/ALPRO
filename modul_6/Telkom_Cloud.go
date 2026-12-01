package main
import "fmt"
func main() {
    var n, k, i int
    fmt.Scan(&n)
    for k = 1; k <= n; k++ {
        i = n - k + 1
        fmt.Println("Request", k, "diproses dengan prioritas", i)
    }
}