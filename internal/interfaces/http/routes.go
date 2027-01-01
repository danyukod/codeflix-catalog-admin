package http

import (
	stdhttp "net/http"

	"github.com/danyukod/codeflix-catalog-admin/docs"
	graphqlinterface "github.com/danyukod/codeflix-catalog-admin/internal/interfaces/graphql"
	categorycontroller "github.com/danyukod/codeflix-catalog-admin/internal/interfaces/http/controller/category"
)

func NewRouter(controller *categorycontroller.Controller, graphqlServers ...*graphqlinterface.Server) stdhttp.Handler {
	mux := stdhttp.NewServeMux()
	mux.HandleFunc("GET /docs", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(docs.SwaggerUIHTML)
	})
	mux.HandleFunc("GET /openapi.yaml", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		_, _ = w.Write(docs.OpenAPIYAML)
	})
	mux.HandleFunc("GET /categories", controller.List)
	mux.HandleFunc("POST /categories", controller.Create)
	mux.HandleFunc("GET /categories/{id}", controller.Get)
	mux.HandleFunc("PUT /categories/{id}", controller.Replace)
	mux.HandleFunc("PATCH /categories/{id}", controller.Patch)
	mux.HandleFunc("DELETE /categories/{id}", controller.Delete)
	if len(graphqlServers) > 0 && graphqlServers[0] != nil {
		mux.Handle("POST /graphql", graphqlServers[0])
	}
	return mux
}
