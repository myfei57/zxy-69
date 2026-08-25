package console

import (
	"net/http"

	"hydrogenrefuel/internal/flow"
	"hydrogenrefuel/internal/ns"
)

func (d *Dependencies) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	bank := d.Bank
	account := d.Account
	compressor := d.Compressor
	truckUnit := d.Truck
	surge := d.Surge
	ladder := d.Ladder
	nozzle := d.Nozzle
	history := d.History
	alarm := d.FlowAlarm
	purge := d.Purge
	threshold := d.Threshold

	latestEvent, hasLatest := d.Recorder.Latest("unload")
	auditJSON, auditErr := d.Recorder.JSON()
	sequence := d.Dispenser.Sequence(20, 5)

	writeJSON(w, map[string]any{
		"truck":          truckUnit.Snapshot(),
		"truck_ratio":    truckUnit.PressureRatio(900),
		"truck_route":    truckUnit.RouteMeters(2.5, 60),
		"truck_left":     truckUnit.TransferRemaining(900, 120),
		"truck_venting":  truckUnit.IsStage(2),
		"truck_next":     truckUnit.NextStage(),
		"compressor":     compressor.Snapshot(55),
		"load_percent":   compressor.Throttle(55, 100),
		"at_target":      compressor.AtTarget(0, 0.5),
		"efficiency":     compressor.Efficiency(80, 55),
		"bank_ratio":     bank.FillRatio(),
		"bank_revision":  bank.Revision(),
		"bank_headroom":  bank.Headroom(),
		"bank_needs":     bank.NeedsCharge(300),
		"bank_group":     bank.GroupCapacity(3),
		"bank_chargeable": bank.Chargeable(80),
		"bank_under":     bank.Under(450),
		"bank_over":      bank.Over(450),
		"manifold":       d.Manifold.TotalPressure(),
		"delivered":      account.Delivered(),
		"remaining":      account.Remaining(),
		"surge_variance": surge.Variance(),
		"surge_mean":     surge.Mean(),
		"surge":          surge.Triggered(),
		"ladder_total":   ladder.Total(),
		"nozzle":         nozzle.Temperature(),
		"nozzle_hot":     nozzle.Overheated(),
		"ready_to_fill":  d.Dispenser.ReadyToFill(),
		"fill_estimate":  d.Dispenser.EstimateFill(20, 0.4),
		"fill_sequence":  sequence,
		"density":        flow.DensityAt(25),
		"cooler_stable":  d.Cooler.Stable(30),
		"rate_avg":       history.Average(),
		"rate_peak":      history.Peak(),
		"rate_over":      d.Meter.OverLimit(0.8),
		"meter_remaining": d.Meter.Remaining(50),
		"flow_alarm":     alarm.Triggered(),
		"purge":          purge.Exchanged(),
		"purge_needed":   d.Vent.PurgeNeeded(0.5),
		"vent_cycles":    d.Vent.VentCycles(0.3),
		"ppm":            threshold.Level(),
		"leak":           threshold.Triggered(),
		"leak_latched":   d.Detector.Latched(),
		"distance_km":    ns.DistanceKm(d.Reference, ns.Location{Longitude: 121.47, Latitude: 31.23}),
		"station_count":  d.Registry.Count(),
		"station_ids":    d.Registry.IDs(),
		"found_by_name":  func() bool { _, ok := d.Registry.Find("North Hydrogen Station"); return ok }(),
		"latest_event":   latestEvent,
		"has_latest":     hasLatest,
		"recorder_empty": d.Recorder.Empty(),
		"store_exists":   d.Store.Exists("fill"),
		"queue_contains": d.Queue.Contains("truck-07"),
		"queue_position": d.Queue.Position("truck-07"),
		"queue_bay":      d.Queue.RoundRobin(4),
		"store_dir":      d.Store.Dir(),
		"store_count":    d.Store.Count(),
		"stations":       d.Registry.Telemetry(),
		"audit_json":     string(auditJSON),
		"audit_json_err": auditErr != nil,
	})
}

func (d *Dependencies) handleValidate(w http.ResponseWriter, r *http.Request) {
	stations := d.Registry.List()
	problems := make(map[string][]string)
	for _, station := range stations {
		station.SetLocation(d.Reference)
		problems[station.ID] = station.Validate()
	}
	capacity := ns.Capacity{DailyKilograms: 1200, Bays: 4, PressureMPa: 35}
	writeJSON(w, map[string]any{
		"effective": capacity.EffectiveDaily(4),
		"pressure_ok": capacity.WithinPressure(35),
		"problems":    problems,
	})
}
