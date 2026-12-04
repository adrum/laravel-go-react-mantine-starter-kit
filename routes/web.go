package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/passwordconfirmations"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/profile"
	"app/handlers/registrations"
	"app/handlers/security"
	"app/handlers/sessions"
	"app/handlers/verification"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	guestRoutes(route)
	authRoutes(route)
	settingsRoutes(route)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func guestRoutes(route *routing.Router) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")

		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).Name("register.store")

		route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request")
		route.Post("/forgot-password", passwordresetlinks.Store).Name("password.email")
		route.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
		route.Post("/reset-password", passwordresets.Store).Name("password.update")

	})
}

func authRoutes(route *routing.Router) {
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/email/verify", verification.Notice).Name("verification.notice")
		route.Post("/email/verification-notification", verification.Store).Name("verification.send").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Get("/user/confirm-password", passwordconfirmations.Show).Name("password.confirm")
		route.Post("/user/confirm-password", passwordconfirmations.Store).Name("password.confirm.store")
		route.Get("/user/confirmed-password-status", passwordconfirmations.Status).Name("password.confirmation")

		route.Middleware(auth.RequireVerifiedEmail{}).Inertia("/dashboard", "dashboard").Name("dashboard")
	})
}

func settingsRoutes(route *routing.Router) {
	signedIn := route.Middleware(auth.Authenticate{})

	signedIn.Redirect("/settings", "/settings/profile")
	signedIn.Get("/settings/profile", profile.Edit).Name("profile.edit")
	signedIn.Patch("/settings/profile", profile.Update).Name("profile.update")

	verified := signedIn.Middleware(auth.RequireVerifiedEmail{})

	verified.Delete("/settings/profile", profile.Destroy).Name("profile.destroy")
	verified.Get("/settings/security", security.Edit).Name("security.edit").
		Middleware(passwordconfirmations.Required{})
	verified.Put("/settings/password", passwords.Update).Name("user-password.update").
		Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-update"))
	verified.Inertia("/settings/appearance", "settings/appearance").Name("appearance.edit")
}
