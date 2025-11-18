package main

import (
    "fmt"
)

func main() {
    var str string
    fmt.Print("Enter a string: ")
    fmt.Scan(&str)

    // Reverse the string
    rev := ""
    for i := len(str) - 1; i >= 0; i-- {
        rev += string(str[i])
    }

    if str == rev {
        fmt.Println(str, "is a palindrome")
    } else {
        fmt.Println(str, "is not a palindrome")
    }
}
