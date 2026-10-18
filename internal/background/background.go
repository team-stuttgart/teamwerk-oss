// Package background startet Hintergrundarbeit (Benachrichtigungs-Fan-out,
// asynchrone Nebenläufer außerhalb des HTTP-Pfads) in einer eigenen Goroutine,
// ohne dass ein Panic darin den gesamten Serverprozess mitreißt
// (Betriebshärtung Welle 2, design.md Entscheidung 2 — das Pendant zu
// health.Recoverer für den HTTP-Pfad).
//
// Jede vom Domänencode gestartete Goroutine MUSS über Go (oder die dünne
// notify.SendAsync-Fassade darüber) laufen. Ausnahmen (Hub-Kanal-Fan-out,
// der Video-Transcode-Worker mit eigenem ctx-Shutdown) sind bewusst außerhalb
// der Prüfung — siehe internal/arch/goroutine_test.go.
package background

import (
	"log/slog"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

// panicsTotal zählt abgefangene Background-Job-Panics seit Prozessstart.
// Exponiert als teamwerk_background_panics_total (internal/health), neben
// teamwerk_panics_total (HTTP-Handler-Panics via health.Recoverer) — zwei
// getrennte Zähler für zwei getrennte Pfade.
var panicsTotal atomic.Int64

// running zählt laufende Jobs, damit Tests und das Herunterfahren auf sie
// warten können (Wait). Bewusst keine sync.WaitGroup: deren Add bei Stand 0
// darf nicht nebenläufig zu Wait passieren — beim Herunterfahren oder in Tests
// starten aber noch Jobs, während jemand wartet.
var (
	runningMu   sync.Mutex
	runningCond = sync.NewCond(&runningMu)
	running     int
)

// Go startet fn in einer eigenen Goroutine. Ein Panic in fn wird abgefangen,
// strukturiert geloggt (inkl. Stacktrace) und in panicsTotal gezählt statt den
// Prozess zu beenden. name identifiziert den Job in Log und Metrik (z. B.
// "notify.Send", "chat.pushFn") — konventionell "<Paket>.<Zweck>".
func Go(name string, fn func()) {
	runningMu.Lock()
	running++
	runningMu.Unlock()
	go func() {
		defer func() {
			runningMu.Lock()
			running--
			if running == 0 {
				runningCond.Broadcast()
			}
			runningMu.Unlock()
		}()
		run(name, fn)
	}()
}

// GoDaemon startet eine dauerhafte Schleife (Poller, Writer, Verbraucher), die
// mit ihrem eigenen Context endet. Panic-Schutz wie bei Go, aber nicht in Wait
// gezählt — sonst warteten Tests und Herunterfahren auf ein Ende, das erst der
// Context bringt.
func GoDaemon(name string, fn func()) {
	go run(name, fn)
}

// Each ruft fn(0) … fn(n-1) mit höchstens limit gleichzeitigen Aufrufen auf
// und kehrt erst zurück, wenn alle fertig sind. Für Fan-outs (Push je
// Subscription, Mail je Empfänger), die sonst je Empfänger eine eigene
// Goroutine bzw. Verbindung aufmachten: bei einer vereinsweiten Mitteilung
// waren das Hunderte gleichzeitig. Ein Panic in fn trifft nur diesen Aufruf.
func Each(name string, n, limit int, fn func(i int)) {
	limit = max(1, min(limit, n))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range limit {
		wg.Go(func() {
			for {
				i := int(next.Add(1) - 1)
				if i >= n {
					return
				}
				run(name, func() { fn(i) })
			}
		})
	}
	wg.Wait()
}

func run(name string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("background panic",
				"job", name,
				"panic", r,
				"stack", string(debug.Stack()),
			)
			panicsTotal.Add(1)
		}
	}()
	fn()
}

// Wait blockiert, bis kein über Go gestarteter Job mehr läuft — auch solche,
// die währenddessen weitere Jobs starten. Für Tests, die nach einem Request das
// Ergebnis eines asynchronen Versands prüfen, und für das Herunterfahren.
// Jederzeit nebenläufig zu Go aufrufbar.
func Wait() {
	runningMu.Lock()
	for running > 0 {
		runningCond.Wait()
	}
	runningMu.Unlock()
}

// WaitTimeout wartet wie Wait, höchstens d lang, und meldet, ob alle Jobs
// fertig wurden. Für Stellen, die nicht hängen dürfen: Herunterfahren und das
// Aufräumen in Tests (Wait zählt prozessweit — auch die Jobs paralleler Tests).
func WaitTimeout(d time.Duration) bool {
	done := make(chan struct{})
	go func() { Wait(); close(done) }()
	select {
	case <-done:
		return true
	case <-time.After(d):
		return false
	}
}

// PanicsTotal liefert die Anzahl bisher abgefangener Background-Job-Panics.
func PanicsTotal() int64 { return panicsTotal.Load() }
