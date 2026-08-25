package console

import (
	"net/http"
	"os"
	"time"

	"hydrogenrefuel/internal/audit"
	"hydrogenrefuel/internal/buffer"
	"hydrogenrefuel/internal/comp"
	"hydrogenrefuel/internal/disp"
	"hydrogenrefuel/internal/flow"
	"hydrogenrefuel/internal/leak"
	"hydrogenrefuel/internal/ns"
	"hydrogenrefuel/internal/queue"
	"hydrogenrefuel/internal/store"
	"hydrogenrefuel/internal/truck"
	"hydrogenrefuel/internal/vent"
)

func (d *Dependencies) handleSelfCheck(w http.ResponseWriter, r *http.Request) {
	stageName := truck.StageVenting.String()
	truckUnit := truck.NewTruck("selfcheck", vent.NewManager())
	truckUnit.SetStage(truck.StageConnected)
	truckAdvanced := truckUnit.Advance(truck.StageUnloading)

	purge := vent.NewPurge(2)
	purge.Cycle()
	purgeCycles := purge.Cycles()
	sequence := vent.NewReleaseSequence([]float64{1, 2})
	_, sequenceHasNext := sequence.Next()
	sequenceRemaining := sequence.Remaining()
	ventManager := vent.NewManager()
	ventManager.Pressurize(3)
	ventEvents := ventManager.Events()

	surge := comp.NewSurgeDetector(0.5, 5)
	surge.Observe(1)
	surge.Observe(2)
	compressor := comp.NewCompressor(vent.NewSetpoint())
	capacity := compressor.CapacityAt(100, 50)

	manifold := buffer.NewManifold()
	bank := buffer.NewBank("bank-self", 100)
	manifold.Add(bank)
	selected := manifold.SelectTarget(20)
	account := buffer.NewAccount(bank)
	account.RecordDelivery(5)

	ladder := disp.NewLadder([]disp.LadderStage{{Name: "a", Pressure: 1, FlowLimit: 0.5}})
	currentStage, currentOK := ladder.Current()
	ladderAdvanced := ladder.Advance()
	dispenser := disp.NewDispenser()
	session := dispenser.StartSession("s", 10)
	session.Record(3)
	sessionComplete := session.Complete()
	session.Close()
	profile := disp.NewProfile([]float64{1, 2})
	profileSteps := profile.Steps()
	profileAt, profileAtOK := profile.At(0)

	history := flow.NewHistory(5)
	history.Add(1)
	history.Add(2)
	historyAverage := history.Average()
	meter := flow.NewMeter()
	meter.SetRate(2)
	meter.MarkTripped()
	meter.ClearTrip()
	flowAlarm := flow.NewAlarm(1)
	flowEvaluated := flowAlarm.Evaluate(meter)
	flowTriggered := flowAlarm.Triggered()
	flowAlarm.Clear()

	queueUnit := queue.NewQueue()
	queueUnit.EnqueuePriority("A", queue.PriorityExpress)
	expressRank := queue.PriorityRank(queue.PriorityExpress)
	allocation := queueUnit.Allocate(3)
	waiting := queueUnit.Waiting()
	queueSize := queueUnit.Size()

	threshold := leak.NewThreshold(10)
	thresholdSample := threshold.Sample(15)
	thresholdLevel := threshold.Level()
	fan := vent.NewFan()
	detector := leak.NewDetector(fan, 30)
	detector.Alarm()
	recovered := detector.RecoverAfter(threshold)

	recorder := audit.NewRecorder()
	recorder.Record("x", 1)
	sinceCount := len(recorder.Since(time.Now().Add(-time.Minute)))
	kinds := recorder.Kinds()
	aggregate := recorder.Aggregate("x")
	latest, latestOK := recorder.Latest("x")
	statistics := recorder.Statistics()
	totalValue := recorder.TotalValue()
	snapshot := recorder.Snapshot()
	auditJSON, auditJSONErr := recorder.JSON()
	recorderEmpty := recorder.Empty()

	fileStore := store.NewFileStore(os.TempDir() + string(os.PathSeparator) + "hydrogenrefuel-selfcheck")
	_ = fileStore.Write("tmp", map[string]string{"a": "b"})
	_ = fileStore.Delete("tmp")
	fileKeys := fileStore.Keys()
	fileCount := fileStore.Count()
	fileExists := fileStore.Exists("tmp")
	filePath := fileStore.Path("tmp")

	network := ns.NewNetwork()
	network.Add(ns.NewStation("s", "S", ""))
	nearest, nearestDistance, nearestOK := network.Nearest(ns.Location{})

	writeJSON(w, map[string]any{
		"stage_name":        stageName,
		"truck_advanced":    truckAdvanced,
		"purge_cycles":      purgeCycles,
		"sequence_has_next": sequenceHasNext,
		"sequence_remaining": sequenceRemaining,
		"vent_events":       ventEvents,
		"capacity":          capacity,
		"selected_bank":     func() string { if selected == nil { return "" }; return selected.ID }(),
		"account_delivered": account.Delivered(),
		"ladder_current":    currentStage.Name,
		"ladder_current_ok": currentOK,
		"ladder_advanced":   ladderAdvanced,
		"session_complete":  sessionComplete,
		"profile_steps":     profileSteps,
		"profile_at":        profileAt,
		"profile_at_ok":     profileAtOK,
		"history_average":   historyAverage,
		"flow_evaluated":    flowEvaluated,
		"flow_triggered":    flowTriggered,
		"express_rank":      expressRank,
		"allocation_id":     allocation.ID,
		"allocation_bay":    allocation.Bay,
		"waiting":           waiting,
		"queue_size":        queueSize,
		"threshold_sample":  thresholdSample,
		"threshold_level":   thresholdLevel,
		"recovered":         recovered,
		"since_count":       sinceCount,
		"kinds":             kinds,
		"aggregate_count":   aggregate.Count,
		"aggregate_avg":     aggregate.Average(),
		"latest_ok":         latestOK,
		"latest_value":      latest.Value,
		"statistics":        statistics,
		"total_value":       totalValue,
		"snapshot_count":    len(snapshot),
		"audit_json_len":    len(auditJSON),
		"audit_json_err":    auditJSONErr != nil,
		"recorder_empty":    recorderEmpty,
		"file_keys":         fileKeys,
		"file_count":        fileCount,
		"file_exists":       fileExists,
		"file_path":         filePath,
		"nearest_id":        nearest.ID,
		"nearest_distance":  nearestDistance,
		"nearest_ok":        nearestOK,
	})
}
