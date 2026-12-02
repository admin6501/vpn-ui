package web

import (
	"bytes"
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/pelletier/go-toml/v2"
	"golang.org/x/text/language"
)

func TestClientConnectionActivityBrowserRuntime(t *testing.T) {
	if os.Getenv("RUN_NODE_UI_BROWSER") != "1" {
		t.Skip("enable Chromium checks")
	}
	bundle := i18n.NewBundle(language.MustParse("en-US"))
	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)
	for _, locale := range []string{"en_US", "fa_IR"} {
		if _, err := bundle.LoadMessageFile("translation/translate." + locale + ".toml"); err != nil {
			t.Fatal(err)
		}
	}
	for _, locale := range []string{"en-US", "fa-IR"} {
		t.Run(locale, func(t *testing.T) {
			localizer := i18n.NewLocalizer(bundle, locale)
			tpl, err := (&Server{}).getHtmlTemplate(template.FuncMap{"i18n": func(key string, _ ...string) (string, error) {
				return localizer.Localize(&i18n.LocalizeConfig{MessageID: key})
			}})
			if err != nil {
				t.Fatal(err)
			}
			var page bytes.Buffer
			if err := tpl.ExecuteTemplate(&page, "client_activity.html", map[string]any{
				"lang": locale, "base_path": "/test/", "title": "pages.activity.clientConnections",
				"me": 1, "perms": map[string]bool{"clientConnections": true, "panelOwner": true},
			}); err != nil {
				t.Fatal(err)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasPrefix(r.URL.Path, "/test/assets/") {
					http.StripPrefix("/test/", http.FileServer(http.FS(assetsFS))).ServeHTTP(w, r)
					return
				}
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Write(page.Bytes())
			}))
			defer server.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "node", filepath.Join("..", "test_unit", "client_connection_activity_browser_test.cjs"))
			cmd.Env = append(os.Environ(), "CONNECTION_ACTIVITY_URL="+server.URL+"/test/panel/activity/clientConnections")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("browser: %v\n%s", err, out)
			}
		})
	}
}
