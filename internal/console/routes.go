package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"hydrogenrefuel/internal/audit"
	"hydrogenrefuel/internal/buffer"
	"hydrogenrefuel/internal/comp"
	"hydrogenrefuel/internal/cool"
	"hydrogenrefuel/internal/disp"
	"hydrogenrefuel/internal/flow"
	"hydrogenrefuel/internal/leak"
	"hydrogenrefuel/internal/ns"
	"hydrogenrefuel/internal/queue"
	"hydrogenrefuel/internal/store"
	"hydrogenrefuel/internal/truck"
	"hydrogenrefuel/internal/vent"
)

type Dependencies struct {
	Registry   *ns.Registry
	Reference  ns.Location
	Truck      *truck.Truck
	Compressor *comp.Compressor
	Surge      *comp.SurgeDetector
	Bank       *buffer.Bank
	Manifold   *buffer.Manifold
	Account    *buffer.Account
	Dispenser  *disp.Dispenser
	Ladder     *disp.Ladder
	Nozzle     *disp.NozzleThermal
	Cooler     *cool.Cooler
	CoolRamp   *cool.Ramp
	Vent       *vent.Manager
	Purge      *vent.Purge
	Fan        *vent.Fan
	Detector   *leak.Detector
	Threshold  *leak.Threshold
	Meter      *flow.Meter
	History    *flow.History
	FlowAlarm  *flow.Alarm
	Queue      *queue.Queue
	Recorder   *audit.Recorder
	Store      *store.FileStore
}

func NewRouter(deps *Dependencies) *chi.Mux {
	router := chi.NewRouter()
	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})
	router.Get("/station", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, deps.Registry.List())
	})
	router.Get("/status", deps.handleStatus)
	router.Post("/unload", deps.handleUnload)
	router.Post("/charge", deps.handleCharge)
	router.Post("/stop", deps.handleStop)
	router.Post("/fill", deps.handleFill)
	router.Post("/leak", deps.handleLeak)
	router.Get("/telemetry", deps.handleTelemetry)
	router.Get("/validate", deps.handleValidate)
	router.Post("/ops", deps.handleOps)
	router.Get("/selfcheck", deps.handleSelfCheck)
	return router
}
