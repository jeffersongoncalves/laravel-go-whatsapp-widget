// Package whatsappwidget is a floating WhatsApp contact widget for Laravel for Go: active agents
// from the whatsapp_agents table, each linking to a signed redirect page that forwards the
// visitor to wa.me, plus a token-protected JSON list of agents at /api/whatsapps.
package whatsappwidget

import (
	"cmp"
	"context"
	"crypto/subtle"
	"embed"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/storage"
	"go.laravel.com/urls"
	"go.laravel.com/view"
	"go.laravel.com/web"
)

// Namespace is the views and assets namespace: views are whatsapp-widget::head, ::body and
// ::redirect, assets are served at /vendor/whatsapp-widget/.
const Namespace = "whatsapp-widget"

// RedirectRoute is the name of the signed redirect route.
const RedirectRoute = "whatsapp-widget.redirect"

//go:embed views public
var files embed.FS

// Colors are the floating button and modal colors.
type Colors struct {
	Primary, PrimaryText, Badge, ModalBg, ModalText, ModalMuted, Online string
}

// RedirectColors are the redirect (loading) page colors.
type RedirectColors struct {
	Background, Text, Name, Accent, Spinner string
}

// Icons override the bundled icons with public URLs; empty keeps the default.
type Icons struct {
	// Trigger is the floating button and modal header icon.
	Trigger string
	// Avatar is the fallback agent avatar, for agents without an image.
	Avatar string
	// Redirect is the small icon on the redirect page.
	Redirect string
}

// Config is the package config.
type Config struct {
	// Audio plays a notification sound (WHATSAPP_WIDGET_AUDIO), default true.
	Audio bool
	// PlayAudioDaily plays it once a day instead of on every page (WHATSAPP_WIDGET_PLAY_AUDIO_DAILY), default true.
	PlayAudioDaily bool
	// Disk holding agent images (WHATSAPP_WIDGET_DISK), default public (the local disk has no URLs).
	Disk string
	// URL is the ref query parameter of agent links, default APP_URL.
	URL string
	// Name is shown in the widget header, default APP_NAME.
	Name string
	// Key is the token /api/whatsapps requires (WHATSAPP_KEY); empty = the endpoint always answers 403.
	Key string
	// Locale of the texts (WHATSAPP_WIDGET_LOCALE), default en. See Locales.
	Locale string
	// Position is right or left (WHATSAPP_WIDGET_POSITION), default right.
	Position string
	// WhenClosed (WHATSAPP_WIDGET_WHEN_CLOSED) is what the widget does while Closed reports closed:
	// "" ignores it, "hide" renders nothing, "closed" shows Closed's status and the agents offline.
	WhenClosed string
	// Closed reports whether the business is closed now and the status to show, such as
	// "Closed · opens Monday at 09:00". Nil = always open.
	Closed   func(ctx context.Context) (closed bool, status string)
	Colors   Colors
	Redirect RedirectColors
	Icons    Icons
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{Audio: true, PlayAudioDaily: true, Disk: "public", URL: "http://localhost", Name: "Laravel App", Locale: "en",
		Position: "right",
		Colors: Colors{Primary: "#03cc0b", PrimaryText: "#ffffff", Badge: "#ff0000", ModalBg: "#ffffff",
			ModalText: "#000000", ModalMuted: "#bababa", Online: "#03cc0b"},
		Redirect: RedirectColors{Background: "#f1f1f1", Text: "#7e7e7e", Name: "#333333", Accent: "#03cc0b",
			Spinner: "#92d1c3"}}
}

// Package registers the migration, views, assets and routes.
type Package struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Package {
	p := &Package{configure: configure, config: DefaultConfig()}
	for _, c := range configure {
		c(&p.config)
	}
	return p
}

// Register reads the env vars, adds the migration, the views, the assets and two routes without
// middleware groups: GET /api/whatsapps and the signed GET /whatsapp-widget/redirect/{whatsapp_agent}.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.URL = cmp.Or(app.Config().App.URL, cfg.URL)
	cfg.Name = cmp.Or(app.Config().App.Name, cfg.Name)
	cfg.Audio = env.Bool("WHATSAPP_WIDGET_AUDIO", cfg.Audio)
	cfg.PlayAudioDaily = env.Bool("WHATSAPP_WIDGET_PLAY_AUDIO_DAILY", cfg.PlayAudioDaily)
	cfg.Disk = env.String("WHATSAPP_WIDGET_DISK", cfg.Disk)
	cfg.Key = env.String("WHATSAPP_KEY", "")
	cfg.Locale = env.String("WHATSAPP_WIDGET_LOCALE", cfg.Locale)
	cfg.Position = env.String("WHATSAPP_WIDGET_POSITION", cfg.Position)
	cfg.WhenClosed = env.String("WHATSAPP_WIDGET_WHEN_CLOSED", "")
	for _, c := range p.configure {
		c(&cfg)
	}
	p.config = cfg

	views, err := fs.Sub(files, "views")
	if err != nil {
		return err
	}
	public, err := fs.Sub(files, "public")
	if err != nil {
		return err
	}
	app.Services(p)
	app.Migrations(Migrations...)
	app.Views(Namespace, views)
	app.Assets(Namespace, public)
	app.Bare(func(route *routing.Router, _ *config.Config) {
		route.Get("/api/whatsapps", p.Agents).Name("whatsapp-widget.agents")
		route.Middleware(middleware.ValidateSignature{}).
			Get("/whatsapp-widget/redirect/{whatsapp_agent}", p.Redirect).Name(RedirectRoute)
	})
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Package { return laravel.ServicesOf[*Package](ctx) }

// Config returns the config in use.
func (p *Package) Config() Config { return p.config }

// Agent is a WhatsApp agent.
type Agent struct {
	ID     int64
	Active bool
	Name   string
	Phone  string
	// Text pre-fills the WhatsApp message.
	Text *string
	// Image is a path on Config.Disk.
	Image     *string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Agent) TableName() string { return "whatsapp_agents" }

// ActiveAgents returns the active agents.
func ActiveAgents(ctx context.Context) ([]Agent, error) {
	return model.Query[Agent]().WhereEq("active", true).Get(ctx)
}

// ImageURL is the agent image's public URL on Config.Disk, or "" without an image.
func (p *Package) ImageURL(ctx context.Context, a Agent) (string, error) {
	if a.Image == nil || *a.Image == "" {
		return "", nil
	}
	return storage.Use(p.config.Disk).URL(ctx, *a.Image)
}

// Link is the agent's signed redirect URL.
func (p *Package) Link(ctx context.Context, a Agent) (string, error) {
	return urls.SignedRoute(ctx, RedirectRoute, "whatsapp_agent", a.ID, "agent", a.ID, "number", a.Phone,
		"ref", p.config.URL)
}

// WhatsAppURL is the wa.me link the redirect page forwards to.
func (a Agent) WhatsAppURL() string {
	text := ""
	if a.Text != nil {
		text = *a.Text
	}
	return "https://wa.me/" + strings.ReplaceAll(a.Phone, "+", "") + "?text=" + url.QueryEscape(text)
}

func (p *Package) avatar(ctx context.Context, a Agent) (string, error) {
	image, err := p.ImageURL(ctx, a)
	return cmp.Or(image, p.config.Icons.Avatar, view.VendorAsset(ctx, Namespace, "images/whatsapp-icon-logo.svg")), err
}

// closed returns the closed mode ("", "hide" or "closed") and the status text.
func (p *Package) closed(ctx context.Context) (string, string) {
	mode := p.config.WhenClosed
	if (mode != "hide" && mode != "closed") || p.config.Closed == nil {
		return "", ""
	}
	if closed, status := p.config.Closed(ctx); closed {
		return mode, status
	}
	return "", ""
}

// Styles is the <style> block with the color CSS variables.
func (p *Package) Styles() template.HTML {
	c, r := p.config.Colors, p.config.Redirect
	var b strings.Builder
	b.WriteString("<style>\n    :root {\n")
	for _, v := range [][2]string{{"primary", c.Primary}, {"primary-text", c.PrimaryText}, {"badge", c.Badge},
		{"modal-bg", c.ModalBg}, {"modal-text", c.ModalText}, {"modal-muted", c.ModalMuted}, {"online", c.Online},
		{"redirect-bg", r.Background}, {"redirect-text", r.Text}, {"redirect-name", r.Name},
		{"redirect-accent", r.Accent}, {"redirect-spinner", r.Spinner}} {
		fmt.Fprintf(&b, "        --ww-%s: %s;\n", v[0], html.EscapeString(v[1]))
	}
	b.WriteString("    }\n</style>")
	return template.HTML(b.String())
}

// Head renders the whatsapp-widget::head view: the styles, stylesheet and script. Put it in <head>.
func Head(r *web.Request) (template.HTML, error) {
	out, err := view.Render(r, Namespace+"::head", map[string]any{"Styles": From(r).Styles()})
	return template.HTML(out), err
}

type agentView struct {
	ID                        int64
	Name, Phone, Link, Avatar string
}

// Widget renders the whatsapp-widget::body view with the active agents: empty when there are
// none or when closed with WhenClosed "hide". Put it before </body>.
func Widget(r *web.Request) (template.HTML, error) {
	p := From(r)
	mode, status := p.closed(r)
	if mode == "hide" {
		return "", nil
	}
	agents, err := ActiveAgents(r)
	if err != nil || len(agents) == 0 {
		return "", err
	}
	data := map[string]any{"Name": p.config.Name, "Position": p.config.Position, "T": p.Messages(),
		"Closed": mode == "closed", "Status": status, "Audio": p.config.Audio, "PlayAudioDaily": p.config.PlayAudioDaily,
		"TriggerIcon": cmp.Or(p.config.Icons.Trigger, view.VendorAsset(r, Namespace, "images/whatsapp-icon-a.svg"))}
	list := make([]agentView, 0, len(agents))
	for _, a := range agents {
		v := agentView{ID: a.ID, Name: a.Name, Phone: a.Phone}
		if v.Link, err = p.Link(r, a); err != nil {
			return "", err
		}
		if v.Avatar, err = p.avatar(r, a); err != nil {
			return "", err
		}
		list = append(list, v)
	}
	data["Agents"] = list
	out, err := view.Render(r, Namespace+"::body", data)
	return template.HTML(out), err
}

// Redirect is the signed GET /whatsapp-widget/redirect/{whatsapp_agent}: a page that forwards to
// the agent's wa.me link after 2-3 seconds; 404 for an unknown agent.
func (p *Package) Redirect(r *web.Request) *web.Response {
	id, err := r.PathInt("whatsapp_agent")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	agent, err := model.Query[Agent]().WhereEq("id", id).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	avatar, err := p.avatar(r, agent)
	if err != nil {
		return web.Fail(err)
	}
	return web.View(Namespace+"::redirect", map[string]any{"Agent": agent, "T": p.Messages(),
		"Lang": strings.ReplaceAll(p.config.Locale, "_", "-"), "WhatsAppURL": agent.WhatsAppURL(),
		"Styles": p.Styles(), "Avatar": avatar,
		"RedirectIcon": cmp.Or(p.config.Icons.Redirect, view.VendorAsset(r, Namespace, "images/whatsapp-icon-redirect.png"))})
}

// AgentJSON is one entry of GET /api/whatsapps.
type AgentJSON struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	ImageURL *string `json:"image_url"`
	Phone    string  `json:"phone"`
	Link     string  `json:"link"`
}

// Agents is GET /api/whatsapps?token=...: the active agents as JSON; 403 unless token matches
// Config.Key (always 403 without a key).
func (p *Package) Agents(r *web.Request) *web.Response {
	token := r.URL.Query().Get("token")
	if p.config.Key == "" || subtle.ConstantTimeCompare([]byte(p.config.Key), []byte(token)) != 1 {
		return web.Abort(http.StatusForbidden)
	}
	agents, err := ActiveAgents(r)
	if err != nil {
		return web.Fail(err)
	}
	list := make([]AgentJSON, 0, len(agents))
	for _, a := range agents {
		item := AgentJSON{ID: a.ID, Name: a.Name, Phone: a.Phone}
		if image, err := p.ImageURL(r, a); err != nil {
			return web.Fail(err)
		} else if image != "" {
			item.ImageURL = &image
		}
		if item.Link, err = p.Link(r, a); err != nil {
			return web.Fail(err)
		}
		list = append(list, item)
	}
	return web.JSON(list)
}

// Migrations creates whatsapp_agents; Register adds it.
var Migrations = []db.Migration{{Name: "2026_12_07_700000_create_whatsapp_agents_table", Run: func(ctx context.Context) error {
	return schema.Create(ctx, "whatsapp_agents", func(t *schema.Blueprint) {
		t.ID()
		t.Boolean("active")
		t.String("name")
		t.String("phone")
		t.String("text").Nullable()
		t.String("image").Nullable()
		t.Timestamps()
	})
}}}
