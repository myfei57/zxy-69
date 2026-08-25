package main

import (
	"net/http"
	"os"
	"path/filepath"

	"hydrogenrefuel/internal/audit"
	"hydrogenrefuel/internal/buffer"
	"hydrogenrefuel/internal/comp"
	"hydrogenrefuel/internal/console"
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

func main() {
	ventManager := vent.NewManager()
	fan := vent.NewFan()
	outlet := vent.NewSetpoint()
	purge := vent.NewPurge(1.2)

	truckUnit := truck.NewTruck("truck-01", ventManager)
	compressor := comp.NewCompressor(outlet)
	surge := comp.NewSurgeDetector(0.4, 12)
	bank := buffer.NewBank("bank-01", 900)
	manifold := buffer.NewManifold()
	manifold.Add(bank)
	account := buffer.NewAccount(bank)
	dispenser := disp.NewDispenser()
	ladder := disp.NewLadder([]disp.LadderStage{
		{Name: "prefill", Pressure: 0, FlowLimit: 0.2},
		{Name: "ramp", Pressure: 5, FlowLimit: 0.4},
		{Name: "full", Pressure: 20, FlowLimit: 0.8},
	})
	nozzle := disp.NewNozzleThermal(60)
	cooler := cool.NewCooler()
	coolRamp := cool.NewRamp(20, 1.5)
	meter := flow.NewMeter()
	history := flow.NewHistory(24)
	flowAlarm := flow.NewAlarm(0.8)
	queueUnit := queue.NewQueue()
	detector := leak.NewDetector(fan, 30)
	threshold := leak.NewThreshold(25)
	recorder := audit.NewRecorder()

	storageDir := filepath.Join(os.TempDir(), "hydrogenrefuel")
	fileStore := store.NewFileStore(storageDir)
	registry := ns.NewRegistry()
	registry.Put(ns.NewStation("station-01", "North Hydrogen Station", storageDir))

	deps := &console.Dependencies{
		Registry:   registry,
		Reference:  ns.Location{Longitude: 121.46, Latitude: 31.22, Altitude: 12},
		Truck:      truckUnit,
		Compressor: compressor,
		Surge:      surge,
		Bank:       bank,
		Manifold:   manifold,
		Account:    account,
		Dispenser:  dispenser,
		Ladder:     ladder,
		Nozzle:     nozzle,
		Cooler:     cooler,
		CoolRamp:   coolRamp,
		Vent:       ventManager,
		Purge:      purge,
		Fan:        fan,
		Detector:   detector,
		Threshold:  threshold,
		Meter:      meter,
		History:    history,
		FlowAlarm:  flowAlarm,
		Queue:      queueUnit,
		Recorder:   recorder,
		Store:      fileStore,
	}

	server := &http.Server{Addr: ":8080", Handler: console.NewRouter(deps)}
	_ = server.ListenAndServe()
}
