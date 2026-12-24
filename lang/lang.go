package lang

import (
	"embed"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"go.laravel.com/web"
	"golang.org/x/text/language"
)

//go:embed active.*.json
var files embed.FS

var bundle = load()

func load() *i18n.Bundle {
	bundle := i18n.NewBundle(language.Japanese)
	for _, name := range []string{"active.ja.json", "active.en.json"} {
		if _, err := bundle.LoadMessageFileFS(files, name); err != nil {
			panic(err)
		}
	}

	return bundle
}

// T returns the message in the translated language closest to the browser's
// preferences. Languages without a translation of their own get the closest by
// script, so French readers see English, and Japanese is the last resort.
func T(r *web.Request, id string) string {
	localizer := i18n.NewLocalizer(bundle, r.Header.Get("Accept-Language"))

	text, err := localizer.Localize(&i18n.LocalizeConfig{MessageID: id})
	if err != nil && text == "" {
		return id
	}

	return text
}
