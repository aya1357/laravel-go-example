package users

import (
	"fmt"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	return web.Text(fmt.Sprintf("User %d", id))
}
