package homecontroller

import (
	"go-web-native/pkg"
	"net/http"
)

func Welcome(w http.ResponseWriter, r *http.Request) {
	pkg.Render(w, "home/index", nil)
}
