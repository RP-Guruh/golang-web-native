package pkg

import (
	"html/template"
	"net/http"
)

func Render(w http.ResponseWriter, view string, data map[string]interface{}) {
	if data == nil {
		data = make(map[string]interface{})
	}

	t, err := template.ParseFiles("views/layout.html", "views/partials/navbar.html", "views/"+view+".html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// render layout
	err = t.ExecuteTemplate(w, "layout.html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
