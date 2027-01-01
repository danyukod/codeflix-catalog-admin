package graphql

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/graphql-go/graphql"

	"github.com/danyukod/codeflix-catalog-admin/internal/application"
	createcategory "github.com/danyukod/codeflix-catalog-admin/internal/application/category/create"
	deletecategory "github.com/danyukod/codeflix-catalog-admin/internal/application/category/delete"
	getcategory "github.com/danyukod/codeflix-catalog-admin/internal/application/category/retrieve/get"
	listcategory "github.com/danyukod/codeflix-catalog-admin/internal/application/category/retrieve/list"
	updatecategory "github.com/danyukod/codeflix-catalog-admin/internal/application/category/update"
	"github.com/danyukod/codeflix-catalog-admin/internal/domain/pagination"
)

type Services struct {
	Create application.UseCase[*createcategory.CategoryCommand, *createcategory.CategoryOutput]
	List   application.UseCase[*listcategory.CategoryCommand, pagination.Pagination[listcategory.CategoryOutput]]
	Get    application.UseCase[*getcategory.CategoryCommand, *getcategory.CategoryOutput]
	Update application.UseCase[*updatecategory.CategoryCommand, *updatecategory.CategoryOutput]
	Delete application.UnitUseCase[*deletecategory.CategoryCommand]
}

type Server struct {
	schema graphql.Schema
}

func NewServer(services Services) (*Server, error) {
	schema, err := newSchema(services)
	if err != nil {
		return nil, err
	}
	return &Server{schema: schema}, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		Query         string         `json:"query"`
		OperationName string         `json:"operationName"`
		Variables     map[string]any `json:"variables"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid GraphQL request", http.StatusBadRequest)
		return
	}

	result := graphql.Do(graphql.Params{
		Schema:         s.schema,
		RequestString:  request.Query,
		OperationName:  request.OperationName,
		VariableValues: request.Variables,
		Context:        r.Context(),
	})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func contextFromResolve(p graphql.ResolveParams) context.Context {
	if p.Context != nil {
		return p.Context
	}
	return context.Background()
}
