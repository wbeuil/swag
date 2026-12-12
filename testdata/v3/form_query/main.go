package main

import "net/http"

// ListQuery is bound from the query string.
type ListQuery struct {
	Search string `form:"q"`
	Page   int    `form:"pageNumber"`
}

// @title Swagger Example API
// @version 1.0
func main() {}

// List godoc
//
//	@param		query	query	ListQuery	false	"Filters"
//	@success	204
//	@router		/items [get]
func List(w http.ResponseWriter, r *http.Request) {}
