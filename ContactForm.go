package main

import (
	"fmt"
	"html/template"
	"net/http"
)

type ContactData struct {
	Name    string
	Email   string
	Message string
}

func main() {

	// Route for form (GET + POST)
	http.HandleFunc("/", contactForm)

	fmt.Println("Server started at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func contactForm(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodPost {

		// Collect form data
		data := ContactData{
			Name:    r.FormValue("name"),
			Email:   r.FormValue("email"),
			Message: r.FormValue("message"),
		}

		// Show submitted data
		tmpl := `
		<h2>Contact Form Submitted</h2>
		<p><b>Name:</b> {{.Name}}</p>
		<p><b>Email:</b> {{.Email}}</p>
		<p><b>Message:</b> {{.Message}}</p>
		<br><a href="/">Go Back</a>
		`

		t := template.Must(template.New("result").Parse(tmpl))
		t.Execute(w, data)

		return
	}

	// Display the form
	form := `
	<!DOCTYPE html>
	<html>
	<head>
		<title>Contact Form</title>
	</head>
	<body>
		<h2>Contact Us</h2>
		<form method="POST" action="/">
			<label>Name:</label><br>
			<input type="text" name="name" required><br><br>

			<label>Email:</label><br>
			<input type="email" name="email" required><br><br>

			<label>Message:</label><br>
			<textarea name="message" rows="4" cols="30" required></textarea><br><br>

			<button type="submit">Submit</button>
		</form>
	</body>
	</html>
	`

	fmt.Fprint(w, form)
}
