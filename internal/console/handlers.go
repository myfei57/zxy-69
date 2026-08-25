package console

import (
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func (d *Dependencies) handleUnload(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Amount float64 `json:"amount"`
	}
	_ = json.NewDecoder(r.Body).Decode(&request)
	d.Truck.Unload(request.Amount)
	_ = d.Truck.UnloadEnd()
	d.Recorder.Record("unload", request.Amount)
	writeJSON(w, map[string]any{
		"vented":       d.Vent.Released(),
		"disconnected": d.Truck.Disconnected(),
	})
}

func (d *Dependencies) handleCharge(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Target float64 `json:"target"`
	}
	_ = json.NewDecoder(r.Body).Decode(&request)
	allowed := d.Bank.AllowRamp(d.Bank.ID, request.Target)
	_ = d.Compressor.Charge(d.Bank.ID, request.Target, d.Bank)
	d.Meter.Add(request.Target)
	writeJSON(w, map[string]any{
		"allowed": allowed,
		"running": d.Compressor.IsRunning(),
	})
}

func (d *Dependencies) handleStop(w http.ResponseWriter, r *http.Request) {
	d.Bank.Isolate()
	_ = d.Compressor.StopFlow(d.Bank)
	d.Recorder.Record("stop", d.Meter.Total())
	writeJSON(w, map[string]any{
		"isolated": d.Bank.Isolated(),
		"running":  d.Compressor.IsRunning(),
	})
}

func (d *Dependencies) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"vent":     d.Vent.Status(),
		"fan":      d.Fan.Speed(),
		"pressure": d.Dispenser.Pressure(),
		"unloads":  d.Recorder.Count("unload"),
		"total":    d.Meter.Total(),
	})
}

func (d *Dependencies) handleFill(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Vehicle string  `json:"vehicle"`
		Rate    float64 `json:"rate"`
		Target  float64 `json:"target"`
	}
	_ = json.NewDecoder(r.Body).Decode(&request)
	d.Cooler.SetReady(true)
	_ = d.CoolRamp.Apply(d.Cooler)
	valveErr := d.Dispenser.StartFill(d.Cooler)
	d.Meter.SetRate(request.Rate)
	stepErr := d.Dispenser.AdvancePressure(d.Meter, request.Rate, request.Target)
	started := d.Dispenser.BeginFill(request.Vehicle)
	d.Queue.Enqueue(request.Vehicle)
	_ = d.Store.WriteAtomic("fill-"+request.Vehicle, map[string]any{
		"vehicle": request.Vehicle,
		"target":  request.Target,
	})
	writeJSON(w, map[string]any{
		"valve_open": d.Dispenser.ValveOpen(),
		"pressure":   d.Dispenser.Pressure(),
		"started":    started,
		"valve_err":  valveErr != nil,
		"step_err":   stepErr != nil,
		"cooler":     d.Cooler.Temperature(),
		"cool_done":  d.CoolRamp.Done(d.Cooler),
	})
}

func (d *Dependencies) handleLeak(w http.ResponseWriter, r *http.Request) {
	d.Detector.Alarm()
	d.Detector.Clear()
	writeJSON(w, map[string]any{
		"active": d.Detector.Active(),
		"fan":    d.Fan.Speed(),
		"latch":  d.Fan.Latch(),
	})
}
