//     1
//    1 2
//   1 2 3
//  1 2 3 4
// 1 2 3 4 5

package main

import "fmt"

func main() {
    var n int
    fmt.Print("Enter number of rows: ")
    fmt.Scan(&n)

    for i := 1; i <= n; i++ {
        for s := 1; s <= n-i; s++ {
            fmt.Print(" ")
        }
        for j := 1; j <= i; j++ {
            fmt.Print(j, " ")
        }
        fmt.Println()
    }
}

//     1
//    2 2
//    3 3 3
//   4 4 4 4
//  5 5 5 5 5

// package main

// import "fmt"

// func main() {
//     var n int
//     fmt.Print("Enter rows: ")
//     fmt.Scan(&n)

//     for i := 1; i <= n; i++ {
//         for s := 1; s <= n-i; s++ {
//             fmt.Print(" ")
//         }
//         for j := 1; j <= i; j++ {
//             fmt.Print(i, " ")
//         }
//         fmt.Println()
//     }
// }

