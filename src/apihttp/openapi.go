package apihttp

import (
	"embed"
	"log"
	"net/http"
)

//go:embed openapi.yaml
var openAPIFS embed.FS

func OpenAPIHandler(w http.ResponseWriter, r *http.Request) {
	data, err := openAPIFS.ReadFile("openapi.yaml")
	if err != nil {
		log.Fatal(err)
	}

	w.Header().Set("Content-Type", "application/yaml")
	w.Write(data)
}
