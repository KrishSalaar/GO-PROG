package person

// Struct must start with a capital letter to be exported
type Person struct {
    Name string
    Age  int
}

// Exported function to print details
func (p Person) Info() string {
    return "Name: " + p.Name + ", Age: " + fmt.Sprint(p.Age)
}
