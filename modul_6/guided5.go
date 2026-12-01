package main
import "fmt"
func main() {
    const pi float64 = 3.141592653589793
    var n, i int
    var r, t, volume float64
    fmt.Scan(&n)
    for i = 1; i <= n; i++ {
        fmt.Scan(&r, &t)
        volume = pi * r * r * t / 3
        fmt.Println(volume)
    }
}