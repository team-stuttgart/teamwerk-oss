BINARY     := teamwerk
BUILD_DIR  := bin
# Prefer the system Go at /usr/local/go if present (matches go.mod toolchain).
# Falls back to whatever 'go' is on PATH.
GO         := $(or $(wildcard /usr/local/go/bin/go),go)
REPO_ROOT  := $(patsubst %/,%,$(dir $(abspath $(lastword $(MAKEFILE_LIST)))))
# Instanz-Konfiguration: .env (lokal, gitignored, Secrets; ohne Overlay auch
# alle Instanz-Werte) und optional eine committete Datei ohne Secrets, mit der
# ein Verein seine Werte im eigenen Repo führt (INSTANCE_ENV, Default:
# overlay/<verein>/instance.env). Bei doppelten Schlüsseln gewinnt die
# Instanz-Datei — .env dient zugleich der lokalen Entwicklung (BASE_URL=localhost).
# Kein Wert fällt auf einen Vereins-Default zurück; Targets, die einen
# Pflichtwert brauchen, brechen ohne ihn ab.
INSTANCE_ENV ?= $(firstword $(wildcard overlay/*/instance.env))
ENV_FILES  := .env $(INSTANCE_ENV)
envval      = $(shell grep -h '^$(1)=' $(ENV_FILES) 2>/dev/null | tail -n1 | cut -d= -f2- | sed -e 's/^"//' -e 's/"$$//')
REMOTE     := $(call envval,REMOTE)
# harden-host: Uhrzeit des automatischen Neustarts nach Updates (leer = aus)
AUTO_REBOOT_TIME ?= $(call envval,AUTO_REBOOT_TIME)
REMOTE_DIR := $(or $(call envval,REMOTE_DIR),/usr/local/bin)
BASE_URL   := $(call envval,BASE_URL)
# Beta-Instanz (optional): eigene Adresse, eigener Port, eigene Oberflächenvariante
BETA_BASE_URL   := $(call envval,BETA_BASE_URL)
BETA_PORT       := $(or $(call envval,BETA_PORT),8081)
BETA_UI_VARIANT := $(call envval,BETA_UI_VARIANT)
# Server-Umzug (nur gesetzt während einer Migration)
REMOTE_NEW     := $(call envval,REMOTE_NEW)
REMOTE_NEW_DIR := $(call envval,REMOTE_NEW_DIR)
BASE_URL_NEW   := $(call envval,BASE_URL_NEW)
# CLI-Argument NEW_REMOTE hat Vorrang vor REMOTE_NEW aus .env
NEW_REMOTE_RESOLVED     := $(or $(NEW_REMOTE),$(REMOTE_NEW))
NEW_REMOTE_DIR_RESOLVED := $(or $(REMOTE_NEW_DIR),/usr/local/bin)
# Domains ohne Schema (für Host-Header, nginx server_name, Cert-Pfade)
hostof         = $(firstword $(subst /, ,$(patsubst https://%,%,$(patsubst http://%,%,$(1)))))
SOURCE_DOMAIN := $(call hostof,$(BASE_URL))
NEW_DOMAIN    := $(call hostof,$(BASE_URL_NEW))
BETA_DOMAIN   := $(call hostof,$(BETA_BASE_URL))
# ── Ziel-Umgebung: ENV=prod (Default) | ENV=beta ─────────────────────────────
# Alle Server-Targets (deploy, deploy-rollback, migrate-remote-up,
# create-admin-remote, push-test-remote, backup*, pull-*, setup-vps, dev-remote)
# wirken auf die gewählte Umgebung. Ohne ENV bleibt alles wie bisher Prod.
# Beta = zweite, vollständig getrennte Instanz auf demselben VPS (eigenes
# Binary, eigene Env, DB + Storage unter /var/lib/teamwerk-beta, Dienst
# teamwerk-beta auf BETA_PORT, Default 8081) — Details: docs/agent/10-deployment.md.
# Branch-Bindung: deploy ENV=prod nur vom Branch prod oder einem vX.Y.Z-Tag,
# deploy ENV=beta von main oder einem Tag (jeweils ohne uncommittete Änderungen);
# Notausgang ALLOW_BRANCH=1. PREBUILT=<pfad> rollt ein fertiges Binary aus
# (Release-Asset, z. B. aus einem Deploy-Workflow) statt zu bauen — siehe _check-prebuilt.
ENV ?= prod

# Ablage für Dateien, die auf dem Server als root laufen oder installiert werden
# (Setup-Skripte, Binary, Unit, Backup-Cron, Seed): im Home des SSH-Users mit
# Modus 700, nie im gemeinsamen /tmp. Dort könnte ein anderer lokaler User
# (z. B. der Backup-User) Verzeichnisse vorab anlegen und Inhalte tauschen,
# bevor sudo sie ausführt oder installiert.
STAGE := .teamwerk-stage

ifeq ($(ENV),prod)
REMOTE_DATA      := /var/lib/teamwerk
REMOTE_ENV_FILE  := /etc/teamwerk/env
REMOTE_SERVICE   := teamwerk
REMOTE_BIN       := $(REMOTE_DIR)/teamwerk
REMOTE_PORT      := 8080
VIDEO_STORAGE_DIR_REMOTE := /storage/videos
# SpielWERK-Analysen neben den Videos auf dem eigenen Datenträger.
VIDEO_ANALYSIS_DIR_REMOTE := /storage/video-analyses
DEPLOY_BRANCH    := prod
DEPLOYED_HASH    := .deployed-hash
BACKUP_ROOT      := $(REPO_ROOT)/backup
else ifeq ($(ENV),beta)
REMOTE_DATA      := /var/lib/teamwerk-beta
REMOTE_ENV_FILE  := /etc/teamwerk-beta/env
REMOTE_SERVICE   := teamwerk-beta
REMOTE_BIN       := $(REMOTE_DIR)/teamwerk-beta
REMOTE_PORT      := $(BETA_PORT)
VIDEO_STORAGE_DIR_REMOTE := /var/lib/teamwerk-beta/videos
VIDEO_ANALYSIS_DIR_REMOTE := /var/lib/teamwerk-beta/video-analyses
DEPLOY_BRANCH    := main
DEPLOYED_HASH    := .deployed-beta-hash
# Eigener Unterordner: restore-local sucht backup/20*/ und darf nie einen
# Beta-Stand für einen Prod-Stand halten.
BACKUP_ROOT      := $(REPO_ROOT)/backup/beta
else
$(error ENV=$(ENV) unbekannt — erlaubt: prod, beta)
endif
# Befehle gegen die DB laufen als Dienst-Nutzer, damit im Datenverzeichnis
# nichts root-eigenes entsteht (setup-vps.sh legt es www-data-eigen an).
AS_SERVICE_USER  := sudo -u www-data
DB_PATH    := $(REMOTE_DATA)/teamwerk.db
# Storage-Verzeichnisse auf dem VPS (unter REMOTE_DATA der gewählten Umgebung).
# UPLOAD_DIR enthält Profilfotos + SEPA-Mandat-PDFs (Tresor-Blobs) und gehört
# semantisch zum `backup`-Target neben der DB. Die anderen sind File-Bulk.
UPLOAD_DIR_REMOTE                 := $(REMOTE_DATA)/uploads
FILES_DIR_REMOTE                  := $(REMOTE_DATA)/files
MEDIA_DIR_REMOTE                  := $(REMOTE_DATA)/media
BEITRAGSLAUF_DIR_REMOTE           := $(REMOTE_DATA)/beitragslauf-protokolle
MATCH_REPORT_IMAGE_DIR_REMOTE     := $(REMOTE_DATA)/match-report-images
TRAINING_DIARY_DIR_REMOTE         := $(REMOTE_DATA)/training-diary
BWHV_REPORT_DIR_REMOTE            := $(REMOTE_DATA)/bwhv-reports
VIDEO_ENCODER_DIR_REMOTE          := $(REMOTE_DATA)/video-encoder
# TeamWERK-VideoAnalyse (make publish-videoanalyse), wie der Encoder ohne Backup.
SPIELWERK_DIR_REMOTE              := $(REMOTE_DATA)/spielwerk
# Aktivitätsprotokoll: eigene SQLite-Datei, bewusst NICHT in backup/mirror.
AUDIT_DB_PATH_REMOTE              := $(REMOTE_DATA)/audit.db
UPLOAD_DIR_LOCAL                  := $(REPO_ROOT)/storage/uploads
FILES_DIR_LOCAL                   := $(REPO_ROOT)/storage/files
MEDIA_DIR_LOCAL                   := $(REPO_ROOT)/storage/media
BEITRAGSLAUF_DIR_LOCAL            := $(REPO_ROOT)/storage/beitragslauf-protokolle
MATCH_REPORT_IMAGE_DIR_LOCAL      := $(REPO_ROOT)/storage/match-report-images
TRAINING_DIARY_DIR_LOCAL          := $(REPO_ROOT)/storage/training-diary
BWHV_REPORT_DIR_LOCAL             := $(REPO_ROOT)/storage/bwhv-reports
VIDEO_STORAGE_DIR_LOCAL           := $(REPO_ROOT)/storage/videos
VIDEO_ANALYSIS_DIR_LOCAL          := $(REPO_ROOT)/storage/video-analyses
EMAIL      ?= $(shell grep '^EMAIL=' .env 2>/dev/null | cut -d= -f2-)
PASSWORD   ?= $(shell grep '^PASSWORD=' .env 2>/dev/null | cut -d= -f2-)
NAME       ?= $(shell grep '^NAME=' .env 2>/dev/null | cut -d= -f2-)
TS         := $(shell date +%Y-%m-%dT%H-%M-%S)
BACKUP_DIR := $(BACKUP_ROOT)/$(TS)

.PHONY: _check-base-url-new _check-branch _check-env _check-new-remote _check-prebuilt _check-prod-only _check-remote _smoke backup backup-files backup-videos beispiel-run beispiel-setup build clean coverage create-admin create-admin-remote deploy deploy-beta deploy-new deploy-rollback dev dev-remote env folien folien-export geo geo-test hallen-koordinaten hallen-pruefen help hooks init lint local-admin local-build local-demo local-run local-setup measure metrics metrics-gate migrate-down migrate-remote-up migrate-up mirror-beta pii-denylist publish-encoder publish-spielwerk publish-videoanalyse pull-db pull-files pull-videos push-test-remote release release-status restore-local restore-local-files restore-local-videos schulung seed-beta ui-vergleich server-bootstrap server-cutover server-sync-data setup-beta setup-vps test test-e2e test-race vulncheck harden-host

.DEFAULT_GOAL := help

help:
	@# Abschnitte: „##@ Titel", Hinweise darunter „##| Text", Targets mit
	@# „## Beschreibung". Ohne Beschreibung (Kurzformen, _check-*) nicht gelistet.
	@# Beschreibungen kurz halten: jede Zeile passt in 80 Spalten.
	@printf 'Aufruf: make <target> [VAR=wert …]\n'
	@printf 'ENV=beta: Server-Targets wirken auf die Beta statt auf Prod.\n'
	@awk 'BEGIN {FS = ":.*## "} \
		/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5); next } \
		/^##\|/ { printf "  \033[2m%s\033[0m\n", substr($$0, 5); next } \
		/^[a-zA-Z0-9_-]+:.*## / { printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2 }' \
		$(MAKEFILE_LIST)


# ════════════════════════════════════════════════════════════════════════════
##@ Bauen & Release
##| Release = Tag vX.Y.Z + GitHub-Release mit Binary, erzeugt von release.yml:
##| automatisch nach grünem CI auf main, sobald feat:/fix:-Commits anfallen,
##| sonst per make release. Ausrollen danach im Ops-Repo (make beta/prod).
# ════════════════════════════════════════════════════════════════════════════

# Release-Version fürs Binary: der Git-Tag auf HEAD (z. B. v1.49.1), sonst
# <letztes-Tag>-<n>-g<hash> bzw. der Hash, wenn es noch kein Tag gibt. Beim
# Release wird zuerst getaggt, dann gebaut, damit hier genau v… steht.
# Überschreibbar: make build VERSION=v1.49.1
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null)

build: ## Frontend + Backend für Linux/amd64 → bin/teamwerk
	@git log --format="%ad|%s" --date=format:"%d.%m.%Y" --no-merges \
	  | grep -E "\|(feat|fix)(\([^)]*\))?:" \
	  | python3 scripts/gen-changelog.py > web/public/CHANGELOG.md
	cd web && pnpm build
	GOOS=linux GOARCH=amd64 $(GO) build -ldflags "-X 'main.buildHash=$(shell git rev-parse --short HEAD)' -X 'main.buildVersion=$(VERSION)'" -o $(BUILD_DIR)/$(BINARY) ./cmd/teamwerk

# Release anstoßen, ohne auf einen feat:/fix:-Commit zu warten: startet
# release.yml auf main. Der Lauf prüft selbst, dass ci.yml für den Stand grün
# ist, leitet die Version aus den Commits ab (mindestens BUMP) und hängt
# Binary + Prüfsumme ans Release. FORCE_VERSION=vX.Y.Z setzt das Tag hart.
BUMP ?= patch
release: ## Release jetzt anstoßen (BUMP=patch|minor|major)
	@git fetch -q origin main
	@[ -z "$$(git log --oneline origin/main..main)" ] \
		|| { echo "Abbruch: lokaler main hat ungepushte Commits — erst git push." >&2; exit 1; }
	gh workflow run release.yml --ref main -f bump=$(BUMP) \
		$(if $(FORCE_VERSION),-f force_version=$(FORCE_VERSION))
	@echo "Gestartet. Verfolgen: make release-status bzw. gh run watch"

release-status: ## Letzte Release-Läufe und Releases anzeigen
	@gh run list --workflow release.yml --limit 3
	@echo
	@gh release list --limit 3

# Die Apps entstehen in eigenen Repositories (kein Release-Job hier); /videos verlinkt sie vom
# eigenen Server. Quelle: ENCODER_REPO bzw. VIDEOANALYSE_REPO=<owner>/<repo> aus .env oder der
# Kommandozeile (VIDEOANALYSE_REPO hieß früher SPIELWERK_REPO).
ENCODER_REPO ?= $(call envval,ENCODER_REPO)
publish-encoder: ## TeamWERK-VideoEncoder eines Releases auf den Server (TAG=, ENV=beta)
	@# Change video-encoder-download-server; Releases in ENCODER_REPO (teamwerk-oss-videoencoder).
	@REMOTE=$(REMOTE) TAG=$(TAG) REPO=$(ENCODER_REPO) ENV_FILE=$(or $(REMOTE_ENV_FILE),/etc/teamwerk/env) \
		DEFAULT_DIR=$(VIDEO_ENCODER_DIR_REMOTE) deploy/publish-encoder.sh

VIDEOANALYSE_REPO ?= $(or $(call envval,VIDEOANALYSE_REPO),$(call envval,SPIELWERK_REPO))
publish-videoanalyse: ## TeamWERK-VideoAnalyse eines Releases auf den Server (TAG=, ENV=beta)
	@# Change spielwerk-analyse; Releases in VIDEOANALYSE_REPO (teamwerk-oss-videoanalyse).
	@REMOTE=$(REMOTE) TAG=$(TAG) REPO=$(VIDEOANALYSE_REPO) ENV_FILE=$(or $(REMOTE_ENV_FILE),/etc/teamwerk/env) \
		DEFAULT_DIR=$(SPIELWERK_DIR_REMOTE) deploy/publish-spielwerk.sh

publish-spielwerk: publish-videoanalyse ## alter Name von publish-videoanalyse


# ════════════════════════════════════════════════════════════════════════════
##@ Ausrollen (direkt aus diesem Checkout)
##| Prod nur von prod/vX.Y.Z-Tag, Beta von main. PREBUILT=<asset> statt Build.
##| Notfall: make deploy-rollback. Kurzform: make deploy-beta.
# ════════════════════════════════════════════════════════════════════════════

# Binary, Migrationen, Service-Neustart, Smoke-Test.
deploy: $(if $(PREBUILT),_check-prebuilt) _check-branch _check-env $(if $(PREBUILT),,build) ## Bauen + ausrollen (ENV=prod|beta, PREBUILT=<pfad>)
	ssh $(REMOTE) "install -d -m 700 $(STAGE)"
	rsync -az $(DEPLOY_ARTIFACT) $(REMOTE):$(STAGE)/$(REMOTE_SERVICE).new
ifeq ($(ENV),prod)
	rsync -az deploy/teamwerk.service $(REMOTE):$(STAGE)/teamwerk.service
	rsync -az deploy/backup-cron.sh $(REMOTE):$(STAGE)/teamwerk-backup.sh
	ssh $(REMOTE) "[ -f /etc/teamwerk/env ]" 2>/dev/null || \
		grep -E '^(PORT|DB_PATH|JWT_SECRET|BASE_URL|SMTP_HOST|SMTP_PORT|SMTP_USER|SMTP_PASS|SMTP_FROM)=' .env | \
		sed 's|DB_PATH=.*|DB_PATH=/var/lib/teamwerk/teamwerk.db|; s|BASE_URL=.*|BASE_URL=$(BASE_URL)|' | \
		ssh $(REMOTE) "sudo mkdir -p /etc/teamwerk && sudo tee /etc/teamwerk/env > /dev/null && sudo chmod 600 /etc/teamwerk/env"
endif
	@# Storage-Verzeichnisse + zugehörige Env-Schlüssel idempotent sicherstellen,
	@# dazu reine Konfig-Schlüssel ohne Verzeichnis (HSTS_ENABLED, nur Prod). Nötig,
	@# weil die Env-Datei nur beim ERSTEN Deploy (Prod) bzw. von setup-beta (Beta)
	@# geschrieben wird: ein neuer Schlüssel fehlt auf Bestandsservern sonst
	@# dauerhaft. Schlüssel mit Endung _DIR bekommen zusätzlich mkdir+chown; ohne
	@# Env-Eintrag greift bei diesen der relative Default (./storage/... relativ
	@# zum WorkingDirectory) — dort darf www-data nicht schreiben, der Prozess
	@# kommt nicht hoch und Nginx antwortet mit 502. HSTS_ENABLED=true setzt
	@# voraus, dass bereits ein gültiges TLS-Zertifikat aktiv ist (siehe
	@# docs/agent/10-deployment.md); die Beta-Env trägt bewusst false.
	@# BETA_UI_VARIANT (z. B. eckfahne) schaltet auf der Beta eine Oberflächen-
	@# Variante ein; Prod bleibt ohne Eintrag beim klassischen Design.
	@for kv in "TRAINING_DIARY_DIR=$(TRAINING_DIARY_DIR_REMOTE)" "BEITRAGSLAUF_DIR=$(BEITRAGSLAUF_DIR_REMOTE)" "BWHV_REPORT_DIR=$(BWHV_REPORT_DIR_REMOTE)" "VIDEO_ENCODER_DIR=$(VIDEO_ENCODER_DIR_REMOTE)" "VIDEO_ANALYSIS_DIR=$(VIDEO_ANALYSIS_DIR_REMOTE)" "SPIELWERK_DIR=$(SPIELWERK_DIR_REMOTE)" "AUDIT_DB_PATH=$(AUDIT_DB_PATH_REMOTE)" "LISTEN_HOST=127.0.0.1" $(if $(filter prod,$(ENV)),"HSTS_ENABLED=true") $(if $(and $(filter beta,$(ENV)),$(BETA_UI_VARIANT)),"UI_VARIANT=$(BETA_UI_VARIANT)"); do \
		key=$${kv%%=*}; val=$${kv#*=}; \
		mkcmd=""; \
		case "$$key" in \
			*_DIR) mkcmd="sudo mkdir -p $$val && sudo chown www-data:www-data $$val && " ;; \
		esac; \
		ssh $(REMOTE) "$${mkcmd}if ! sudo grep -q '^$$key=' $(REMOTE_ENV_FILE); then \
				echo '$$kv' | sudo tee -a $(REMOTE_ENV_FILE) > /dev/null; \
				echo '  $$key in $(REMOTE_ENV_FILE) ergänzt'; \
			fi" || exit 1; \
	done
	@# Datenverzeichnis nicht weltlesbar (DB, Uploads, Dokumente). Die Gruppe
	@# www-data behält Lesezugriff — darüber liest das externe Pull-Backup
	@# (tw-backup ist Mitglied). chgrp zuerst: als root angelegte Dateien
	@# (z. B. Pre-Deploy-Dumps per sudo sqlite3) gehören sonst root:root und
	@# sind nach o-rwx für das Backup unlesbar (rsync code 23). Idempotent.
	@ssh $(REMOTE) "sudo chgrp -R www-data $(REMOTE_DATA) && sudo chmod 750 $(REMOTE_DATA) && sudo chmod -R o-rwx $(REMOTE_DATA)" || exit 1
	@# JWT_SECRET-Mindestlänge VOR dem Restart prüfen (analog config.Load): ein zu
	@# kurzes oder fehlendes Secret darf nicht erst beim Prozessstart auffallen,
	@# sonst bleibt der alte Prozess unten (kein Halb-Deploy), aber die Migration
	@# lief schon — deshalb Abbruch hier, bevor migrate/restart überhaupt laufen.
	@echo "Prüfe JWT_SECRET-Länge in $(REMOTE_ENV_FILE) auf $(REMOTE)..."
	@ssh $(REMOTE) 'secret=$$(sudo grep "^JWT_SECRET=" $(REMOTE_ENV_FILE) | cut -d= -f2-); \
		if [ -z "$$secret" ] || [ $${#secret} -lt 32 ]; then \
			echo "JWT_SECRET in $(REMOTE_ENV_FILE) fehlt oder ist kuerzer als 32 Byte - Deploy abgebrochen (kein Restart)." >&2; \
			exit 1; \
		fi' || exit 1
ifeq ($(ENV),prod)
	@# Serverseitigen Backup-Cron installieren/aktualisieren (idempotent) — das
	@# Skript selbst darf sich mit jedem Deploy ändern, der Cron-Eintrag wird
	@# nur einmal ergänzt. Analog zum Scheduler-Cron in deploy/setup-vps.sh.
	@# Nur Prod: die Beta ist Wegwerf-Zustand und hat bewusst kein Backup.
	ssh $(REMOTE) "sudo mkdir -p /var/backups/teamwerk && \
		sudo mv $(STAGE)/teamwerk-backup.sh /usr/local/bin/teamwerk-backup.sh && \
		sudo chown root:root /usr/local/bin/teamwerk-backup.sh && \
		sudo chmod 755 /usr/local/bin/teamwerk-backup.sh && \
		if ! sudo crontab -l 2>/dev/null | grep -qF '/usr/local/bin/teamwerk-backup.sh'; then \
			( sudo crontab -l 2>/dev/null; echo '30 3 * * * /usr/local/bin/teamwerk-backup.sh >> /var/log/teamwerk-backup.log 2>&1' ) | sudo crontab -; \
			echo '  Backup-Cron ergaenzt'; \
		fi"
	@# Systemd-Unit beim allerersten Deploy installieren (Beta: setup-beta).
	ssh $(REMOTE) "sudo mkdir -p $(dir $(DB_PATH)) && \
		if ! [ -f /etc/systemd/system/teamwerk.service ]; then \
			sudo mv $(STAGE)/teamwerk.service /etc/systemd/system/teamwerk.service && \
			sudo chown root:root /etc/systemd/system/teamwerk.service && \
			sudo chmod 644 /etc/systemd/system/teamwerk.service && \
			sudo systemctl daemon-reload && sudo systemctl enable teamwerk; \
		fi"
endif
	@# Vor dem Austausch das laufende Binary als .prev sichern (Rückweg für
	@# `make deploy-rollback`, falls der Smoke-Test unten fehlschlägt). Auf dem
	@# allerersten Deploy existiert noch kein Binary am Zielpfad — die
	@# `|| true` macht das harmlos statt den Deploy abzubrechen. chmod 755:
	@# ein Release-Asset (PREBUILT) kommt ohne Ausführungsrecht an. chown:
	@# rsync -a überträgt die UID des Entwicklerrechners (z. B. 501); ein
	@# späterer Server-Nutzer mit dieser UID könnte das Binary sonst ersetzen.
	ssh $(REMOTE) "sudo cp $(REMOTE_BIN) $(REMOTE_BIN).prev 2>/dev/null || true; \
		sudo mv $(STAGE)/$(REMOTE_SERVICE).new $(REMOTE_BIN) && \
		sudo chown root:root $(REMOTE_BIN) && \
		sudo chmod 755 $(REMOTE_BIN) && \
		$(AS_SERVICE_USER) $(REMOTE_BIN) migrate up --db $(DB_PATH) && \
		sudo chown www-data:www-data $(DB_PATH) $(DB_PATH)-shm $(DB_PATH)-wal 2>/dev/null; \
		sudo systemctl restart $(REMOTE_SERVICE)"
	@# Smoke-Test: bis zu 30s auf /api/healthz warten (health.Handler.Healthz,
	@# internal/health/health.go — 200 bei gesunder DB, sonst 503; `curl -f`
	@# behandelt beides korrekt als Erfolg/Fehlschlag). Schlägt das fehl, bricht
	@# der Deploy ab BEVOR der Deploy-Hash geschrieben wird (siehe unten) — der
	@# Hinweis zeigt auf `make deploy-rollback`.
	@$(MAKE) --no-print-directory _smoke ENV=$(ENV) SMOKE_FAIL="Deploy fehlgeschlagen: Prozess antwortet nicht - make deploy-rollback ENV=$(ENV)"
	@echo "Deployed successfully (ENV=$(ENV))."
	@git rev-parse --short HEAD > $(DEPLOYED_HASH)

# Kurzform für make deploy ENV=beta.
deploy-beta:
	@$(MAKE) --no-print-directory deploy ENV=beta

# Notfall, wenn der Smoke-Test in `make deploy` fehlschlägt.
deploy-rollback: _check-env ## Vorheriges Binary zurückspielen (ENV=prod|beta)
	@echo "Prüfe $(REMOTE_BIN).prev auf $(REMOTE)..."
	@ssh $(REMOTE) "test -f $(REMOTE_BIN).prev" \
		|| { echo "Fehler: kein $(REMOTE_BIN).prev vorhanden - kein Rollback moeglich (setzt einen vorherigen 'make deploy ENV=$(ENV)' voraus)."; exit 1; }
	@# Kein Rückwärts-Migrieren: Migrationen sind additiv (siehe
	@# docs/agent/10-deployment.md „Smoke-Test und Rollback") — die aktuelle
	@# DB bleibt mit dem vorherigen Binary kompatibel, ein `migrate down` ist
	@# hier bewusst nicht Teil des Ablaufs.
	ssh $(REMOTE) "sudo mv $(REMOTE_BIN) $(REMOTE_BIN).failed && \
		sudo mv $(REMOTE_BIN).prev $(REMOTE_BIN) && \
		sudo systemctl restart $(REMOTE_SERVICE)"
	@$(MAKE) --no-print-directory _smoke ENV=$(ENV) SMOKE_FAIL="Rollback-Smoke-Test fehlgeschlagen - Prozess antwortet weiterhin nicht."
	@echo "Rollback abgeschlossen — $(REMOTE_BIN) ist wieder die vorherige Version."
	@echo "Das fehlgeschlagene Binary liegt als $(REMOTE_BIN).failed zur Analyse bereit."

migrate-remote-up: _check-env ## Ausstehende Migrationen auf dem Server (ENV=…)
	ssh $(REMOTE) "$(AS_SERVICE_USER) $(REMOTE_BIN) migrate up --db $(DB_PATH)"


# ════════════════════════════════════════════════════════════════════════════
##@ Entwickeln
##| make dev: Backend mit Auto-Reload (:8080) + Vite (:5173), DB ./teamwerk.db.
# ════════════════════════════════════════════════════════════════════════════

dev: ## Backend (air, Auto-Reload) + Vite-Dev-Server starten
	@echo "Starting backend on :8080 (with auto-reload) and frontend dev server..."
	@mkdir -p web/dist
	@AIR="$$($(GO) env GOPATH)/bin/air"; \
	if [ -x "$$AIR" ]; then \
		"$$AIR" -build.cmd "$(GO) build -o ./tmp/main ./cmd/teamwerk" & \
	else \
		echo "air not found, using go run (no auto-reload)"; \
		$(GO) run ./cmd/teamwerk & \
	fi
	@sleep 1
	@cd web && pnpm dev

dev-remote: ## Vite lokal, Backend per SSH-Tunnel vom Server (ENV=…)
	@echo "Opening SSH tunnel to $(REMOTE) ($(REMOTE_SERVICE), Port $(REMOTE_PORT)) and starting frontend dev server..."
	@ssh -N -L 8080:localhost:$(REMOTE_PORT) $(REMOTE) &
	@cd web && pnpm dev

migrate-up: ## Migrationen lokal anwenden
	$(GO) run ./cmd/teamwerk migrate up

migrate-down: ## Letzte Migration lokal zurücknehmen
	$(GO) run ./cmd/teamwerk migrate down

create-admin: ## Admin lokal anlegen (EMAIL= PASSWORD= NAME=)
	$(GO) run ./cmd/teamwerk create-admin --db ./teamwerk.db --email=$(EMAIL) --password=$(PASSWORD) --name=$(NAME)

clean: ## Build-Artefakte löschen
	rm -rf $(BUILD_DIR) cmd/teamwerk/web/dist


# ════════════════════════════════════════════════════════════════════════════
##@ Tests & Qualität
##| Vor dem Push läuft das volle Gate ohnehin im pre-push-Hook.
# ════════════════════════════════════════════════════════════════════════════

test: ## Go- + Vitest-Tests (schnell, ohne Race-Detector)
	$(GO) test ./...
	cd web && pnpm test

# Vor Merge in heikle nebenläufige Bereiche.
test-race: ## Go-Tests mit Race-Detector (~10× langsamer)
	$(GO) test -race ./...

# Echter Chromium gegen Prod-Binary + Seed-DB; NICHT Teil von `make test`.
test-e2e: ## Playwright-E2E gegen Prod-Build + Seed-DB (2–4 min)
	cd web && CI=true pnpm build
	cd web && CI=true ./node_modules/.bin/playwright test --config e2e/playwright.config.ts
	cd web && CI=true ./node_modules/.bin/playwright test --config e2e/playwright.e2ee.config.ts
	@rm -rf e2e.db e2e.db-wal e2e.db-shm e2e.db-e2ee*

lint: ## Statische Analyse mit golangci-lint
	@if ! command -v golangci-lint > /dev/null 2>&1; then \
		echo "golangci-lint nicht gefunden. Installieren: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
		exit 1; \
	fi
	golangci-lint run ./...

vulncheck: ## Bekannte Schwachstellen prüfen (govulncheck)
	$(GO) run golang.org/x/vuln/cmd/govulncheck@latest ./...

coverage: ## Testabdeckung → stdout + /tmp/teamwerk-coverage.html
	$(GO) test -coverprofile=/tmp/teamwerk-coverage.out ./internal/...
	@$(GO) tool cover -func=/tmp/teamwerk-coverage.out | grep -E "^github|total:"
	$(GO) tool cover -html=/tmp/teamwerk-coverage.out -o /tmp/teamwerk-coverage.html
	@echo "HTML-Report: /tmp/teamwerk-coverage.html"

# Größe, Komplexität, Coverage, Lint-Dichte, Duplikation. Mit GATE=1
# zusätzlich Prüfung gegen metrics/thresholds.yml (Exit 1 bei Regression).
metrics: ## Code-Metriken → metrics/REPORT.md (GATE=1: mit Gate)
	$(GO) run ./cmd/teamwerk metrics $(if $(GATE),--gate)

# Kurzform für make metrics GATE=1.
metrics-gate:
	@$(MAKE) --no-print-directory metrics GATE=1

# Build-tagged, nicht Teil von `make test`.
measure: ## Payload-/Fan-out-Messung → metrics/PAYLOAD.md
	$(GO) test -tags measure -run TestMeasure_WritesReport -count=1 ./internal/measure
	@echo "Payload-Report: metrics/PAYLOAD.md (Baseline: metrics/payload-baseline.md)"


# ════════════════════════════════════════════════════════════════════════════
##@ Einrichtung
##| Einmalig nach dem Klonen: make env, dann make init.
# ════════════════════════════════════════════════════════════════════════════

env: ## .env aus .env.example anlegen (JWT_SECRET wird erzeugt)
	@if [ -f .env ]; then echo ".env existiert bereits – nichts geändert."; else \
		SECRET=$$(openssl rand -base64 48 | tr -d '\n/+='); \
		sed "s|^JWT_SECRET=.*|JWT_SECRET=$$SECRET|" .env.example > .env; \
		echo ".env erstellt (JWT_SECRET automatisch gesetzt)."; \
	fi

# go mod tidy, pnpm install, Playwright-Chromium, core.hooksPath.
init: hooks ## Abhängigkeiten installieren + Git-Hooks aktivieren
	$(GO) mod tidy
	cd web && pnpm install
	# Playwright-Chromium für E2E (make test-e2e). Idempotent: skippt still, wenn schon da.
	cd web && pnpm exec playwright install chromium

# core.hooksPath → .githooks: pre-commit gofmt, pre-push Gate.
hooks: ## Git-Hooks aktivieren (pre-commit, pre-push-Gate)
	git config core.hooksPath .githooks
	@echo "Git-Hooks aktiv (.githooks). pre-commit: pii-scan+gofmt · commit-msg: pii-scan · pre-push: pii-scan+vet+test+lint+build."
	@[ -f "$$HOME/.config/teamwerk/pii-denylist.txt" ] || echo "Hinweis: Namensliste für pii-scan fehlt — make pii-denylist"

# Aus Prod; liegt nur lokal in ~/.config/teamwerk.
pii-denylist: ## Namensliste für den pii-scan-Hook erzeugen
	scripts/pii-denylist.sh --remote $(REMOTE)


# ════════════════════════════════════════════════════════════════════════════
##@ Lokal betreiben
##| Instanz auf diesem Rechner, Daten unter ./local/ (docs/operations/local.md):
##|   make local-setup  →  make local-run  →  http://localhost:8080
##| Beispielvereine (examples/instanzen/): beispiel-setup → beispiel-run
# ════════════════════════════════════════════════════════════════════════════

local-setup: ## Einrichten: Env, Build, Migrationen, Admin (./local/)
	@scripts/local.sh setup

local-build: ## Neu bauen (Frontend + Binary → bin/teamwerk-local)
	@scripts/local.sh build

local-run: ## Starten (Server + Scheduler, http://localhost:8080)
	@scripts/local.sh run

# Ohne Variablen interaktiv.
local-admin: ## Weiteres Admin-Konto (EMAIL= NAME= PASSWORD=)
	@scripts/local.sh admin

local-demo: ## Auf frische Demo-Datenbank umstellen (local/demo.db)
	@scripts/local.sh demo

# V=musterstadt|nordheim|kleinbach; Daten in ./local/<V>/.
beispiel-setup: ## Beispielverein einrichten (V=<name>, ohne V: alle)
	@if [ -n "$(V)" ]; then INSTANCE=$(V) scripts/local.sh setup; \
	else skip=; for v in $$(ls -d examples/instanzen/*/ | xargs -n1 basename); do \
		SKIP_BUILD=$$skip INSTANCE=$$v scripts/local.sh setup || exit 1; skip=1; done; fi

beispiel-run: ## Beispielverein starten (ohne V: alle, :8081–8083)
	@if [ -n "$(V)" ]; then INSTANCE=$(V) scripts/local.sh run; else scripts/local.sh run-all; fi


# ════════════════════════════════════════════════════════════════════════════
##@ Server & Beta einrichten
##| Einmalig je Instanz; ENV=beta wirkt auf die Beta statt auf Prod.
##| Beta-Daten neu: seed-beta (anonymisiert) oder mirror-beta (Prod-Kopie).
# ════════════════════════════════════════════════════════════════════════════

setup-vps: ## Server einrichten: nginx, Certbot, systemd (ENV=…)
ifeq ($(ENV),beta)
	@$(MAKE) --no-print-directory setup-beta
else
	@[ -n "$(REMOTE)" ] || { echo "Abbruch: REMOTE fehlt (.env)" >&2; exit 1; }
	deploy/render-config.sh $(ENV_FILES)
	ssh $(REMOTE) "install -d -m 700 $(STAGE)"
	rsync -az deploy/ $(REMOTE):$(STAGE)/teamwerk-deploy/
	ssh $(REMOTE) "cd $(STAGE)/teamwerk-deploy && sudo DOMAIN=$(SOURCE_DOMAIN) bash setup-vps.sh"
endif

# Updates, Firewall, SSH nur per Schlüssel, fail2ban, sysctl, auditd;
# idempotent. SKIP_SSH=1 lässt sshd unangetastet.
harden-host: _check-remote ## Host härten (SKIP_SSH=1 ohne sshd, AUTO_REBOOT_TIME=HH:MM)
	ssh $(REMOTE) "install -d -m 700 $(STAGE)"
	rsync -az deploy/harden-host.sh $(REMOTE):$(STAGE)/harden-host.sh
	ssh -t $(REMOTE) "sudo SKIP_SSH=$(SKIP_SSH) AUTO_REBOOT_TIME=$(AUTO_REBOOT_TIME) bash $(STAGE)/harden-host.sh"
	@echo "Jetzt in einem ZWEITEN Terminal neu per SSH anmelden, bevor diese Sitzung endet."

create-admin-remote: export CREATE_ADMIN_PW = $(PASSWORD)
create-admin-remote: _check-env ## Admin auf dem Server anlegen (EMAIL= PASSWORD= NAME=)
	@# Passwort über stdin, nicht als Argument: sonst stünde es auf dem Server in
	@# ps bzw. /proc/*/cmdline und unquotiert im Remote-Shell-String.
	@printf '%s\n' "$$CREATE_ADMIN_PW" | ssh $(REMOTE) "$(AS_SERVICE_USER) $(REMOTE_BIN) create-admin --db $(DB_PATH) --email=$(EMAIL) --password-stdin --name='$(NAME)'"

# Die Beta hat keine VAPID-Schlüssel und sendet nicht. Läuft als root, weil
# nur root die Env-Datei (VAPID-Schlüssel) lesen darf.
push-test-remote: _check-env ## Test-Push senden (USER=<id> TITLE= BODY= URL=)
	ssh $(REMOTE) "sudo $(REMOTE_BIN) push-test --env=$(REMOTE_ENV_FILE) --db=$(DB_PATH) --user=$(USER) --title='$(TITLE)' --body='$(BODY)' --url='$(or $(URL),/)'"



# Datenpflege, die es für Prod nicht gibt. Pfade fest auf die Beta, unabhängig
# von ENV.
BETA_DIR := /var/lib/teamwerk-beta
BETA_DB  := $(BETA_DIR)/teamwerk.db
BETA_BIN := $(REMOTE_DIR)/teamwerk-beta

# = make setup-vps ENV=beta: Dienst, Env, Verzeichnisse, nginx,
# Zertifikat; idempotent.
setup-beta:
	@[ -n "$(BETA_BASE_URL)" ] || { echo "Abbruch: BETA_BASE_URL fehlt (.env)" >&2; exit 1; }
	deploy/render-config.sh $(ENV_FILES)
	ssh $(REMOTE) "install -d -m 700 $(STAGE)"
	rsync -az deploy/setup-beta.sh deploy/teamwerk-beta.service deploy/rendered/nginx-teamwerk-beta.conf $(REMOTE):$(STAGE)/teamwerk-beta-deploy/
	ssh $(REMOTE) "sudo HOST=$(BETA_DOMAIN) PORT=$(BETA_PORT) UI_VARIANT=$(BETA_UI_VARIANT) bash $(STAGE)/teamwerk-beta-deploy/setup-beta.sh"

# Ersetzt die Beta-DB; FORCE=1 nötig, wenn schon eine existiert.
seed-beta: ## Beta-DB aus anonymisierter ./teamwerk.db (FORCE=1)
	@ssh $(REMOTE) "test -f $(BETA_BIN)" || { echo "seed-beta: erst 'make deploy ENV=beta'"; exit 1; }
	@if ssh $(REMOTE) "sudo test -f $(BETA_DB)" && [ "$(FORCE)" != "1" ]; then \
		echo "seed-beta: $(BETA_DB) existiert bereits — mit FORCE=1 ersetzen"; exit 1; fi
	@mkdir -p $(BUILD_DIR)
	@bash deploy/beta-seed.sh $(BUILD_DIR)/beta-seed.db > $(BUILD_DIR)/beta-password.txt
	ssh $(REMOTE) "install -d -m 700 $(STAGE)"
	rsync -az $(BUILD_DIR)/beta-seed.db $(REMOTE):$(STAGE)/teamwerk-beta-seed.db
	ssh $(REMOTE) "sudo systemctl stop teamwerk-beta 2>/dev/null; \
		sudo rm -f $(BETA_DB) $(BETA_DB)-wal $(BETA_DB)-shm && \
		sudo mv $(STAGE)/teamwerk-beta-seed.db $(BETA_DB) && \
		sudo chown www-data:www-data $(BETA_DB) && \
		sudo -u www-data $(BETA_BIN) migrate up --db $(BETA_DB) && \
		sudo systemctl start teamwerk-beta"
	@rm -f $(BUILD_DIR)/beta-seed.db
	@echo "Beta-DB eingespielt. Logins: vorstand@beispiel.de / trainer@beispiel.de (und alle anderen anonymisierten Konten)"
	@echo "Passwort steht in $(BUILD_DIR)/beta-password.txt"

# DB, Dokumente, Protokolle, BWHV-PDFs; ohne Videos und Bilder.
# Ersetzt die Beta-Daten. Prod wird nur gelesen.
mirror-beta: ## Prod-Daten auf die Beta spiegeln (FORCE=1)
	@[ "$(FORCE)" = "1" ] || { echo "mirror-beta: ersetzt alle Beta-Daten durch einen Prod-Stand — mit FORCE=1 bestätigen"; exit 1; }
	ssh $(REMOTE) "install -d -m 700 $(STAGE)"
	rsync -az deploy/beta-mirror.sh $(REMOTE):$(STAGE)/teamwerk-beta-mirror.sh
	ssh $(REMOTE) "sudo bash $(STAGE)/teamwerk-beta-mirror.sh; rc=\$$?; rm -f $(STAGE)/teamwerk-beta-mirror.sh; exit \$$rc"


# ════════════════════════════════════════════════════════════════════════════
##@ Backup & Prod-Daten lokal
##| Prod-Stand lokal holen: make pull-db (und pull-files).
# ════════════════════════════════════════════════════════════════════════════

# Uploads = Tresor-Blobs (Profilfotos, SEPA-Mandat-PDFs).
# ENV=beta sichert nach ./backup/beta/<ts>/.
backup: _check-env ## DB + Uploads vom Server sichern → ./backup/<ts>/
	@echo "Erstelle DB-Backup ($(ENV)) auf VPS → $(BACKUP_DIR)/"
	@mkdir -p $(BACKUP_DIR)/uploads
	ssh $(REMOTE) "$(AS_SERVICE_USER) sqlite3 -readonly $(DB_PATH) '.backup /tmp/$(REMOTE_SERVICE)-backup.db'"
	scp $(REMOTE):/tmp/$(REMOTE_SERVICE)-backup.db $(BACKUP_DIR)/teamwerk.db
	ssh $(REMOTE) "rm -f /tmp/$(REMOTE_SERVICE)-backup.db"
	rsync -az $(REMOTE):$(UPLOAD_DIR_REMOTE)/ $(BACKUP_DIR)/uploads/
	@echo "Backup gespeichert: $(BACKUP_DIR)/"

# Dokumente, Beitragslauf, Chat-Media, Match-Report-Bilder,
# Trainingsnachweise.
backup-files: _check-env ## Datei-Blobs sichern (Dokumente, Media, Protokolle, …)
	@echo "Synchronisiere Datei-Blobs → $(BACKUP_DIR)/"
	@mkdir -p $(BACKUP_DIR)/files $(BACKUP_DIR)/beitragslauf-protokolle $(BACKUP_DIR)/media $(BACKUP_DIR)/match-report-images $(BACKUP_DIR)/training-diary
	@# files-Ordner (Dokumente-UI) — auf Prod immer vorhanden.
	rsync -az $(REMOTE):$(FILES_DIR_REMOTE)/ $(BACKUP_DIR)/files/
	@# Optionale Ordner mit test -d gaten, damit noch nicht angelegte
	@# Verzeichnisse den Backup-Lauf nicht abbrechen (Muster wie
	@# BEITRAGSLAUF_DIR).
	@if ssh $(REMOTE) "test -d $(BEITRAGSLAUF_DIR_REMOTE)"; then \
		rsync -az $(REMOTE):$(BEITRAGSLAUF_DIR_REMOTE)/ $(BACKUP_DIR)/beitragslauf-protokolle/; \
	else \
		echo "  ($(BEITRAGSLAUF_DIR_REMOTE) existiert noch nicht — übersprungen.)"; \
	fi
	@if ssh $(REMOTE) "test -d $(MEDIA_DIR_REMOTE)"; then \
		rsync -az $(REMOTE):$(MEDIA_DIR_REMOTE)/ $(BACKUP_DIR)/media/; \
	else \
		echo "  ($(MEDIA_DIR_REMOTE) existiert noch nicht — übersprungen.)"; \
	fi
	@if ssh $(REMOTE) "test -d $(MATCH_REPORT_IMAGE_DIR_REMOTE)"; then \
		rsync -az $(REMOTE):$(MATCH_REPORT_IMAGE_DIR_REMOTE)/ $(BACKUP_DIR)/match-report-images/; \
	else \
		echo "  ($(MATCH_REPORT_IMAGE_DIR_REMOTE) existiert noch nicht — übersprungen.)"; \
	fi
	@# Trainingsnachweise: die Retention löscht sie 90 Tage nach Saisonende
	@# unwiderruflich vom Server — ein Backup ist der einzige Rückweg.
	@if ssh $(REMOTE) "test -d $(BWHV_REPORT_DIR_REMOTE)"; then \
		rsync -az $(REMOTE):$(BWHV_REPORT_DIR_REMOTE)/ $(BACKUP_DIR)/bwhv-reports/; \
	fi
	@if ssh $(REMOTE) "test -d $(TRAINING_DIARY_DIR_REMOTE)"; then \
		rsync -az $(REMOTE):$(TRAINING_DIARY_DIR_REMOTE)/ $(BACKUP_DIR)/training-diary/; \
	else \
		echo "  ($(TRAINING_DIARY_DIR_REMOTE) existiert noch nicht — übersprungen.)"; \
	fi
	@echo "Backup gespeichert: $(BACKUP_DIR)/"

backup-videos: _check-env ## Videos sichern (GB-Bereich, bewusst separat)
	@echo "Prüfe Größe von $(VIDEO_STORAGE_DIR_REMOTE) auf $(REMOTE) …"
	@ssh $(REMOTE) "test -d $(VIDEO_STORAGE_DIR_REMOTE) && sudo du -sh $(VIDEO_STORAGE_DIR_REMOTE) 2>/dev/null || echo '  ($(VIDEO_STORAGE_DIR_REMOTE) existiert nicht)'"
	@mkdir -p $(BACKUP_DIR)/videos
	@if ssh $(REMOTE) "sudo test -d $(VIDEO_STORAGE_DIR_REMOTE)"; then \
		rsync -az --rsync-path='sudo rsync' $(REMOTE):$(VIDEO_STORAGE_DIR_REMOTE)/ $(BACKUP_DIR)/videos/; \
		echo "Videos gesichert: $(BACKUP_DIR)/videos/"; \
	else \
		echo "  Kein Video-Verzeichnis auf VPS — übersprungen."; \
	fi
	@# SpielWERK-Analysen leben mit den Videos (spielwerk-analyse) und werden mit ihnen gesichert.
	@if ssh $(REMOTE) "sudo test -d $(VIDEO_ANALYSIS_DIR_REMOTE)"; then \
		mkdir -p $(BACKUP_DIR)/video-analyses; \
		rsync -az --rsync-path='sudo rsync' $(REMOTE):$(VIDEO_ANALYSIS_DIR_REMOTE)/ $(BACKUP_DIR)/video-analyses/; \
		echo "Analysen gesichert: $(BACKUP_DIR)/video-analyses/"; \
	fi

restore-local: ## Letztes DB-Backup lokal einspielen (BACKUP=<dir>)
	@RESTORE="$${BACKUP:-$$(ls -dt $(BACKUP_ROOT)/20*/ 2>/dev/null | head -1)}"; \
	if [ -z "$$RESTORE" ] || [ ! -f "$$RESTORE/teamwerk.db" ]; then \
		echo "Fehler: kein Backup gefunden. Zuerst 'make backup' ausführen."; exit 1; \
	fi; \
	echo "WARNUNG: $(REPO_ROOT)/teamwerk.db und $(UPLOAD_DIR_LOCAL) werden mit Backup aus $$RESTORE überschrieben."; \
	printf "Fortfahren? [y/N] "; \
	read ans; \
	if [ "$$ans" = "y" ]; then \
		cp "$$RESTORE/teamwerk.db" $(REPO_ROOT)/teamwerk.db; \
		rm -f $(REPO_ROOT)/teamwerk.db-wal $(REPO_ROOT)/teamwerk.db-shm; \
		if [ -d "$$RESTORE/uploads" ]; then \
			mkdir -p $(UPLOAD_DIR_LOCAL) && rsync -a --delete "$$RESTORE/uploads/" $(UPLOAD_DIR_LOCAL)/; \
		fi; \
		echo "Restore abgeschlossen aus $$RESTORE."; \
	else \
		echo "Abgebrochen."; \
		exit 1; \
	fi

restore-local-files: ## Letztes Datei-Backup lokal einspielen (BACKUP=<dir>)
	@RESTORE="$${BACKUP:-$$(ls -dt $(BACKUP_ROOT)/20*/ 2>/dev/null | head -1)}"; \
	if [ -z "$$RESTORE" ] || { [ ! -d "$$RESTORE/files" ] && [ ! -d "$$RESTORE/beitragslauf-protokolle" ] && [ ! -d "$$RESTORE/media" ] && [ ! -d "$$RESTORE/match-report-images" ] && [ ! -d "$$RESTORE/training-diary" ]; }; then \
		echo "Fehler: kein Backup gefunden. Zuerst 'make backup-files' ausführen."; exit 1; \
	fi; \
	echo "WARNUNG: $(FILES_DIR_LOCAL), $(BEITRAGSLAUF_DIR_LOCAL), $(MEDIA_DIR_LOCAL), $(MATCH_REPORT_IMAGE_DIR_LOCAL) und $(TRAINING_DIARY_DIR_LOCAL) werden mit Backup aus $$RESTORE überschrieben."; \
	printf "Fortfahren? [y/N] "; \
	read ans; \
	if [ "$$ans" = "y" ]; then \
		if [ -d "$$RESTORE/files" ]; then \
			mkdir -p $(FILES_DIR_LOCAL) && rsync -a --delete "$$RESTORE/files/" $(FILES_DIR_LOCAL)/; \
		fi; \
		if [ -d "$$RESTORE/beitragslauf-protokolle" ]; then \
			mkdir -p $(BEITRAGSLAUF_DIR_LOCAL) && rsync -a --delete "$$RESTORE/beitragslauf-protokolle/" $(BEITRAGSLAUF_DIR_LOCAL)/; \
		fi; \
		if [ -d "$$RESTORE/media" ]; then \
			mkdir -p $(MEDIA_DIR_LOCAL) && rsync -a --delete "$$RESTORE/media/" $(MEDIA_DIR_LOCAL)/; \
		fi; \
		if [ -d "$$RESTORE/match-report-images" ]; then \
			mkdir -p $(MATCH_REPORT_IMAGE_DIR_LOCAL) && rsync -a --delete "$$RESTORE/match-report-images/" $(MATCH_REPORT_IMAGE_DIR_LOCAL)/; \
		fi; \
		if [ -d "$$RESTORE/training-diary" ]; then \
			mkdir -p $(TRAINING_DIARY_DIR_LOCAL) && rsync -a --delete "$$RESTORE/training-diary/" $(TRAINING_DIARY_DIR_LOCAL)/; \
		fi; \
		echo "Restore abgeschlossen aus $$RESTORE."; \
	else \
		echo "Abgebrochen."; \
		exit 1; \
	fi

restore-local-videos: ## Letztes Video-Backup lokal einspielen (BACKUP=<dir>)
	@RESTORE="$${BACKUP:-$$(ls -dt $(BACKUP_ROOT)/20*/ 2>/dev/null | head -1)}"; \
	if [ -z "$$RESTORE" ] || [ ! -d "$$RESTORE/videos" ]; then \
		echo "Fehler: kein Video-Backup gefunden. Zuerst 'make backup-videos' ausführen."; exit 1; \
	fi; \
	echo "WARNUNG: $(VIDEO_STORAGE_DIR_LOCAL) wird mit Backup aus $$RESTORE überschrieben (potentiell mehrere GB)."; \
	printf "Fortfahren? [y/N] "; \
	read ans; \
	if [ "$$ans" = "y" ]; then \
		mkdir -p $(VIDEO_STORAGE_DIR_LOCAL) && rsync -a --delete "$$RESTORE/videos/" $(VIDEO_STORAGE_DIR_LOCAL)/; \
		if [ -d "$$RESTORE/video-analyses" ]; then \
			mkdir -p $(VIDEO_ANALYSIS_DIR_LOCAL) && rsync -a --delete "$$RESTORE/video-analyses/" $(VIDEO_ANALYSIS_DIR_LOCAL)/; \
		fi; \
		echo "Restore abgeschlossen aus $$RESTORE."; \
	else \
		echo "Abgebrochen."; \
		exit 1; \
	fi

pull-db: backup restore-local ## Prod-DB holen: backup + restore-local

pull-files: backup-files restore-local-files ## Datei-Blobs holen: backup-files + restore-local-files

pull-videos: backup-videos restore-local-videos ## Videos holen: backup-videos + restore-local-videos


# ════════════════════════════════════════════════════════════════════════════
##@ Server-Umzug
##| Ablauf: server-bootstrap → server-sync-data (beliebig oft) → server-cutover.
# ════════════════════════════════════════════════════════════════════════════

# Ablauf: server-bootstrap (einmalig) → server-sync-data (beliebig oft) →
# server-cutover (finaler Umschalter). Siehe docs/operations/server-migration.md.

deploy-new: _check-prod-only _check-new-remote ## Bauen + ausrollen auf den Zielhost (NEW_REMOTE=)
	$(MAKE) deploy REMOTE=$(NEW_REMOTE_RESOLVED) REMOTE_DIR=$(NEW_REMOTE_DIR_RESOLVED)

_check-remote:
	@if [ -z "$(REMOTE)" ]; then \
		echo "Fehler: REMOTE nicht in .env gesetzt. Ohne Quelle kein Umzug."; \
		exit 1; \
	fi

_check-new-remote:
	@if [ -z "$(NEW_REMOTE_RESOLVED)" ]; then \
		echo "Fehler: NEW_REMOTE=<alias> oder REMOTE_NEW= in .env setzen."; \
		echo "Beispiel: make server-bootstrap NEW_REMOTE=teamwerkNeu"; \
		exit 1; \
	fi

_check-base-url-new:
	@if [ -z "$(BASE_URL_NEW)" ]; then \
		echo "Fehler: BASE_URL_NEW in .env fehlt."; \
		echo "Beispiel: BASE_URL_NEW=https://teamwerk.example.org"; \
		exit 1; \
	fi
	@case "$(BASE_URL_NEW)" in \
		https://*) ;; \
		*) echo "Fehler: BASE_URL_NEW muss mit 'https://' beginnen (aktuell: $(BASE_URL_NEW))"; exit 1;; \
	esac

server-bootstrap: _check-prod-only _check-remote _check-new-remote _check-base-url-new build ## Zielhost aufsetzen (Setup, Env, DB, Storage, Deploy)
	@echo ">>> Bootstrap: Quelle=$(REMOTE)  Ziel=$(NEW_REMOTE_RESOLVED)  Domain=$(NEW_DOMAIN)"
	@echo ">>> A) setup-vps auf Ziel"
	BASE_URL=$(BASE_URL_NEW) deploy/render-config.sh $(ENV_FILES)
	ssh $(NEW_REMOTE_RESOLVED) "install -d -m 700 $(STAGE)"
	rsync -az deploy/ $(NEW_REMOTE_RESOLVED):$(STAGE)/teamwerk-deploy/
	ssh $(NEW_REMOTE_RESOLVED) "cd $(STAGE)/teamwerk-deploy && sudo DOMAIN=$(NEW_DOMAIN) bash setup-vps.sh"
	@echo ">>> B) Env klonen (mit BASE_URL-Rewrite)"
	ssh $(REMOTE) "sudo cat /etc/teamwerk/env" \
		| sed -E "s|^BASE_URL=.*|BASE_URL=$(BASE_URL_NEW)|" \
		| ssh $(NEW_REMOTE_RESOLVED) "sudo tee /etc/teamwerk/env > /dev/null && sudo chmod 600 /etc/teamwerk/env"
	@echo ">>> C) Weitere Konfigurationsdateien aus /etc/teamwerk klonen (z. B. Monitoring-Tokens)"
	@for f in $$(ssh $(REMOTE) "sudo find /etc/teamwerk -maxdepth 1 -type f ! -name env -printf '%f\n'"); do \
		ssh $(REMOTE) "sudo cat /etc/teamwerk/$$f" \
			| ssh $(NEW_REMOTE_RESOLVED) "sudo tee /etc/teamwerk/$$f > /dev/null && sudo chmod 600 /etc/teamwerk/$$f"; \
		echo "    kopiert: $$f"; \
	done
	@echo ">>> D) Zielhost-Service stoppen (falls existent)"
	ssh $(NEW_REMOTE_RESOLVED) "sudo systemctl stop teamwerk 2>/dev/null || true"
	@echo ">>> E) DB-Snapshot Quelle → Ziel (sqlite3 .backup, WAL-safe)"
	ssh $(REMOTE) "sudo sqlite3 $(DB_PATH) '.backup /tmp/teamwerk-migration.db' && sudo chmod 600 /tmp/teamwerk-migration.db"
	ssh $(REMOTE) "sudo cat /tmp/teamwerk-migration.db" \
		| ssh $(NEW_REMOTE_RESOLVED) "sudo mkdir -p $(dir $(DB_PATH)) && sudo tee $(DB_PATH) > /dev/null && sudo rm -f $(DB_PATH)-wal $(DB_PATH)-shm"
	ssh $(REMOTE) "sudo rm -f /tmp/teamwerk-migration.db"
	@echo ">>> F) Storage-Ordner synchronisieren (Direkt-Rsync zwischen Remotes)"
	@for d in $(UPLOAD_DIR_REMOTE) $(FILES_DIR_REMOTE) $(MEDIA_DIR_REMOTE) $(BEITRAGSLAUF_DIR_REMOTE) $(MATCH_REPORT_IMAGE_DIR_REMOTE) $(TRAINING_DIARY_DIR_REMOTE) $(VIDEO_STORAGE_DIR_REMOTE) $(VIDEO_ANALYSIS_DIR_REMOTE); do \
		if ssh $(REMOTE) "sudo test -d $$d"; then \
			echo "    rsync $$d"; \
			ssh $(REMOTE) "sudo rsync -az -e 'ssh -o StrictHostKeyChecking=accept-new' $$d/ $(NEW_REMOTE_RESOLVED):$$d/" \
				|| { echo "    Direkt-Rsync fehlgeschlagen, fallback über Laptop-Disk"; \
				     TMP=$$(mktemp -d); \
				     rsync -az --rsync-path='sudo rsync' $(REMOTE):$$d/ $$TMP/ && rsync -az --rsync-path='sudo rsync' $$TMP/ $(NEW_REMOTE_RESOLVED):$$d/; \
				     rm -rf $$TMP; }; \
		else \
			echo "    übersprungen (Quelle hat kein $$d)"; \
		fi \
	done
	@echo ">>> G) Owner-Fix auf Ziel"
	ssh $(NEW_REMOTE_RESOLVED) "sudo chown -R www-data:www-data $(dir $(DB_PATH)) 2>/dev/null || true; sudo chown -R www-data:www-data /storage 2>/dev/null || true"
	@echo ">>> H) Binary deployen (mit umgebogenem REMOTE)"
	$(MAKE) deploy REMOTE=$(NEW_REMOTE_RESOLVED) REMOTE_DIR=$(NEW_REMOTE_DIR_RESOLVED)
	@echo ">>> I) Smoke-Test /api/healthz (IP + Host-Header)"
	@RESP=$$(ssh $(NEW_REMOTE_RESOLVED) "curl -k -s -H 'Host: $(NEW_DOMAIN)' https://localhost/api/healthz"); \
	echo "    Response: $$RESP"; \
	echo "$$RESP" | grep -q '"status":"ok"' && echo "$$RESP" | grep -q '"db":"ok"' \
		|| { echo "Fehler: /api/healthz auf Ziel nicht ok"; exit 1; }
	@echo ">>> J) BASE_URL auf Ziel verifizieren"
	@ssh $(NEW_REMOTE_RESOLVED) "sudo grep '^BASE_URL=' /etc/teamwerk/env"
	@echo ""
	@echo "Bootstrap fertig. Nächste Schritte:"
	@echo "  1. Testphase: /etc/hosts-Zeile lokal setzen: $$'\t'$(patsubst https://%,%,$(BASE_URL_NEW)) → Ziel-IP"
	@echo "  2. Bei Bedarf: make server-sync-data NEW_REMOTE=$(NEW_REMOTE_RESOLVED)"
	@echo "  3. DNS + Certbot: siehe docs/operations/server-migration.md Abschnitt 3"
	@echo "  4. Cutover: make server-cutover NEW_REMOTE=$(NEW_REMOTE_RESOLVED)"

# Überschreibt Testdaten auf dem Zielhost.
server-sync-data: _check-prod-only _check-remote _check-new-remote _check-base-url-new build ## DB + Storage erneut auf den Zielhost übertragen
	@if [ "$$MAKE_CONFIRMED" = "1" ]; then \
		echo ">>> Auto-Confirm (aus server-cutover)"; \
	else \
		printf "server-sync-data überschreibt DB und Storage auf $(NEW_REMOTE_RESOLVED) mit einem frischen Snapshot von $(REMOTE). Testdaten auf Ziel gehen verloren. Fortfahren? [y/N] "; \
		read ans; \
		case "$$ans" in y|Y) ;; *) echo "Abgebrochen." ; exit 1;; esac; \
	fi
	@echo ">>> Sync: Quelle=$(REMOTE)  Ziel=$(NEW_REMOTE_RESOLVED)"
	@echo ">>> A) Ziel-Service stoppen"
	ssh $(NEW_REMOTE_RESOLVED) "sudo systemctl stop teamwerk"
	@echo ">>> A2) Aktuelles Binary auf Ziel installieren (sonst kennt migrate in Schritt E neuere Schema-Versionen aus dem Snapshot nicht)"
	ssh $(NEW_REMOTE_RESOLVED) "install -d -m 700 $(STAGE)"
	rsync -az $(BUILD_DIR)/$(BINARY) $(NEW_REMOTE_RESOLVED):$(STAGE)/$(BINARY).new
	ssh $(NEW_REMOTE_RESOLVED) "sudo mv $(STAGE)/$(BINARY).new $(NEW_REMOTE_DIR_RESOLVED)/$(BINARY) && \
		sudo chown root:root $(NEW_REMOTE_DIR_RESOLVED)/$(BINARY) && sudo chmod 755 $(NEW_REMOTE_DIR_RESOLVED)/$(BINARY)"
	@echo ">>> B) DB-Snapshot Quelle → Ziel"
	ssh $(REMOTE) "sudo sqlite3 $(DB_PATH) '.backup /tmp/teamwerk-migration.db' && sudo chmod 600 /tmp/teamwerk-migration.db"
	ssh $(REMOTE) "sudo cat /tmp/teamwerk-migration.db" \
		| ssh $(NEW_REMOTE_RESOLVED) "sudo tee $(DB_PATH) > /dev/null && sudo rm -f $(DB_PATH)-wal $(DB_PATH)-shm"
	ssh $(REMOTE) "sudo rm -f /tmp/teamwerk-migration.db"
	@echo ">>> C) Storage-Ordner synchronisieren"
	@for d in $(UPLOAD_DIR_REMOTE) $(FILES_DIR_REMOTE) $(MEDIA_DIR_REMOTE) $(BEITRAGSLAUF_DIR_REMOTE) $(MATCH_REPORT_IMAGE_DIR_REMOTE) $(TRAINING_DIARY_DIR_REMOTE) $(VIDEO_STORAGE_DIR_REMOTE) $(VIDEO_ANALYSIS_DIR_REMOTE); do \
		if ssh $(REMOTE) "sudo test -d $$d"; then \
			echo "    rsync $$d"; \
			ssh $(REMOTE) "sudo rsync -az --delete -e 'ssh -o StrictHostKeyChecking=accept-new' $$d/ $(NEW_REMOTE_RESOLVED):$$d/" \
				|| { echo "    Direkt-Rsync fehlgeschlagen, fallback über Laptop-Disk"; \
				     TMP=$$(mktemp -d); \
				     rsync -az --delete --rsync-path='sudo rsync' $(REMOTE):$$d/ $$TMP/ && rsync -az --delete --rsync-path='sudo rsync' $$TMP/ $(NEW_REMOTE_RESOLVED):$$d/; \
				     rm -rf $$TMP; }; \
		fi \
	done
	@echo ">>> D) Owner-Fix auf Ziel"
	ssh $(NEW_REMOTE_RESOLVED) "sudo chown -R www-data:www-data $(dir $(DB_PATH)) 2>/dev/null || true; sudo chown -R www-data:www-data /storage 2>/dev/null || true"
	@echo ">>> E) migrate up auf Ziel (nach Snapshot; das in A2 installierte Binary bringt das Schema auf seinen Stand)"
	ssh $(NEW_REMOTE_RESOLVED) "$(NEW_REMOTE_DIR_RESOLVED)/$(BINARY) migrate up --db $(DB_PATH)"
	@echo ">>> F) Ziel-Service starten"
	ssh $(NEW_REMOTE_RESOLVED) "sudo systemctl start teamwerk"
	@echo ">>> G) Smoke-Test /api/healthz"
	@RESP=$$(ssh $(NEW_REMOTE_RESOLVED) "curl -k -s -H 'Host: $(NEW_DOMAIN)' https://localhost/api/healthz"); \
	echo "    Response: $$RESP"; \
	echo "$$RESP" | grep -q '"status":"ok"' && echo "$$RESP" | grep -q '"db":"ok"' \
		|| { echo "Fehler: /api/healthz auf Ziel nicht ok"; exit 1; }
	@echo "Sync fertig."

server-cutover: _check-prod-only _check-remote _check-new-remote _check-base-url-new ## Alt-Host auf 301-Redirect umschalten (final)
	@printf "server-cutover stoppt teamwerk auf $(REMOTE) und schaltet den Alt-Host auf 301 → $(BASE_URL_NEW). Ein letzter server-sync-data läuft davor. Fortfahren? [y/N] "; \
	read ans; \
	case "$$ans" in y|Y) ;; *) echo "Abgebrochen." ; exit 1;; esac
	@echo ">>> Cutover: Quelle=$(REMOTE) ($(SOURCE_DOMAIN))  Ziel=$(NEW_REMOTE_RESOLVED) ($(NEW_DOMAIN))"
	@echo ">>> A) Letzter Daten-Sync"
	MAKE_CONFIRMED=1 $(MAKE) server-sync-data NEW_REMOTE=$(NEW_REMOTE_RESOLVED)
	@echo ">>> B) Alt-Host: teamwerk-Service stoppen und disablen"
	ssh $(REMOTE) "sudo systemctl stop teamwerk && sudo systemctl disable teamwerk"
	@echo ">>> C) Alt-Host: Nginx-Config-Backup"
	ssh $(REMOTE) "sudo cp /etc/nginx/sites-available/$(SOURCE_DOMAIN) /etc/nginx/sites-available/$(SOURCE_DOMAIN).$(TS).bak && echo '    Backup: /etc/nginx/sites-available/$(SOURCE_DOMAIN).$(TS).bak'"
	@echo ">>> D) Alt-Host: Redirect-Config deployen"
	sed "s|{{SOURCE_DOMAIN}}|$(SOURCE_DOMAIN)|g; s|{{NEW_BASE_URL}}|$(BASE_URL_NEW)|g" deploy/nginx-redirect.conf \
		| ssh $(REMOTE) "sudo tee /etc/nginx/sites-available/$(SOURCE_DOMAIN) > /dev/null"
	@echo ">>> E) nginx -t und reload"
	ssh $(REMOTE) "sudo nginx -t && sudo systemctl reload nginx" \
		|| { echo "Fehler: nginx-Reload fehlgeschlagen — Backup zurücksichern und teamwerk-Service manuell starten"; exit 1; }
	@echo ">>> F) Verifikation: Redirect aktiv"
	@STATUS=$$(ssh $(REMOTE) "curl -k -s -o /dev/null -w '%{http_code}' -H 'Host: $(SOURCE_DOMAIN)' https://localhost/api/healthz"); \
	if [ "$$STATUS" != "301" ]; then \
		echo "Fehler: Erwartet HTTP 301 auf Alt-Host, bekommen: $$STATUS"; \
		exit 1; \
	fi; \
	echo "    /api/healthz auf Alt-Host liefert 301 (Redirect aktiv)"
	@echo ""
	@echo "Cutover fertig. Nachpflege (manuell):"
	@echo "  1. Externe Monitore umhängen: URL → $(BASE_URL_NEW)/api/healthz"
	@echo "  2. User informieren (Push/Broadcast/Vorstandsansage) — Kernpunkte:"
	@echo "     • Neue URL: $(BASE_URL_NEW)"
	@echo "     • Bookmarks werden per 301 weitergeleitet"
	@echo "     • PWA-Nutzer: alte PWA vom Homescreen löschen, neue URL aufrufen,"
	@echo "       „Zum Homescreen hinzufügen\" erneut, Push neu erlauben"
	@echo "  3. Push-Endpoints der alten Origin sterben mit HTTP 410 → automatisches Cleanup"


# ════════════════════════════════════════════════════════════════════════════
##@ Werkzeuge
##| tools/geo (nur macOS): Hallen-Koordinaten ermitteln, prüfen, importieren.
##| Schulungsfolien: docs/schulung/HOWTO.md.
# ════════════════════════════════════════════════════════════════════════════

HALLEN_OUT ?= tools/geo/hallen-koordinaten.csv

geo: ## Hallen-Koordinaten-Werkzeug bauen (braucht swiftc)
	@$(MAKE) --no-print-directory -C tools/geo build GO="$(GO)"

geo-test: ## Tests von tools/geo (nicht Teil von make test)
	@$(MAKE) --no-print-directory -C tools/geo test GO="$(GO)"

# Dauert Stunden; setzt fort, von vorn nur mit NEU=1. HALLEN_OUT=… optional.
hallen-koordinaten: geo ## Koordinaten ermitteln (HALLEN=<csv> [LIMIT= NEU=1])
	@test -n "$(HALLEN)" || { echo "HALLEN=<Pfad zur Hallenliste.csv> angeben (BWHV-Liste oder Gesamtexport)"; exit 1; }
	tools/geo/bin/geo -hallen "$(HALLEN)" -out "$(HALLEN_OUT)" $(if $(LIMIT),-limit $(LIMIT)) $(if $(NEU),-neu)
	@$(MAKE) --no-print-directory hallen-pruefen

hallen-pruefen: geo ## Zeilen mit pruefen=ja auflisten (vor dem Import)
	@test -f "$(HALLEN_OUT)" || { echo "$(HALLEN_OUT) fehlt — erst make hallen-koordinaten HALLEN=…"; exit 1; }
	@tools/geo/bin/geo -pruefen "$(HALLEN_OUT)"



folien: ## Schulungsfolien erzeugen → docs/schulung/folien/
	@python3 docs/schulung/tools/folien.py

schulung: folien ## Folien + Screenshots aus erfundenen Demo-Daten
	@GO="$(GO)" bash docs/schulung/tools/build.sh

folien-export: ## Folien als eine HTML-Datei und PDF → docs/schulung/ausgabe/ (nach make schulung)
	@node docs/schulung/tools/export.mjs

ui-vergleich: ## Bildpaare alt/neu (UI_VARIANT=matchday) aus erfundenen Demo-Daten; FILTER=<task>
	@GO="$(GO)" bash scripts/ui-vergleich.sh


# ════════════════════════════════════════════════════════════════════════════
# Interne Prüfungen (Voraussetzungen der Targets oben, nicht direkt aufrufen)
# ════════════════════════════════════════════════════════════════════════════

# Branch-Bindung (siehe ENV-Block oben). Prüft VOR dem Build: Prod nur vom
# Branch prod (zeigt immer auf das zuletzt beförderte Tag) oder einem
# vX.Y.Z-Tag (ein Deploy-Workflow checkt das Tag detached aus), Beta von main oder einem
# Tag; uncommittete Änderungen an versionierten Dateien brechen ab, sonst wäre
# „von main deployt" keine Aussage über den Stand.
_check-branch:
	@if [ "$(ALLOW_BRANCH)" = "1" ]; then echo "WARNUNG: Branch-Bindung für ENV=$(ENV) übersprungen (ALLOW_BRANCH=1)"; exit 0; fi; \
	branch=$$(git rev-parse --abbrev-ref HEAD); \
	tag=$$(git describe --exact-match --tags --match 'v[0-9]*.[0-9]*.[0-9]*' HEAD 2>/dev/null || true); \
	if [ -n "$$(git status --porcelain --untracked-files=no)" ]; then \
		echo "Abbruch: uncommittete Änderungen — ENV=$(ENV) deployt nur committete Stände (Notausgang ALLOW_BRANCH=1)." >&2; exit 1; fi; \
	if [ "$$branch" != "$(DEPLOY_BRANCH)" ] && [ -z "$$tag" ]; then \
		echo "Abbruch: ENV=$(ENV) wird nur vom Branch $(DEPLOY_BRANCH) oder einem vX.Y.Z-Tag deployt (aktuell: $$branch)." >&2; exit 1; fi; \
	echo "Branch-Bindung OK: ENV=$(ENV), $${tag:-$$branch} @ $$(git rev-parse --short HEAD)"

# PREBUILT=<pfad>: fertiges Binary (Release-Asset) statt Build. „Asset gehört zu
# Tag": der Checkout muss genau auf einem vX.Y.Z-Tag stehen — Makefile, Unit und
# Backup-Skript kommen aus diesem Checkout — und <pfad>.sha256 muss zum Binary
# passen. Gilt auch mit ALLOW_BRANCH=1.
_check-prebuilt:
	@test -f "$(PREBUILT)" || { echo "Abbruch: PREBUILT=$(PREBUILT) existiert nicht." >&2; exit 1; }
	@test -f "$(PREBUILT).sha256" || { echo "Abbruch: $(PREBUILT).sha256 fehlt." >&2; exit 1; }
	@tag=$$(git describe --exact-match --tags --match 'v[0-9]*.[0-9]*.[0-9]*' HEAD 2>/dev/null) \
		|| { echo "Abbruch: PREBUILT verlangt einen Checkout genau auf einem vX.Y.Z-Tag." >&2; exit 1; }; \
	want=$$(cut -d' ' -f1 "$(PREBUILT).sha256"); \
	if command -v sha256sum >/dev/null 2>&1; then have=$$(sha256sum "$(PREBUILT)" | cut -d' ' -f1); \
	else have=$$(shasum -a 256 "$(PREBUILT)" | cut -d' ' -f1); fi; \
	[ -n "$$want" ] && [ "$$want" = "$$have" ] \
		|| { echo "Abbruch: Prüfsumme von $(PREBUILT) passt nicht zu $(PREBUILT).sha256." >&2; exit 1; }; \
	echo "Prebuilt OK: $(PREBUILT) gehört zu $$tag ($$have)"

# Schutz der Prod-Instanz vor Beta-Aufrufen: jeder Pfad und Dienstname einer
# ENV=beta-Operation muss „teamwerk-beta" enthalten. Durch den ENV-Block gilt
# das per Konstruktion; der Check fängt künftige Tippfehler dort ab.
_check-env:
ifeq ($(ENV),beta)
	@for v in "$(REMOTE_DATA)" "$(REMOTE_ENV_FILE)" "$(REMOTE_SERVICE)" "$(REMOTE_BIN)" "$(DB_PATH)" "$(VIDEO_STORAGE_DIR_REMOTE)"; do \
		case "$$v" in *teamwerk-beta*) ;; *) echo "Abbruch: ENV=beta zeigt auf '$$v' — kein Beta-Pfad" >&2; exit 1 ;; esac; \
	done
	@ssh $(REMOTE) "test -f $(REMOTE_ENV_FILE)" || { echo "Beta nicht eingerichtet — erst 'make setup-vps ENV=beta'" >&2; exit 1; }
else
	@true
endif

# Targets, die es nur für Prod gibt (Server-Umzug).
_check-prod-only:
	@[ "$(ENV)" = prod ] || { echo "Abbruch: dieses Target gibt es nur für ENV=prod" >&2; exit 1; }

# Mit PREBUILT kein Build. Prebuilt- und Branch-Prüfung laufen vor _check-env
# (das bei ENV=beta schon per ssh nachsieht), also vor jedem Serverkontakt.
DEPLOY_ARTIFACT := $(or $(PREBUILT),$(BUILD_DIR)/$(BINARY))

# Smoke-Test der gewählten Umgebung (Port aus ihrer Env-Datei).
_smoke:
	@echo "Smoke-Test $(REMOTE_SERVICE): warte auf /api/healthz (bis 30s)..."
	@ssh $(REMOTE) 'PORT=$$(sudo grep -E "^PORT=" $(REMOTE_ENV_FILE) | cut -d= -f2-); PORT=$${PORT:-$(REMOTE_PORT)}; \
		ok=0; \
		for i in $$(seq 1 15); do \
			if curl -fsS "http://127.0.0.1:$$PORT/api/healthz" > /dev/null 2>&1; then ok=1; break; fi; \
			sleep 2; \
		done; \
		if [ "$$ok" != "1" ]; then \
			echo "systemctl status $(REMOTE_SERVICE):" >&2; \
			sudo systemctl status $(REMOTE_SERVICE) --no-pager | tail -20 >&2; \
			echo "$(SMOKE_FAIL)" >&2; \
			exit 1; \
		fi; \
		echo "Smoke-Test OK ($(REMOTE_SERVICE), Port $$PORT)."' || exit 1

