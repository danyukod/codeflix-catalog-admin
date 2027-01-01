package graphql

import (
	"fmt"

	"github.com/graphql-go/graphql"

	"github.com/danyukod/codeflix-catalog-admin/internal/application"
	createcategory "github.com/danyukod/codeflix-catalog-admin/internal/application/category/create"
	deletecategory "github.com/danyukod/codeflix-catalog-admin/internal/application/category/delete"
	getcategory "github.com/danyukod/codeflix-catalog-admin/internal/application/category/retrieve/get"
	listcategory "github.com/danyukod/codeflix-catalog-admin/internal/application/category/retrieve/list"
	updatecategory "github.com/danyukod/codeflix-catalog-admin/internal/application/category/update"
	"github.com/danyukod/codeflix-catalog-admin/internal/domain/pagination"
)

func newSchema(services Services) (graphql.Schema, error) {
	timeScalar := graphql.NewScalar(graphql.ScalarConfig{
		Name:      "Time",
		Serialize: func(value any) any { return fmt.Sprint(value) },
	})

	categoryFields := graphql.Fields{
		"id":          &graphql.Field{Type: graphql.NewNonNull(graphql.ID)},
		"name":        &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"description": &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"isActive":    &graphql.Field{Type: graphql.NewNonNull(graphql.Boolean)},
		"createdAt":   &graphql.Field{Type: graphql.NewNonNull(timeScalar)},
		"updatedAt":   &graphql.Field{Type: graphql.NewNonNull(timeScalar)},
		"deletedAt":   &graphql.Field{Type: timeScalar},
	}
	categoryType := graphql.NewObject(graphql.ObjectConfig{Name: "Category", Fields: categoryFields})
	pageType := graphql.NewObject(graphql.ObjectConfig{
		Name: "CategoryPage",
		Fields: graphql.Fields{
			"items":       &graphql.Field{Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(categoryType)))},
			"currentPage": &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"perPage":     &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
			"total":       &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
		},
	})
	createInput := graphql.NewInputObject(graphql.InputObjectConfig{
		Name: "CreateCategoryInput",
		Fields: graphql.InputObjectConfigFieldMap{
			"name":        &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
			"description": &graphql.InputObjectFieldConfig{Type: graphql.String},
			"isActive":    &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.Boolean)},
		},
	})
	updateInput := graphql.NewInputObject(graphql.InputObjectConfig{
		Name: "UpdateCategoryInput",
		Fields: graphql.InputObjectConfigFieldMap{
			"id":          &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.ID)},
			"name":        &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
			"description": &graphql.InputObjectFieldConfig{Type: graphql.String},
			"isActive":    &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.Boolean)},
		},
	})

	query := graphql.NewObject(graphql.ObjectConfig{Name: "Query", Fields: graphql.Fields{
		"category":   &graphql.Field{Type: categoryType, Args: graphql.FieldConfigArgument{"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)}}, Resolve: getCategoryResolver(services.Get)},
		"categories": &graphql.Field{Type: graphql.NewNonNull(pageType), Args: categoryListArgs(), Resolve: listCategoryResolver(services.List)},
	}})
	mutation := graphql.NewObject(graphql.ObjectConfig{Name: "Mutation", Fields: graphql.Fields{
		"createCategory": &graphql.Field{Type: graphql.NewNonNull(categoryType), Args: graphql.FieldConfigArgument{"input": &graphql.ArgumentConfig{Type: graphql.NewNonNull(createInput)}}, Resolve: createCategoryResolver(services.Create)},
		"updateCategory": &graphql.Field{Type: graphql.NewNonNull(categoryType), Args: graphql.FieldConfigArgument{"input": &graphql.ArgumentConfig{Type: graphql.NewNonNull(updateInput)}}, Resolve: updateCategoryResolver(services.Update)},
		"deleteCategory": &graphql.Field{Type: graphql.NewNonNull(graphql.Boolean), Args: graphql.FieldConfigArgument{"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)}}, Resolve: deleteCategoryResolver(services.Delete)},
	}})
	return graphql.NewSchema(graphql.SchemaConfig{Query: query, Mutation: mutation})
}

func categoryListArgs() graphql.FieldConfigArgument {
	return graphql.FieldConfigArgument{
		"page": &graphql.ArgumentConfig{Type: graphql.Int}, "perPage": &graphql.ArgumentConfig{Type: graphql.Int},
		"terms": &graphql.ArgumentConfig{Type: graphql.String}, "sort": &graphql.ArgumentConfig{Type: graphql.String},
		"direction": &graphql.ArgumentConfig{Type: graphql.String},
	}
}

func categoryMap(id, name, description string, active bool, createdAt, updatedAt any, deletedAt any) map[string]any {
	return map[string]any{"id": id, "name": name, "description": description, "isActive": active, "createdAt": createdAt, "updatedAt": updatedAt, "deletedAt": deletedAt}
}

func createCategoryResolver(uc application.UseCase[*createcategory.CategoryCommand, *createcategory.CategoryOutput]) graphql.FieldResolveFn {
	return func(p graphql.ResolveParams) (any, error) {
		input := p.Args["input"].(map[string]any)
		var command createcategory.CategoryCommand
		output, err := uc.Execute(contextFromResolve(p), command.With(input["name"].(string), stringValue(input, "description"), input["isActive"].(bool)))
		if err != nil {
			return nil, err
		}
		return categoryMap(output.GetId().GetValue(), output.GetName(), output.GetDescription(), output.IsActive(), output.GetCreatedAt(), output.GetUpdatedAt(), output.GetDeletedAt()), nil
	}
}

func getCategoryResolver(uc application.UseCase[*getcategory.CategoryCommand, *getcategory.CategoryOutput]) graphql.FieldResolveFn {
	return func(p graphql.ResolveParams) (any, error) {
		var command getcategory.CategoryCommand
		output, err := uc.Execute(contextFromResolve(p), command.With(p.Args["id"].(string)))
		if err != nil {
			return nil, err
		}
		return categoryMap(output.GetId().GetValue(), output.GetName(), output.GetDescription(), output.IsActive(), output.GetCreatedAt(), output.GetUpdatedAt(), output.GetDeletedAt()), nil
	}
}

func listCategoryResolver(uc application.UseCase[*listcategory.CategoryCommand, pagination.Pagination[listcategory.CategoryOutput]]) graphql.FieldResolveFn {
	return func(p graphql.ResolveParams) (any, error) {
		page, perPage := intValue(p.Args, "page", 1), intValue(p.Args, "perPage", 10)
		var command listcategory.CategoryCommand
		output, err := uc.Execute(contextFromResolve(p), command.With(page, perPage, stringValue(p.Args, "terms"), stringValue(p.Args, "sort"), stringValue(p.Args, "direction")))
		if err != nil {
			return nil, err
		}
		items := make([]map[string]any, 0, len(output.Items))
		for _, item := range output.Items {
			items = append(items, categoryMap(item.GetId().GetValue(), item.GetName(), item.GetDescription(), item.IsActive(), item.GetCreatedAt(), item.GetUpdatedAt(), item.GetDeletedAt()))
		}
		return map[string]any{"items": items, "currentPage": output.CurrentPage, "perPage": output.PerPage, "total": output.Total}, nil
	}
}

func updateCategoryResolver(uc application.UseCase[*updatecategory.CategoryCommand, *updatecategory.CategoryOutput]) graphql.FieldResolveFn {
	return func(p graphql.ResolveParams) (any, error) {
		input := p.Args["input"].(map[string]any)
		var command updatecategory.CategoryCommand
		output, err := uc.Execute(contextFromResolve(p), command.With(input["id"].(string), input["name"].(string), stringValue(input, "description"), input["isActive"].(bool)))
		if err != nil {
			return nil, err
		}
		return categoryMap(output.GetId().GetValue(), output.GetName(), output.GetDescription(), output.IsActive(), output.GetCreatedAt(), output.GetUpdatedAt(), output.GetDeletedAt()), nil
	}
}

func deleteCategoryResolver(uc application.UnitUseCase[*deletecategory.CategoryCommand]) graphql.FieldResolveFn {
	return func(p graphql.ResolveParams) (any, error) {
		var command deletecategory.CategoryCommand
		if err := uc.Execute(contextFromResolve(p), command.With(p.Args["id"].(string))); err != nil {
			return nil, err
		}
		return true, nil
	}
}

func stringValue(values map[string]any, key string) string {
	value, _ := values[key].(string)
	return value
}
func intValue(values map[string]any, key string, fallback int) int {
	value, ok := values[key].(int)
	if !ok || value == 0 {
		return fallback
	}
	return value
}
