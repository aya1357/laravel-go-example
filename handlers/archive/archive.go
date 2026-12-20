package archive

import (
	"go.laravel.com/web"
)

// route.Get("/archive/{year?}/{month?}", archive.Show)
func Show(r *web.Request) *web.Response {
	year := r.PathValue("year")
	if year == "" {
		return web.Text("All archives")
	}
	return web.Text("Archove for " + year + ", month " + r.PathValue("month"))
}
