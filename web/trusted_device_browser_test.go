package web

import (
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

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/logger"
	"github.com/mhsanaei/3x-ui/v2/util/crypto"
	"github.com/mhsanaei/3x-ui/v2/web/controller"
	weblocale "github.com/mhsanaei/3x-ui/v2/web/locale"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/op/go-logging"
	"github.com/pelletier/go-toml/v2"
	"golang.org/x/text/language"
)

func TestTrustedDevicesBrowserRuntime(t *testing.T) {
	if os.Getenv("RUN_NODE_UI_BROWSER") != "1" {
		t.Skip("enable Chromium checks")
	}
	gin.SetMode(gin.TestMode)
	logger.InitLogger(logging.CRITICAL)
	bundle := i18n.NewBundle(language.MustParse("en-US"))
	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)
	for _, lang := range []string{"en_US", "fa_IR"} {
		if _, err := bundle.LoadMessageFile("translation/translate." + lang + ".toml"); err != nil {
			t.Fatal(err)
		}
	}
	for _, lang := range []string{"en-US", "fa-IR"} {
		t.Run(lang, func(t *testing.T) {
			localizer := i18n.NewLocalizer(bundle, lang)
			tpl, err := (&Server{}).getHtmlTemplate(template.FuncMap{"i18n": func(key string, _ ...string) (string, error) {
				return localizer.Localize(&i18n.LocalizeConfig{MessageID: key})
			}})
			if err != nil {
				t.Fatal(err)
			}
			if err := database.InitDB(filepath.Join(t.TempDir(), "devices.db")); err != nil {
				t.Fatal(err)
			}
			hash, err := crypto.HashPasswordAsBcrypt("trusted-browser-password")
			if err != nil {
				t.Fatal(err)
			}
			db := database.GetDB()
			if err := db.Create(&model.User{Username: "trusted-browser-owner", Password: hash, Enable: true, IsPanelOwner: true, IsSuperAdmin: true}).Error; err != nil {
				t.Fatal(err)
			}
			r := gin.New()
			r.SetHTMLTemplate(tpl)
			store := cookie.NewStore([]byte("browser-trusted-device-session"))
			store.Options(sessions.Options{Path: "/test/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
			r.Use(sessions.Sessions("vpn-ui", store))
			r.Use(func(c *gin.Context) {
				c.Set("base_path", "/test/")
				c.Set("I18n", func(_ weblocale.I18nType, key string, _ ...string) string {
					value, _ := localizer.Localize(&i18n.LocalizeConfig{MessageID: key})
					return value
				})
				c.Next()
			})
			controller.NewIndexController(r.Group("/test"))
			controller.NewXUIController(r.Group("/test"))
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if strings.HasPrefix(req.URL.Path, "/test/assets/") {
					http.StripPrefix("/test/", http.FileServer(http.FS(assetsFS))).ServeHTTP(w, req)
					return
				}
				r.ServeHTTP(w, req)
			}))
			defer srv.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 55*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "node", "../test_unit/trusted_device_browser_test.cjs")
			cmd.Env = append(os.Environ(), "TRUSTED_UI_BASE="+srv.URL+"/test/", "TRUSTED_UI_LANG="+lang)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("browser: %v\n%s", err, out)
			} else {
				t.Log(string(out))
			}
		})
	}
}
