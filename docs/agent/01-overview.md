# Overview

TeamWERK — internal management platform for handball clubs (members, teams, events, duties,
communication, fees). Every club runs its own instance (single tenant, one binary + SQLite on a
small VPS); name, logo and colours come from configuration, never from code.

**Stack:** Go 1.26 + Chi v5 · SQLite (WAL, `modernc.org/sqlite`, no CGo) · React 19 + Tailwind v4 · Vite · JWT auth.

**Structure:** Entry point `cmd/teamwerk/main.go` (`embed.FS`, subcommands such as `migrate`/`scheduler:run`/`create-admin`/`gen-vapid`; builds `app.Handlers` and mounts `app.BuildRouter`). The **route tree with all auth tiers is in `internal/app/router.go` (`BuildRouter`)**. One package per domain under `internal/` (`auth`, `members`, `duties`, `games`, …). Migrations in `internal/db/migrations/`. Frontend in `web/` (Vite + React; `App.tsx` = route tree, `lib/api.ts` = Axios with auto refresh, one file per route in `pages/`). Deploy scripts in `deploy/`. When needed, explore with `ls`/glob instead of relying on memory.

**Desktop apps** have their own repositories: TeamWERK-VideoEncoder (`teamwerk-oss-videoencoder`) and TeamWERK-VideoAnalyse (`teamwerk-oss-videoanalyse`, formerly SpielWERK — technical names such as `SPIELWERK_DIR` and `/api/spielwerk/…` remain).
