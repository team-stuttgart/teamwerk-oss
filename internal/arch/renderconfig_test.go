package arch

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// renderConfig führt deploy/render-config.sh mit einer Env-Datei aus und
// liefert das Ausgabeverzeichnis (opensource-5-deploy-portabilitaet).
func renderConfig(t *testing.T, env string) (string, []byte, error) {
	t.Helper()
	if _, err := exec.LookPath("envsubst"); err != nil {
		t.Skip("envsubst nicht installiert (gettext)")
	}
	dir := t.TempDir()
	envFile := filepath.Join(dir, "instance.env")
	if err := os.WriteFile(envFile, []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	cmd := exec.Command("bash", "../../deploy/render-config.sh", envFile)
	cmd.Env = append(os.Environ(), "RENDER_OUT="+out, "BASE_URL=", "PORT=", "ANALYTICS_URL=", "BETA_BASE_URL=", "BETA_PORT=")
	b, err := cmd.CombinedOutput()
	return out, b, err
}

func TestRenderConfig_OhnePlatzhalter(t *testing.T) {
	out, msg, err := renderConfig(t, "BASE_URL=https://teamwerk.example.org\nANALYTICS_URL=https://analytics.example.org/m/\nBETA_BASE_URL=https://beta.example.org\nBETA_PORT=8090\n")
	if err != nil {
		t.Fatalf("render-config: %v\n%s", err, msg)
	}
	prod, _ := os.ReadFile(filepath.Join(out, "nginx-teamwerk.conf"))
	beta, _ := os.ReadFile(filepath.Join(out, "nginx-teamwerk-beta.conf"))
	for name, conf := range map[string]string{"prod": string(prod), "beta": string(beta)} {
		if conf == "" {
			t.Fatalf("%s: keine Ausgabe", name)
		}
		for _, ph := range []string{"${DOMAIN}", "${PORT}", "${ANALYTICS_SRC}"} {
			if strings.Contains(conf, ph) {
				t.Errorf("%s: Platzhalter %s übrig", name, ph)
			}
		}
		if !strings.Contains(conf, "script-src 'self' 'wasm-unsafe-eval' https://analytics.example.org https://www.gstatic.com") {
			t.Errorf("%s: Analytics-Origin fehlt in der CSP", name)
		}
		if !strings.Contains(conf, "$host") {
			t.Errorf("%s: nginx-Variablen wurden mit ersetzt", name)
		}
	}
	if !strings.Contains(string(prod), "server_name teamwerk.example.org;") || !strings.Contains(string(prod), "127.0.0.1:8080") {
		t.Error("prod: Domain/Port falsch")
	}
	if !strings.Contains(string(beta), "server_name beta.example.org;") || !strings.Contains(string(beta), "127.0.0.1:8090") {
		t.Error("beta: Domain/Port falsch")
	}
}

func TestRenderConfig_OhneBaseURLAbbruch(t *testing.T) {
	_, msg, err := renderConfig(t, "PORT=8080\n")
	if err == nil || !strings.Contains(string(msg), "BASE_URL fehlt") {
		t.Fatalf("erwartet Abbruch mit Hinweis, bekam err=%v, %s", err, msg)
	}
}

func TestRenderConfig_OhneAnalyticsKeinFremdhost(t *testing.T) {
	out, msg, err := renderConfig(t, "BASE_URL=https://teamwerk.example.org\n")
	if err != nil {
		t.Fatalf("render-config: %v\n%s", err, msg)
	}
	conf, _ := os.ReadFile(filepath.Join(out, "nginx-teamwerk.conf"))
	if !strings.Contains(string(conf), "script-src 'self' 'wasm-unsafe-eval' https://www.gstatic.com") {
		t.Error("CSP ohne Analytics enthält einen Fremd-Host")
	}
	if _, err := os.Stat(filepath.Join(out, "nginx-teamwerk-beta.conf")); err == nil {
		t.Error("Beta-Site ohne BETA_BASE_URL gerendert")
	}
}
