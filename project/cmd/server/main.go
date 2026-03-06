package main

import (
	"fmt"
	"net/http"
)

func formHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, `
		<html>
		<body>
			<form action="/greet" method="POST">
				<label>Enter your name:</label>
				<input type="text" name="username"/>
				<input type="submit" value="Submit"/>
			</form>
		</body>
		</html>
	`)
}

func greetHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println(r.Method, r.URL.Path)
	if r.Method == http.MethodPost {
	name := r.FormValue("username")
	fmt.Fprintf(w, `<html><body>Hi %s<br></body></html>`, name)
	}else {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	http.Handle("/", logger(http.HandlerFunc(formHandler)))
	http.Handle("/greet", logger(http.HandlerFunc(greetHandler)))
	//new comment to test hot reload functionality of the server
	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}