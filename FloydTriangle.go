// 1
// 2 3
// 4 5 6
// 7 8 9 10

package main
import "fmt"

func main() {
    var n, num int
    fmt.Print("Rows: ")
    fmt.Scan(&n)

    num = 1
    for i := 1; i <= n; i++ {
        for j := 1; j <= i; j++ {
            fmt.Print(num, " ")
            num++
        }
        fmt.Println()
    }
}


