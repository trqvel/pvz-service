package http

import (
	"net/http"
	"path"
)

const (
	swaggerRoot = "api/swagger"
	specFile    = "apidocs.swagger.json"
)

func SwaggerHandler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		http.ServeFile(w, r, path.Join(swaggerRoot, specFile))
	})

	mux.HandleFunc("/swagger-ui/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		http.ServeFile(w, r, path.Join(swaggerRoot, specFile))
	})

	mux.HandleFunc("/swagger-ui/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/swagger-ui/" {
			http.ServeFile(w, r, path.Join(swaggerRoot, "swagger-ui", "index.html"))
			return
		}
		http.StripPrefix("/swagger-ui/", http.FileServer(http.Dir(path.Join(swaggerRoot, "swagger-ui")))).ServeHTTP(w, r)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger-ui/index.html?url=/swagger.json", http.StatusFound)
	})

	return mux
}
