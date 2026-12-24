package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/archive"
	"app/handlers/dashboard"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/users"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/greeting", func(r *web.Request) *web.Response {
		return web.Text("Hello World")
	})
	route.Get("/archive/{year?}/{month?}", archive.Show)
	route.Get("/users/{user}", users.Show).Where("user", routing.Number).Name("users.show")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})

	// admin := route.Prefix("/admin").Middleware(auth.Authenticate{})
	// admin.Get("/", dashboard.Show)
	// admin.Get("/billing", billing.Show).Middleware(auth.RequireVerifiedEmail{})
	// Route::prefix('admin')->middleware('auth')->group(function () {
  //   Route::get('/', [DashboardController::class, 'show']);
  //   Route::get('/billing', [BillingController::class, 'show'])->middleware('verified');
	// });
	// route.Prefix("/admin").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
	// 	route.Get("/", dashboard.Show)
	// 	route.Get("/billing", billing.Show).Middleware(auth.RequireVerifiedEmail{})
	// })
}
