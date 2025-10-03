package categoriescontroller

import (
	"go-web-native/pkg"
	"net/http"
)

func Index(w http.ResponseWriter, r *http.Request) {
	pkg.Render(w, "category/index", nil)
}

func Add(w http.ResponseWriter, r *http.Request) {

}

func Edit(w http.ResponseWriter, r *http.Request) {

}

func Delete(w http.ResponseWriter, r *http.Request) {

}
