package main

import (
    "fmt"
    "strings"
)

func main() {

    str := "Hello GoLang!"

    // 1. Contains()
    fmt.Println("Contains 'Go'? :", strings.Contains(str, "Go"))
    fmt.Println("Contains 'Java'? :", strings.Contains(str, "Java"))

    // 2. ContainsAny()
    fmt.Println("Contains any of 'abc'? :", strings.ContainsAny(str, "abc"))
    fmt.Println("Contains any of 'xyz'? :", strings.ContainsAny(str, "xyz"))

    // 3. Count()
    fmt.Println("Count of 'l' :", strings.Count(str, "l"))
    fmt.Println("Count of 'o' :", strings.Count(str, "o"))

    // 4. EqualFold() - Case-insensitive comparison
    fmt.Println("EqualFold('HELLO GOLANG!', 'Hello GoLang!') :",
        strings.EqualFold("HELLO GOLANG!", str))

    fmt.Println("EqualFold('Hello', 'Hi') :",
        strings.EqualFold("Hello", "Hi"))
}
