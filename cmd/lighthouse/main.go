package main

import (
	"log"
	"net/http"
	"html/template"

	"github.com/seran/lighthouse/web"
)

func handler(w http.ResponseWriter, r *http.Request) {
	tpl := template.Must(template.ParseFiles("web/templates/index.html"))
	_ = tpl.Execute(w, nil)
}

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServerFS(web.FS())))
	http.HandleFunc("/", handler)

	log.Fatal(http.ListenAndServe(":5454", nil))
}