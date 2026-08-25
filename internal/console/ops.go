package console

import (
	"net/http"

	"hydrogenrefuel/internal/buffer"
	"hydrogenrefuel/internal/comp"
	"hydrogenrefuel/internal/cool"
	"hydrogenrefuel/internal/disp"
	"hydrogenrefuel/internal/flow"
	"hydrogenrefuel/internal/leak"
	"hydrogenrefuel/internal/ns"
	"hydrogenrefuel/internal/vent"
)

func (d *Dependencies) handleOps(w http.ResponseWriter, r *http.Request) {
	startup := comp.NewStartup([]string{"precharge", "spin", "load"})
	started := d.Compressor.RunStartup(startup)
	startupRemaining := startup.Remaining()
	cooldown := d.Compressor.Cooldown(3)
	safeUnload := d.Truck.SafeUnload(12, 900)
	setpointOK := d.Compressor.Setpoint(18)
	cascaded := d.Vent.Cascade(0.05)
	recovered := d.Compressor.Recover(6)
	d.Cooler.SetTarget(18)
	calibratedRate := d.Meter.Calibrate(1.01)
	calibratedFan := d.Detector.Calibrate(28)
	tripped := d.Vent.Trip(0.1)
	pressureStepped := d.Dispenser.PressureStep(2.5)

	secondary := buffer.NewBank("bank-02", 600)
	_ = d.Bank.Transfer(secondary, 120)
	corrected := d.Bank.CorrectedPressure(25)

	profile := disp.NewProfile([]float64{1, 2, 3})
	transaction := disp.NewTransaction("truck-07", profile)
	transaction.Record(2.5)
	ratio := transaction.Ratio()

	exchange := cool.NewExchange(4, 8, 0.7)
	exchange.Apply(d.Cooler)
	cooling := exchange.Cooling()

	mass := flow.VolumeToMass(3.2, 0.0899)
	volume := flow.MassToVolume(mass, 0.0899)

	sensors := leak.NewSensorArray(4)
	sensors.Set(0, 18)
	sensors.Set(1, 31)

	network := ns.NewNetwork()
	for _, station := range d.Registry.List() {
		station.SetLocation(d.Reference)
		network.Add(station)
	}
	nearest, distance, nearestOK := network.Nearest(d.Reference)

	sequence := vent.NewReleaseSequence([]float64{0.4, 0.3})
	sequence.Apply(d.Vent)
	relieved := d.Vent.Relieve(0.3, 0)
	ventable := d.Vent.Ventable()
	purge := d.Purge
	purge.Cycle()
	purgeComplete := purge.Complete(10)

	stats := d.Queue.Stats()
	auditStats := d.Recorder.Statistics()
	totalValue := d.Recorder.TotalValue()
	keys := d.Store.Keys()
	unlock, acquireErr := d.Store.Acquire("ops")
	acquired := acquireErr == nil
	if acquired {
		unlock()
	}
	_ = d.Store.Path("ops")

	writeJSON(w, map[string]any{
		"started":             started,
		"startup_remaining":   startupRemaining,
		"cooldown":            cooldown,
		"safe_unload":         safeUnload,
		"setpoint_ok":         setpointOK,
		"cascaded":            cascaded,
		"recovered":           recovered,
		"cooler_target":       d.Cooler.Target(),
		"cooler_reached":      d.Cooler.TargetReached(),
		"calibrated_rate":     calibratedRate,
		"calibrated_fan":      calibratedFan,
		"vent_tripped":        tripped,
		"pressure_stepped":    pressureStepped,
		"bank_pressure":       d.Bank.Pressure(),
		"secondary_pressure":  secondary.Pressure(),
		"corrected":           corrected,
		"delivered":           transaction.Delivered,
		"ratio":               ratio,
		"cooling":             cooling,
		"mass":                mass,
		"volume":              volume,
		"sensor_max":          sensors.Maximum(),
		"sensor_count":        sensors.Count(),
		"nearest":             nearest.ID,
		"nearest_ok":          nearestOK,
		"nearest_distance":    distance,
		"relieved":            relieved,
		"ventable":            ventable,
		"purge_complete":      purgeComplete,
		"queue_stats":         stats,
		"audit_stats":         auditStats,
		"total_value":         totalValue,
		"keys":                keys,
		"store_acquired":      acquired,
	})
}
