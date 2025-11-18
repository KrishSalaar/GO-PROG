package main

import "fmt"

func main() {
    var n int
    fmt.Print("Enter number of elements: ")
    fmt.Scan(&n)

    arr := make([]int, n)
    fmt.Println("Enter array elements:")
    for i := 0; i < n; i++ {
        fmt.Scan(&arr[i])
    }

    unique := []int{}
    seen := make(map[int]bool)

    for _, v := range arr {
        if !seen[v] {
            unique = append(unique, v)
            seen[v] = true
        }
    }

    fmt.Println("Array after removing duplicates:", unique)
}
