package main

import (
    "fmt"
    "myapp/person"   // import the local package
)

func main() {
    // Create a variable of imported struct
    p := person.Person{
        Name: "John",
        Age:  30,
    }

    // Print struct fields
    fmt.Println("Person Name:", p.Name)
    fmt.Println("Person Age:", p.Age)

    // Call method from the imported package
    fmt.Println(p.Info())
}


// To export a struct or function in Go, its name must start with a capital letter

// How to Run

// Go to the root folder (myapp)

// Run:

// go mod init myapp
// go run .