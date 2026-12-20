package health

import "go.laravel.com/web"

type Health struct {
	Status string `json:"status"`
	Version string `json:"version"`
}

func Show(r *web.Request) *web.Response {
	return web.JSON(Health{Status: "ok", Version: "1.0.0"})
}
