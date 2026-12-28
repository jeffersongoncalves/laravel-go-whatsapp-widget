package whatsappwidget_test

import (
	"context"
	"encoding/json"
	"html/template"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/jeffersongoncalves/laravel-go-whatsapp-widget"
)

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func page(r *web.Request) *web.Response {
	head, err := whatsappwidget.Head(r)
	if err != nil {
		return web.Fail(err)
	}
	body, err := whatsappwidget.Widget(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(string(head) + "\n" + string(body))
}

func newApp(t *testing.T, env map[string]string, configure ...func(*whatsappwidget.Config)) (*laraveltest.Client, context.Context) {
	t.Helper()
	vars := map[string]string{"DATABASE_URL": "sqlite::memory:", "APP_URL": "https://example.com", "APP_NAME": "Acme",
		"WHATSAPP_KEY": "secret-key"}
	for k, v := range env {
		vars[k] = v
	}
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{whatsappwidget.New(configure...)},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/", page)
		}},
	}, laraveltest.Env(vars), laraveltest.RefreshDatabase)
	return client, client.Context()
}

func agent(t *testing.T, ctx context.Context, name string, active bool, text *string) whatsappwidget.Agent {
	t.Helper()
	a := whatsappwidget.Agent{Active: active, Name: name, Phone: "+5511999999999", Text: text}
	ok(t, model.Create(ctx, &a))
	return a
}

func TestRendersTheWidget(t *testing.T) {
	client, ctx := newApp(t, map[string]string{"WHATSAPP_WIDGET_LOCALE": "pt-BR", "WHATSAPP_WIDGET_POSITION": "left"},
		func(cfg *whatsappwidget.Config) { cfg.Colors.Primary = "#abc123" })
	agent(t, ctx, "Ana", true, nil)
	agent(t, ctx, "Hidden", false, nil)

	res := client.Get("/").AssertOK().
		AssertSee("--ww-primary: #abc123;").
		AssertSee("/vendor/whatsapp-widget/css/app.css?id=").
		AssertSee("bottom-left").
		AssertSee(`<div id="notification-badge">1</div>`).
		AssertSee("Acme").
		AssertSee("Estamos disponíveis").
		AssertSee("/whatsapp-widget/redirect/1?").
		AssertSee("signature=").
		AssertSee("Ana").
		AssertSee("ww-whatsapp-audio").
		AssertSee("var playSingleDay =  true ")
	if strings.Contains(res.Body, "Hidden") {
		t.Error("inactive agent rendered")
	}
	client.Get("/vendor/whatsapp-widget/css/app.css").AssertOK()
	client.Get("/vendor/whatsapp-widget/images/whatsapp-icon-a.svg").AssertOK()
}

func TestNoAgentsAndClosedHours(t *testing.T) {
	closed := func(context.Context) (bool, string) { return true, "Closed · opens Monday at 09:00" }
	client, ctx := newApp(t, map[string]string{"WHATSAPP_WIDGET_WHEN_CLOSED": "closed"},
		func(cfg *whatsappwidget.Config) { cfg.Closed = closed })
	if strings.Contains(client.Get("/").AssertOK().Body, "ww-container") {
		t.Error("widget rendered without agents")
	}
	agent(t, ctx, "Ana", true, nil)
	res := client.Get("/").AssertOK().AssertSee("Closed · opens Monday at 09:00").AssertSee("Offline").
		AssertSee(`class="unavailable"`)
	if strings.Contains(res.Body, "ww-whatsapp-audio") {
		t.Error("audio while closed")
	}

	hidden, ctx := newApp(t, map[string]string{"WHATSAPP_WIDGET_WHEN_CLOSED": "hide"},
		func(cfg *whatsappwidget.Config) { cfg.Closed = closed })
	agent(t, ctx, "Ana", true, nil)
	if strings.Contains(hidden.Get("/").AssertOK().Body, "ww-container") {
		t.Error("widget rendered while closed with hide")
	}
}

func TestRedirect(t *testing.T) {
	client, ctx := newApp(t, nil, func(cfg *whatsappwidget.Config) { cfg.Icons.Redirect = "https://cdn.test/icon.png" })
	text := `Hi "there" </script>`
	a := agent(t, ctx, "Ana", true, &text)
	link, err := whatsappwidget.From(ctx).Link(ctx, a)
	ok(t, err)
	if !strings.Contains(link, "ref=https%3A%2F%2Fexample.com") || !strings.Contains(link, "number=%2B5511999999999") {
		t.Errorf("link = %s", link)
	}

	res := client.Get(link).AssertOK().AssertSee("Redirecting to Ana...").AssertSee("https://cdn.test/icon.png").
		AssertSee("--ww-redirect-accent: #03cc0b;").AssertSee("/vendor/whatsapp-widget/js/wa-redirect.js")
	if !strings.Contains(res.Body, `= "https://wa.me/5511999999999?text=Hi+%22there%22+%3C%2Fscript%3E";`) {
		t.Errorf("wa.me link missing or unescaped:\n%s", res.Body)
	}

	client.Get("/whatsapp-widget/redirect/1").AssertStatus(403)
	client.Get(strings.Replace(link, "agent=1", "agent=2", 1)).AssertStatus(403)
	// Tamper the signature's last character; "0" alone is a no-op when it already ends in "0".
	tampered := "0"
	if strings.HasSuffix(link, "0") {
		tampered = "1"
	}
	client.Get(link[:len(link)-1] + tampered).AssertStatus(403)
	missing, err := whatsappwidget.From(ctx).Link(ctx, whatsappwidget.Agent{ID: 999, Phone: "1"})
	ok(t, err)
	client.Get(missing).AssertStatus(404)
}

func TestAgentsAPI(t *testing.T) {
	client, ctx := newApp(t, nil)
	a := agent(t, ctx, "Ana", true, nil)
	agent(t, ctx, "Hidden", false, nil)

	client.Get("/api/whatsapps").AssertStatus(403)
	client.Get("/api/whatsapps?token=wrong").AssertStatus(403)
	res := client.Get("/api/whatsapps?token=secret-key").AssertOK()
	var list []whatsappwidget.AgentJSON
	ok(t, json.Unmarshal([]byte(res.Body), &list))
	if len(list) != 1 || list[0].ID != a.ID || list[0].Name != "Ana" || list[0].ImageURL != nil ||
		!strings.Contains(list[0].Link, "/whatsapp-widget/redirect/1?") {
		t.Errorf("list = %+v", list)
	}

	image := "agents/photo.png"
	ok(t, model.Update(ctx, &a, db.Values{"image": image}))
	client.Get(list[0].Link).AssertOK().AssertSee("agents/photo.png")

	noKey, _ := newApp(t, map[string]string{"WHATSAPP_KEY": ""})
	noKey.Get("/api/whatsapps?token=").AssertStatus(403)
}

func TestTranslate(t *testing.T) {
	for locale, want := range map[string]string{"pt_BR": "Fechar", "pt-PT": "Fechar", "fr_CA": "Fermer", "xx": "Close", "": "Close"} {
		if got := whatsappwidget.Translate(locale).Close; got != want {
			t.Errorf("%s: %s", locale, got)
		}
	}
	var _ template.HTML = whatsappwidget.New().Styles()
}
