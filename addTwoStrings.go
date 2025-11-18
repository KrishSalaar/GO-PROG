package main

import "fmt"

func main() {
    var str1, str2 string

    fmt.Print("Enter first string: ")
    fmt.Scanln(&str1)

    fmt.Print("Enter second string: ")
    fmt.Scanln(&str2)

    // Addition of strings = Concatenation
    result := str1 + str2

    fmt.Println("Concatenated String:", result)
}
