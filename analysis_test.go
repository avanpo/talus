package main

import (
	"math"
	"testing"
	"time"
)

func TestDecodePolyline(t *testing.T) {
	// A simple polyline representing a straight line from (38.5, -120.2) to (38.51, -120.21)
	// Points: (38.5, -120.2), (38.51, -120.21)
	// encoded: _p~iF~ps|U_ulLnnqC (standard Google representation)
	encoded := "_p~iF~ps|U_ulLnnqC"
	coords, err := decodePolyline(encoded)
	if err != nil {
		t.Fatalf("decodePolyline failed: %v", err)
	}

	if len(coords) != 2 {
		t.Fatalf("expected 2 coordinates, got %d", len(coords))
	}

	if math.Abs(coords[0][0]-38.5) > 1e-4 || math.Abs(coords[0][1]-(-120.2)) > 1e-4 {
		t.Errorf("first coord incorrect, got: %v", coords[0])
	}
}

func TestDownsamplePath(t *testing.T) {
	coords := [][2]float64{
		{0.0, 0.0},
		{1.0, 0.0},
		{2.0, 0.0},
		{3.0, 0.0},
		{4.0, 0.0},
	}

	sampled := downsamplePath(coords, 3)
	if len(sampled) != 3 {
		t.Fatalf("expected 3 points, got %d", len(sampled))
	}

	// Midpoint should be exactly {2.0, 0.0}
	if sampled[1][0] != 2.0 || sampled[1][1] != 0.0 {
		t.Errorf("midpoint incorrect, got: %v", sampled[1])
	}
}

func TestPathDistanceBiDirectional(t *testing.T) {
	path1 := [][2]float64{
		{0.0, 0.0},
		{1.0, 0.0},
		{2.0, 0.0},
	}
	path2 := [][2]float64{
		{2.0, 0.0},
		{1.0, 0.0},
		{0.0, 0.0},
	}

	dist := pathDistanceBiDirectional(path1, path2)
	if dist > 1.0 {
		t.Errorf("expected bidirectional distance to be close to 0, got: %f", dist)
	}
}

func TestCalculateRunStats(t *testing.T) {
	act := &ActivityDetail{
		ID:               1,
		Name:             "Morning Run",
		Type:             "Run",
		StartDate:        time.Now(),
		Distance:         11250, // 11.25km
		MovingTime:       2700,  // 45min -> 15 km/h -> 250 m/min
		ElapsedTime:      2700,
		AverageHeartrate: 150,
		Streams: map[string]StreamInfo{
			"heartrate": {Data: []interface{}{140.0, 150.0, 160.0}},
			"time":      {Data: []interface{}{0.0, 1350.0, 2700.0}},
			"distance":  {Data: []interface{}{0.0, 5625.0, 11250.0}},
		},
	}

	stats := calculateRunStats(act)

	// Pace should be 4:00/km (4.00 decimal minutes)
	if math.Abs(stats.AvgPaceMinKm-4.00) > 1e-2 {
		t.Errorf("pace calculation incorrect, got %f", stats.AvgPaceMinKm)
	}

	// EF = 250 m/min / 150 bpm = 1.6667
	expectedEF := 250.0 / 150.0
	if math.Abs(stats.EF-expectedEF) > 1e-3 {
		t.Errorf("EF calculation incorrect, got %f, expected %f", stats.EF, expectedEF)
	}

	if !stats.HasDecoupling {
		t.Error("expected decoupling stats to be present")
	}

	// First half: d=2500m, t=600s (10min) -> speed = 250 m/min. hr1 = 145 bpm. ef1 = 250/145 = 1.7241
	// Second half: d=2500m, t=600s (10min) -> speed = 250 m/min. hr2 = 155 bpm. ef2 = 250/155 = 1.6129
	// Decoupling = ((1.7241 - 1.6129) / 1.7241) * 100 = 6.45%
	if math.Abs(stats.DecouplingPct-6.45) > 0.5 {
		t.Errorf("decoupling calculation incorrect, got %f", stats.DecouplingPct)
	}
}

func TestCalculateRunStats_ExtendedMetrics(t *testing.T) {
	// 75-minute (4500s) flat run at 200 m/min (3.333 m/s), 15 km total
	// Minutes 0-60: HR = 145 bpm; Minutes 60-72: HR = 155 bpm; Minutes 72-75: cooldown drop from 155 -> 120 bpm in 60s
	n := 4501
	hrData := make([]interface{}, n)
	timeData := make([]interface{}, n)
	distData := make([]interface{}, n)
	altData := make([]interface{}, n)

	dist := 0.0
	for i := 0; i < n; i++ {
		timeData[i] = float64(i)
		altData[i] = 100.0 // flat
		if i > 0 {
			if i < 4320 {
				dist += 200.0 / 60.0
			} else {
				dist += 1.0 // slow cooldown walk
			}
		}
		distData[i] = dist
		if i < 3600 {
			hrData[i] = 145.0
		} else if i < 4320 {
			hrData[i] = 155.0
		} else if i < 4380 {
			// Linear drop from 155 to 120 over 60 seconds
			hrData[i] = 155.0 - (35.0 * float64(i-4320) / 60.0)
		} else {
			hrData[i] = 120.0
		}
	}

	act := &ActivityDetail{
		ID:               99,
		Type:             "Run",
		SportType:        "Run",
		Distance:         dist,
		MovingTime:       4500,
		AverageHeartrate: 147.0,
		AverageCadence:   85.0, // 170 total spm
		AverageTemp:      22.0,
		Streams: map[string]StreamInfo{
			"heartrate": {Data: hrData},
			"time":      {Data: timeData},
			"distance":  {Data: distData},
			"altitude":  {Data: altData},
		},
	}

	stats := calculateRunStats(act)

	if stats.MetersPerBeat <= 1.0 || stats.MetersPerBeat >= 2.0 {
		t.Errorf("unexpected MetersPerBeat: %f", stats.MetersPerBeat)
	}
	if stats.StrideLengthM < 1.0 || stats.StrideLengthM > 1.4 {
		t.Errorf("unexpected StrideLengthM: %f", stats.StrideLengthM)
	}
	if !stats.HasTemp || stats.TempC != 22.0 {
		t.Errorf("expected TempC=22.0, got HasTemp=%v TempC=%f", stats.HasTemp, stats.TempC)
	}
	if spd, ok := stats.FlatSpeedByHR[145]; !ok || math.Abs(spd-200.0) > 2.0 {
		t.Errorf("expected FlatSpeedByHR[145] ~200 m/min, got ok=%v spd=%f", ok, spd)
	}
	if !stats.HasDurability {
		t.Fatalf("expected HasDurability=true")
	}
	// Early EF = 200/145 = 1.379, Late EF (mostly 155 bpm) -> ~93.5% retention
	if stats.DurabilityPct < 80.0 || stats.DurabilityPct > 98.0 {
		t.Errorf("unexpected DurabilityPct: %f", stats.DurabilityPct)
	}
	if !stats.HasHRR60 || stats.HRR60 < 30 || stats.HRR60 > 38 {
		t.Errorf("expected HRR60 around 35 bpm, got HasHRR60=%v HRR60=%d", stats.HasHRR60, stats.HRR60)
	}
}

func TestIsIntervalWorkoutAndSteadyRoad(t *testing.T) {
	wt3 := 3
	cases := []struct {
		name       string
		act        *ActivityDetail
		isInterval bool
		isSteady   bool
	}{
		{
			name: "steady 10k road run",
			act: &ActivityDetail{
				Name: "Morning Easy Run", Type: "Run", SportType: "Run",
				Distance: 10000, TotalElevationGain: 60,
			},
			isInterval: false,
			isSteady:   true,
		},
		{
			name: "short 3k road run excluded from steady road",
			act: &ActivityDetail{
				Name: "Shakeout", Type: "Run", SportType: "Run",
				Distance: 3000, TotalElevationGain: 10,
			},
			isInterval: false,
			isSteady:   false,
		},
		{
			name: "trail run excluded from steady road",
			act: &ActivityDetail{
				Name: "Ridge Loop", Type: "Run", SportType: "TrailRun",
				Distance: 12000, TotalElevationGain: 450,
			},
			isInterval: false,
			isSteady:   false,
		},
		{
			name: "workout_type 3 interval session",
			act: &ActivityDetail{
				Name: "Tuesday Session", Type: "Run", SportType: "Run",
				Distance: 10000, TotalElevationGain: 20, WorkoutType: &wt3,
			},
			isInterval: true,
			isSteady:   false,
		},
		{
			name: "title keyword 800m repeats",
			act: &ActivityDetail{
				Name: "6x800m Track Repeats", Type: "Run", SportType: "Run",
				Distance: 9000, TotalElevationGain: 15,
			},
			isInterval: true,
			isSteady:   false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsIntervalWorkout(tc.act); got != tc.isInterval {
				t.Errorf("IsIntervalWorkout = %v, want %v", got, tc.isInterval)
			}
			if got := IsSteadyRoadRun(tc.act); got != tc.isSteady {
				t.Errorf("IsSteadyRoadRun = %v, want %v", got, tc.isSteady)
			}
		})
	}
}

func TestComputeYoYEF(t *testing.T) {
	runs := []*RunStats{
		{
			Activity: &ActivityDetail{
				ID: 1, Name: "Easy Road", Type: "Run", SportType: "Run",
				StartDate: time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC),
				Distance:  10000, TotalElevationGain: 50,
			},
			EF: 1.45, AdjustedEF: 1.48,
		},
		{
			Activity: &ActivityDetail{
				ID: 2, Name: "Easy Road 2", Type: "Run", SportType: "Run",
				StartDate: time.Date(2025, 3, 15, 7, 0, 0, 0, time.UTC),
				Distance:  10000, TotalElevationGain: 50,
			},
			EF: 1.50, AdjustedEF: 1.54,
		},
		{
			Activity: &ActivityDetail{
				ID: 3, Name: "Trail Ultra", Type: "Run", SportType: "TrailRun",
				StartDate: time.Date(2025, 3, 10, 7, 0, 0, 0, time.UTC),
				Distance:  50000, TotalElevationGain: 2500,
			},
			EF: 0.90, AdjustedEF: 0.95,
		},
		{
			Activity: &ActivityDetail{
				ID: 4, Name: "2026 Easy", Type: "Run", SportType: "Run",
				StartDate: time.Date(2026, 3, 2, 7, 0, 0, 0, time.UTC),
				Distance:  10000, TotalElevationGain: 40,
			},
			EF: 1.55, AdjustedEF: 1.58,
		},
		{
			Activity: &ActivityDetail{
				ID: 5, Name: "2026 Easy 2", Type: "Run", SportType: "Run",
				StartDate: time.Date(2026, 3, 16, 7, 0, 0, 0, time.UTC),
				Distance:  10000, TotalElevationGain: 40,
			},
			EF: 1.60, AdjustedEF: 1.63,
		},
	}

	yoy := ComputeYoYEF(runs, true)
	if len(yoy[2025]) < 2 || len(yoy[2026]) < 2 {
		t.Fatalf("expected YoY EF curves for 2025 and 2026, got %+v", yoy)
	}
	// Trail ultra (EF 0.90) should be excluded, so 2025 smoothed EF stays >= 1.45
	for _, pt := range yoy[2025] {
		if pt.EF < 1.44 || pt.EF > 1.51 {
			t.Errorf("unexpected 2025 steady-road EF %f (trail run leaked?)", pt.EF)
		}
	}
	if yoy[2026][0].EF <= yoy[2025][0].EF {
		t.Errorf("expected 2026 EF > 2025 EF, got %f vs %f", yoy[2026][0].EF, yoy[2025][0].EF)
	}
}

func TestDecouplingSteadyStateFilter(t *testing.T) {
	makeSteadyStreams := func(secs int, hrFn func(int) float64) map[string]StreamInfo {
		n := secs/10 + 1
		hr := make([]interface{}, n)
		ts := make([]interface{}, n)
		ds := make([]interface{}, n)
		for i := 0; i < n; i++ {
			sec := i * 10
			ts[i] = float64(sec)
			ds[i] = float64(sec) * 3.0
			hr[i] = hrFn(sec)
		}
		return map[string]StreamInfo{
			"heartrate": {Data: hr},
			"time":      {Data: ts},
			"distance":  {Data: ds},
		}
	}

	// 1. Steady 50-min easy run -> HasDecoupling = true
	steady := &ActivityDetail{
		ID: 1, Name: "Easy Aerobic Run", Type: "Run", SportType: "Run",
		Distance: 9000, MovingTime: 3000, ElapsedTime: 3060, AverageHeartrate: 145,
		Streams: makeSteadyStreams(3000, func(s int) float64 {
			if s < 1500 {
				return 142
			}
			return 148
		}),
	}
	if !calculateRunStats(steady).HasDecoupling {
		t.Errorf("expected steady 50-min run to have decoupling")
	}

	// 2. Short 25-min run -> HasDecoupling = false
	shortRun := &ActivityDetail{
		ID: 2, Name: "Short Shakeout", Type: "Run", SportType: "Run",
		Distance: 4500, MovingTime: 1500, ElapsedTime: 1500, AverageHeartrate: 145,
		Streams: makeSteadyStreams(1500, func(int) float64 { return 145 }),
	}
	if calculateRunStats(shortRun).HasDecoupling {
		t.Errorf("expected short 25-min run to be excluded from decoupling")
	}

	// 3. Stop-and-go social run (moving/elapsed = 0.75) -> HasDecoupling = false
	social := &ActivityDetail{
		ID: 3, Name: "Saturday Group Run", Type: "Run", SportType: "Run",
		Distance: 9000, MovingTime: 3000, ElapsedTime: 4000, AverageHeartrate: 145,
		Streams: makeSteadyStreams(3000, func(int) float64 { return 145 }),
	}
	if calculateRunStats(social).HasDecoupling {
		t.Errorf("expected stop-and-go social run to be excluded from decoupling")
	}

	// 4. Threshold/tempo session -> HasDecoupling = false
	tempo := &ActivityDetail{
		ID: 4, Name: "Threshold Cruise", Type: "Run", SportType: "Run",
		Distance: 10000, MovingTime: 2700, ElapsedTime: 2700, AverageHeartrate: 165,
		Streams: makeSteadyStreams(2700, func(int) float64 { return 165 }),
	}
	if calculateRunStats(tempo).HasDecoupling {
		t.Errorf("expected threshold run to be excluded from decoupling")
	}

	// 5. Untagged interval workout with high HR variability -> HasDecoupling = false
	variableHR := &ActivityDetail{
		ID: 5, Name: "Tuesday Run", Type: "Run", SportType: "Run",
		Distance: 9000, MovingTime: 3000, ElapsedTime: 3000, AverageHeartrate: 155,
		Streams: makeSteadyStreams(3000, func(s int) float64 {
			if (s/180)%2 == 0 {
				return 178
			}
			return 132
		}),
	}
	if calculateRunStats(variableHR).HasDecoupling {
		t.Errorf("expected high-HR-variability run to be excluded from decoupling")
	}

	// 6. 5K race (workout_type=1, ~20 min) with steady effort -> HasDecoupling = true
	wt1 := 1
	race5k := &ActivityDetail{
		ID: 6, Name: "Spring 5K Race", Type: "Run", SportType: "Run",
		WorkoutType: &wt1,
		Distance:    5000, MovingTime: 1200, ElapsedTime: 1205, AverageHeartrate: 176,
		Streams: makeSteadyStreams(1200, func(s int) float64 {
			if s < 600 {
				return 172
			}
			return 180
		}),
	}
	if !calculateRunStats(race5k).HasDecoupling {
		t.Errorf("expected 5K race with steady effort to be included in decoupling")
	}
}

func TestComputeTrainingLoadSeries(t *testing.T) {
	daily := map[string]float64{
		"2025-12-30": 100.0,
		"2025-12-31": 100.0,
		"2026-01-01": 0.0,
		"2026-01-02": 120.0,
	}

	allPts := ComputeTrainingLoadSeries(daily, 0)
	if len(allPts) != 4 {
		t.Fatalf("expected 4 daily points, got %d", len(allPts))
	}
	if allPts[3].CTL <= 0 || allPts[3].ATL <= allPts[3].CTL {
		t.Errorf("expected ATL > CTL > 0 after initial load burst, got CTL=%f ATL=%f", allPts[3].CTL, allPts[3].ATL)
	}

	y2026 := ComputeTrainingLoadSeries(daily, 2026)
	if len(y2026) != 2 {
		t.Fatalf("expected 2 points for year 2026, got %d", len(y2026))
	}
	// CTL on 2026-01-01 should carry over from Dec 2025 rather than starting at 0
	if y2026[0].CTL <= 0 {
		t.Errorf("expected carried-over CTL > 0 on 2026-01-01, got %f", y2026[0].CTL)
	}
}
