package main

import (
    "fmt"
    "math"
)

func main() {
    var n int
    fmt.Print("Enter number of values: ")
    fmt.Scan(&n)

    data := make([]float64, n)
    fmt.Println("Enter the numbers:")
    for i := 0; i < n; i++ {
        fmt.Scan(&data[i])
    }

    // Calculate mean
    sum := 0.0
    for _, v := range data {
        sum += v
    }
    mean := sum / float64(n)

    // Calculate sum of squared deviations
    sqSum := 0.0
    for _, v := range data {
        sqSum += math.Pow(v-mean, 2)
    }

    // Population SD
    populationSD := math.Sqrt(sqSum / float64(n))

    // Sample SD (n-1)
    sampleSD := math.Sqrt(sqSum / float64(n-1))

    fmt.Printf("Mean = %.4f\n", mean)
    fmt.Printf("Population Standard Deviation = %.4f\n", populationSD)
    fmt.Printf("Sample Standard Deviation = %.4f\n", sampleSD)
}
