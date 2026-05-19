package routes

import (
	"extensao-api/controller"
	"net/http"
)

var booksRoutes = []Routes{
	{
		URI:    "/books",
		Method: http.MethodPost,
		Func:   controller.HandleSearch,
	},
}
