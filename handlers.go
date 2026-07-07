package main

import (
	"html/template"
	"log"
	"net/http"
)

type PageData struct {
	Result string
}

func home(w http.ResponseWriter, r *http.Request) {

	log.Println("PATH:", r.URL.Path)

	if r.URL.Path != "/" {
		NotFound(w)
		return
	}
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		InternalServerError(w)
		return
	}
	if r.Method == http.MethodGet {
		tmpl.Execute(w, r)
		return
	}

	str := r.FormValue("text")
	if str == ""{
		BadRequest(w)
		return
	}
	banner := r.FormValue("banner")
	path := "banners/" + banner + ".txt"
	result, err := Transform(str, path)
	log.Printf("Banner = %q\n", banner)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	data := PageData{
		Result: result,
	}

	tmpl.Execute(w, data)

}
