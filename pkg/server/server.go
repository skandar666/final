package server

import (
	"log"
	"net/http"
)

const port = ":7540"

func StartServ() error {
	webDir := "./web"

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, webDir+"/index.html")
			return
		}
		http.ServeFile(w, r, webDir+r.URL.Path)
	})

	log.Printf("The server is running on http://localhost%s", port)
	return http.ListenAndServe(port, nil)
}
