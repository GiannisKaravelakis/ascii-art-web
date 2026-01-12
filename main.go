package main

import (
	"html/template"
	"net/http"
)

type PageData struct {
	Result string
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
	text := r.FormValue("text")
	flag := "standard"

	ascii := ToASCII(text, flag)

	tmpl.Execute(w, PageData{
		Result: "<pre>" + ascii + "</pre>",
	})
}
