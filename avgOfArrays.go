package main

import "fmt"

func main() {
    var n int
    fmt.Print("Enter number of elements: ")
    fmt.Scan(&n)

    // Create array / slice
    arr := make([]float64, n)

    fmt.Println("Enter the numbers:")
    for i := 0; i < n; i++ {
        fmt.Scan(&arr[i])
    }

    // Calculate sum
    sum := 0.0
    for _, value := range arr {
        sum += value
    }

    // Calculate average
    avg := sum / float64(n)

    fmt.Printf("Average = %.2f\n", avg)
}
