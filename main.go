package main

import (
	"html/template"
	"net/http"

	"ascii-art-web/internal/ascii"
)

type PageData struct {
	Input  string
	Output string
	Style  string
}

var tmpl = template.Must(template.ParseFiles("static/index.html"))

func main() {
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/ascii-art", handleASCII)

	http.ListenAndServe(":8080", nil)
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	tmpl.Execute(w, PageData{})
}

func handleASCII(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// add code to call the ascii transformation
	style := r.FormValue("style")
	input := r.FormValue("text")

	output := ascii.ToASCII(input, style)

	tmpl.Execute(w, PageData{
		Input:  input,
		Output: output,
		Style:  style,
	})
}
