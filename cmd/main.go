package main

import (
	"fmt"
	"html/template"
	"net/http"

	"ascii-art-web/internal/ascii"
)

type PageData struct {
	Input  string
	Output string
	Style  string
	Error  string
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

	style := r.FormValue("style")
	input := r.FormValue("text")

	if err := validateInput(input); err != nil {
		tmpl.Execute(w, PageData{
			Input: input,
			Style: style,
			Error: err.Error(),
		})
		return
	}

	output := ascii.ToASCII(input, style)

	tmpl.Execute(w, PageData{
		Input:  input,
		Output: output,
		Style:  style,
	})
}

func validateInput(s string) error {
	for _, ch := range s {
		if ch == '\r' || ch == '\n' {
			continue
		}
		if ch < ' ' || ch > '~' {
			return fmt.Errorf("Invalid character: %q", ch)
		}
	}
	return nil
}
