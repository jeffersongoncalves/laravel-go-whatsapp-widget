![Laravel Go WhatsApp Widget](banners/laravel-go-whatsapp-widget.png)

# Laravel Go WhatsApp Widget

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-whatsapp-widget?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-whatsapp-widget/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-whatsapp-widget/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-whatsapp-widget/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-whatsapp-widget?style=flat-square)](LICENSE.md)

A floating WhatsApp contact widget for [Laravel for Go](https://go.laravel.com): your active agents in a popup, each linking to a signed redirect page that forwards the visitor to `wa.me`, plus a token-protected JSON list of agents. Views, CSS, JS, icons and the notification sound are embedded in the module.

Go port of [jeffersongoncalves/laravel-whatsapp-widget](https://github.com/jeffersongoncalves/laravel-whatsapp-widget).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-whatsapp-widget
```

```go
import whatsappwidget "github.com/jeffersongoncalves/laravel-go-whatsapp-widget"

laravel.Options{
	Packages: []laravel.Package{whatsappwidget.New()},
}
```

Run the migrations: they create the `whatsapp_agents` table (`id`, `active`, `name`, `phone`, `text`, `image`, timestamps).

| Env | Default | |
|---|---|---|
| `WHATSAPP_KEY` | | Token of `/api/whatsapps`; empty = always `403` |
| `WHATSAPP_WIDGET_AUDIO` | `true` | Notification sound |
| `WHATSAPP_WIDGET_PLAY_AUDIO_DAILY` | `true` | Once a day instead of on every page |
| `WHATSAPP_WIDGET_DISK` | `public` | Disk of agent images |
| `WHATSAPP_WIDGET_LOCALE` | `en` | Texts: ar, cs, de, en, es, fa, fr, he, id, it, ja, nl, pl, pt, pt_BR, pt_PT, sk, tr |
| `WHATSAPP_WIDGET_POSITION` | `right` | `left` or `right` |
| `WHATSAPP_WIDGET_WHEN_CLOSED` | | `hide` or `closed`, with `Config.Closed` |

`APP_NAME` is the widget header and `APP_URL` the `ref` of agent links. Colors, icons and the rest go through code:

```go
whatsappwidget.New(func(cfg *whatsappwidget.Config) {
	cfg.Colors.Primary = "#128c7e"
	cfg.Redirect.Accent = "#128c7e"
	cfg.Icons.Trigger = "/images/chat.svg"
	cfg.WhenClosed = "closed"
	cfg.Closed = func(ctx context.Context) (bool, string) {
		return isClosed(ctx), "Closed · opens Monday at 09:00"
	}
})
```

## Usage

Render the widget in your layout:

```go
func Home(r *web.Request) *web.Response {
	head, err := whatsappwidget.Head(r)     // <style>, stylesheet and script: put it in <head>
	if err != nil {
		return web.Fail(err)
	}
	widget, err := whatsappwidget.Widget(r) // the popup with the active agents: put it before </body>
	if err != nil {
		return web.Fail(err)
	}
	return web.View("home", map[string]any{"WhatsAppHead": head, "WhatsApp": widget})
}
```

Both are `template.HTML`. `Widget` renders nothing without active agents, or while closed with `WHATSAPP_WIDGET_WHEN_CLOSED=hide`; with `closed` it shows the `Config.Closed` status and the agents offline.

Routes (no middleware group):

- `GET /whatsapp-widget/redirect/{whatsapp_agent}` (`whatsapp-widget.redirect`): signed with the framework's URL signing (`APP_KEY`); a tampered or unsigned link gets `403`, an unknown agent `404`. The page forwards to `https://wa.me/<phone>?text=<agent text>` after 2 to 3 seconds.
- `GET /api/whatsapps?token=<WHATSAPP_KEY>`: active agents as `[{"id", "name", "image_url", "phone", "link"}]`.

Go API: `ActiveAgents(ctx)`, `From(ctx).Link(ctx, agent)`, `From(ctx).ImageURL(ctx, agent)`, `agent.WhatsAppURL()`, `Translate(locale)` and the `Locales` map, `Migrations`.

Override the views (`whatsapp-widget::head`, `::body`, `::redirect`) in `resources/views/vendor/whatsapp-widget/` and the assets in `public/vendor/whatsapp-widget/`.

Differences from the PHP package: the locale comes from `WHATSAPP_WIDGET_LOCALE` (Laravel for Go has no app locale); opening hours are a `Config.Closed` callback instead of an optional `laravel-open-hours` dependency; images default to the `public` disk (the local disk has no URLs); failures (database, disk URL, signing) are returned as `error` instead of an exception page.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
