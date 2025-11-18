package main

import "fmt"

func isPrime(n int) bool {
    if n <= 1 {
        return false
    }
    if n == 2 {
        return true
    }
    if n%2 == 0 {
        return false
    }

    for i := 3; i*i <= n; i += 2 {
        if n%i == 0 {
            return false
        }
    }
    return true
}

func main() {
    var n int
    fmt.Print("Enter a number: ")
    fmt.Scan(&n)

    if isPrime(n) {
        fmt.Println(n, "is a prime number")
    } else {
        fmt.Println(n, "is not a prime number")
    }
}
