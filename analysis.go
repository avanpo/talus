package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// MapInfo holds map data for an activity.
type MapInfo struct {
	Polyline        string `json:"polyline"`
	SummaryPolyline string `json:"summary_polyline"`
}

// StreamInfo holds data stream series.
type StreamInfo struct {
	Data []interface{} `json:"data"`
}

// SummarySegment represents a Strava segment summary.
type SummarySegment struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Distance      float64 `json:"distance"`
	AverageGrade  float64 `json:"average_grade"`
	MaximumGrade  float64 `json:"maximum_grade"`
	ElevationHigh float64 `json:"elevation_high"`
	ElevationLow  float64 `json:"elevation_low"`
	ClimbCategory int     `json:"climb_category"`
	City          string  `json:"city"`
	State         string  `json:"state"`
}

// SegmentEffort represents an effort on a Strava segment.
type SegmentEffort struct {
	ID               int64          `json:"id"`
	Name             string         `json:"name"`
	Segment          SummarySegment `json:"segment"`
	ElapsedTime      int            `json:"elapsed_time"`
	MovingTime       int            `json:"moving_time"`
	StartDate        time.Time      `json:"start_date"`
	StartDateLocal   string         `json:"start_date_local"`
	Distance         float64        `json:"distance"`
	AverageHeartrate float64        `json:"average_heartrate"`
	MaxHeartrate     float64        `json:"max_heartrate"`
	PRRank           *int           `json:"pr_rank"`
	StartIndex       int            `json:"start_index"`
	EndIndex         int            `json:"end_index"`
}

// GearInfo represents equipment details attached to an activity.
type GearInfo struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Primary  bool    `json:"primary"`
	Distance float64 `json:"distance"`
}

// SplitDetail represents a standard or metric split from Strava.
type SplitDetail struct {
	Split               int     `json:"split"`
	Distance            float64 `json:"distance"`
	ElapsedTime         int     `json:"elapsed_time"`
	MovingTime          int     `json:"moving_time"`
	ElevationDifference float64 `json:"elevation_difference"`
	AverageSpeed        float64 `json:"average_speed"`
	AverageHeartrate    float64 `json:"average_heartrate"`
	PaceZone            int     `json:"pace_zone"`
}

// LapDetail represents a lap from Strava.
type LapDetail struct {
	ID                 int64   `json:"id"`
	Name               string  `json:"name"`
	LapIndex           int     `json:"lap_index"`
	Distance           float64 `json:"distance"`
	ElapsedTime        int     `json:"elapsed_time"`
	MovingTime         int     `json:"moving_time"`
	TotalElevationGain float64 `json:"total_elevation_gain"`
	AverageSpeed       float64 `json:"average_speed"`
	MaxSpeed           float64 `json:"max_speed"`
	AverageHeartrate   float64 `json:"average_heartrate"`
	MaxHeartrate       float64 `json:"max_heartrate"`
	AverageCadence     float64 `json:"average_cadence"`
}

// BestEffortDetail represents a best effort achievement on Strava.
type BestEffortDetail struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	ElapsedTime int     `json:"elapsed_time"`
	MovingTime  int     `json:"moving_time"`
	Distance    float64 `json:"distance"`
	PRRank      *int    `json:"pr_rank"`
}

// ActivityDetail represents the loaded JSON format for activities.
type ActivityDetail struct {
	ID                   int64                 `json:"id"`
	Name                 string                `json:"name"`
	Description          string                `json:"description"`
	Type                 string                `json:"type"`
	SportType            string                `json:"sport_type"`
	StartDate            time.Time             `json:"start_date"`
	StartDateLocal       string                `json:"start_date_local"`
	Timezone             string                `json:"timezone"`
	UtcOffset            float64               `json:"utc_offset"`
	Distance             float64               `json:"distance"` // in meters
	MovingTime           int                   `json:"moving_time"` // in seconds
	ElapsedTime          int                   `json:"elapsed_time"`
	TotalElevationGain   float64               `json:"total_elevation_gain"` // in meters
	ElevHigh             float64               `json:"elev_high"`
	ElevLow              float64               `json:"elev_low"`
	AverageHeartrate     float64               `json:"average_heartrate"`
	MaxHeartrate         float64               `json:"max_heartrate"`
	AverageCadence       float64               `json:"average_cadence"`
	AverageSpeed         float64               `json:"average_speed"`
	MaxSpeed             float64               `json:"max_speed"`
	AverageWatts         float64               `json:"average_watts"`
	MaxWatts             float64               `json:"max_watts"`
	WeightedAverageWatts float64               `json:"weighted_average_watts"`
	Kilojoules           float64               `json:"kilojoules"`
	DeviceWatts          bool                  `json:"device_watts"`
	Calories             float64               `json:"calories"`
	AverageTemp          float64               `json:"average_temp"`
	DeviceName           string                `json:"device_name"`
	Trainer              bool                  `json:"trainer,omitempty"`
	WorkoutType          *int                  `json:"workout_type,omitempty"`
	GearID               string                `json:"gear_id"`
	Gear                 *GearInfo             `json:"gear"`
	Map                  MapInfo               `json:"map"`
	Streams              map[string]StreamInfo `json:"streams"`
	SegmentEfforts       []SegmentEffort       `json:"segment_efforts"`
	SplitsMetric         []SplitDetail         `json:"splits_metric"`
	SplitsStandard       []SplitDetail         `json:"splits_standard"`
	Laps                 []LapDetail           `json:"laps"`
	BestEfforts          []BestEffortDetail    `json:"best_efforts"`
}

// IsShoeRelevant returns true if the activity is a foot-based sport (e.g. running, walking, hiking)
// or if the attached gear ID represents a shoe.
func IsShoeRelevant(act *ActivityDetail) bool {
	if act == nil {
		return false
	}
	if strings.HasPrefix(act.GearID, "g") || (act.Gear != nil && strings.HasPrefix(act.Gear.ID, "g")) {
		return true
	}
	sport := strings.ToLower(act.SportType)
	if sport == "" {
		sport = strings.ToLower(act.Type)
	}
	switch sport {
	case "run", "trailrun", "walk", "hike", "virtualrun":
		return true
	default:
		return false
	}
}

// ShoeName returns the name of the shoe used for the activity, if relevant and available.
func (act *ActivityDetail) ShoeName() string {
	if !IsShoeRelevant(act) {
		return ""
	}
	if act.Gear != nil && act.Gear.Name != "" {
		return act.Gear.Name
	}
	if act.GearID != "" {
		return act.GearID
	}
	return ""
}

// parseDateLocal attempts to parse an ISO or standard datetime string from Strava local dates.
func parseDateLocal(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// parseOffsetFromTimezoneString attempts to extract UTC offset in seconds from strings like
// "(GMT-07:00) America/Los_Angeles" or "(GMT+05:30) Asia/Kolkata".
func parseOffsetFromTimezoneString(tz string) (int, bool) {
	if !strings.HasPrefix(tz, "(GMT") {
		return 0, false
	}
	endIdx := strings.Index(tz, ")")
	if endIdx < 5 {
		return 0, false
	}
	offsetStr := tz[4:endIdx] // e.g. "-07:00" or "+05:30"
	if len(offsetStr) != 6 {
		return 0, false
	}
	sign := 1
	if offsetStr[0] == '-' {
		sign = -1
	} else if offsetStr[0] != '+' {
		return 0, false
	}
	var hours, mins int
	if n, err := fmt.Sscanf(offsetStr[1:], "%d:%d", &hours, &mins); err != nil || n != 2 {
		return 0, false
	}
	return sign * (hours*3600 + mins*60), true
}

// extractZoneName extracts the location name from Strava timezone string, e.g.
// "(GMT-07:00) America/Los_Angeles" -> "America/Los_Angeles".
func extractZoneName(tz string) string {
	if idx := strings.Index(tz, ") "); idx != -1 && idx+2 < len(tz) {
		return strings.TrimSpace(tz[idx+2:])
	}
	return tz
}

// LocalStartTime returns the activity's start time in the local timezone where the activity took place.
// It prioritizes UtcOffset and StartDateLocal, falling back to StartDate.
func (act *ActivityDetail) LocalStartTime() time.Time {
	if act == nil {
		return time.Time{}
	}

	tzName := extractZoneName(act.Timezone)

	// 1. If UtcOffset is non-zero and StartDate is valid
	if act.UtcOffset != 0 && !act.StartDate.IsZero() {
		loc := time.FixedZone(tzName, int(act.UtcOffset))
		return act.StartDate.In(loc)
	}

	// 2. If StartDateLocal is provided
	if act.StartDateLocal != "" {
		if t, ok := parseDateLocal(act.StartDateLocal); ok {
			var offset int
			if act.UtcOffset != 0 {
				offset = int(act.UtcOffset)
			} else if off, hasOff := parseOffsetFromTimezoneString(act.Timezone); hasOff {
				offset = off
			} else if !act.StartDate.IsZero() {
				diffSec := int(math.Round(t.Sub(act.StartDate).Seconds()))
				rem := diffSec % 900
				if rem > 450 {
					diffSec += 900 - rem
				} else if rem < -450 {
					diffSec -= 900 + rem
				} else {
					diffSec -= rem
				}
				offset = diffSec
			}
			loc := time.FixedZone(tzName, offset)
			return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), loc)
		}
	}

	// 3. If Timezone specifies an offset like "(GMT-07:00) America/Los_Angeles"
	if off, ok := parseOffsetFromTimezoneString(act.Timezone); ok && !act.StartDate.IsZero() {
		loc := time.FixedZone(tzName, off)
		return act.StartDate.In(loc)
	}

	return act.StartDate
}

// LocalStartTime returns the segment effort's start time in local time.
func (eff *SegmentEffortStats) LocalStartTime() time.Time {
	if eff == nil {
		return time.Time{}
	}
	tzName := extractZoneName(eff.Timezone)
	if eff.UtcOffset != 0 && !eff.StartDate.IsZero() {
		return eff.StartDate.In(time.FixedZone(tzName, int(eff.UtcOffset)))
	}
	if eff.StartDateLocal != "" {
		if t, ok := parseDateLocal(eff.StartDateLocal); ok {
			var offset int
			if off, hasOff := parseOffsetFromTimezoneString(eff.Timezone); hasOff {
				offset = off
			}
			return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.FixedZone(tzName, offset))
		}
	}
	if off, ok := parseOffsetFromTimezoneString(eff.Timezone); ok && !eff.StartDate.IsZero() {
		return eff.StartDate.In(time.FixedZone(tzName, off))
	}
	return eff.StartDate
}

// IsRunActivity returns true if the activity is a Run, TrailRun, or VirtualRun.
func IsRunActivity(act *ActivityDetail) bool {
	return act.Type == "Run" || act.SportType == "Run" ||
		act.SportType == "TrailRun" ||
		act.Type == "VirtualRun" || act.SportType == "VirtualRun"
}

// IsTrailRun returns true if the activity is classified as a trail run.
func IsTrailRun(act *ActivityDetail) bool {
	if act.SportType == "TrailRun" {
		return true
	}
	if act.Type == "Run" && act.Distance > 0 {
		vertRatio := (act.TotalElevationGain / act.Distance) * 1000.0 // m/km
		if vertRatio >= 25.0 {
			return true
		}
	}
	return false
}

// IsIntervalWorkout returns true if an activity appears to be an interval or
// track speedwork session based on Strava workout_type, title, or lap speed
// variability.
func IsIntervalWorkout(act *ActivityDetail) bool {
	if act == nil {
		return false
	}
	// Strava workout_type == 3 denotes a Run Workout (intervals/speedwork).
	if act.WorkoutType != nil && *act.WorkoutType == 3 {
		return true
	}
	nameLower := strings.ToLower(act.Name)
	substrings := []string{
		"interval", "fartlek", "speedwork", "hill sprint", "tabata",
		"vo2", "200m", "400m", "800m", "1000m", "1200m", "1600m",
		"x400", "x800", "x1000", "x1k", "repeats", "strides",
		"ladder", "pyramid",
	}
	for _, kw := range substrings {
		if strings.Contains(nameLower, kw) {
			return true
		}
	}
	tokens := strings.FieldsFunc(nameLower, func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9')
	})
	for _, tok := range tokens {
		switch tok {
		case "track", "reps", "sprints", "sprint":
			return true
		}
	}
	// Lap-based heuristic: alternating fast/slow laps (>= 6 qualifying laps
	// with high speed CV and >= 1.4x spread between fastest and slowest).
	if len(act.Laps) >= 6 {
		var speeds []float64
		for _, lap := range act.Laps {
			if lap.MovingTime >= 20 && lap.Distance >= 80 {
				speeds = append(speeds, lap.Distance/float64(lap.MovingTime))
			}
		}
		if len(speeds) >= 6 {
			mean := averageFloat(speeds)
			if mean > 0 {
				var sumSq float64
				minS, maxS := speeds[0], speeds[0]
				for _, sp := range speeds {
					d := sp - mean
					sumSq += d * d
					if sp < minS {
						minS = sp
					}
					if sp > maxS {
						maxS = sp
					}
				}
				std := math.Sqrt(sumSq / float64(len(speeds)))
				if (std/mean) >= 0.22 && minS > 0 && (maxS/minS) >= 1.4 {
					return true
				}
			}
		}
	}
	return false
}

// isSteadyForDecoupling reports whether an activity is a sustained, steady-state
// effort suitable for aerobic decoupling (1st-half vs 2nd-half cardiac drift).
func isSteadyForDecoupling(act *ActivityDetail, hr, t []float64) bool {
	if act == nil {
		return false
	}
	isRace := act.WorkoutType != nil && *act.WorkoutType == 1
	// Cardiac drift requires sustained effort (>= 40 min for regular runs,
	// >= 15 min for races such as 5K/10K).
	minTime := 2400
	if isRace {
		minTime = 900
	}
	if act.MovingTime < minTime {
		return false
	}
	// Exclude interval/speed workouts (workout_type 3) and interval sessions.
	if act.WorkoutType != nil && *act.WorkoutType == 3 {
		return false
	}
	if !isRace && IsIntervalWorkout(act) {
		return false
	}
	// Exclude threshold, tempo, time-trial, and progression workouts by title.
	if !isRace {
		nameLower := strings.ToLower(act.Name)
		for _, kw := range []string{"threshold", "tempo", "time trial", "progression"} {
			if strings.Contains(nameLower, kw) {
				return false
			}
		}
	}
	// Exclude stop-and-go / social runs (> 12% stopped/paused time).
	if act.ElapsedTime > 0 {
		movingRatio := float64(act.MovingTime) / float64(act.ElapsedTime)
		if movingRatio < 0.88 {
			return false
		}
	}
	// Check HR steadiness after 5-minute warmup ramp when stream has enough points.
	if len(hr) >= 20 && len(hr) == len(t) {
		t0 := t[0]
		var steadyHR []float64
		for i := range hr {
			if t[i]-t0 >= 300 && hr[i] >= 60 && hr[i] <= 230 {
				steadyHR = append(steadyHR, hr[i])
			}
		}
		if len(steadyHR) >= 10 {
			mean := averageFloat(steadyHR)
			if mean > 0 {
				var sumSq float64
				for _, v := range steadyHR {
					d := v - mean
					sumSq += d * d
				}
				cv := math.Sqrt(sumSq/float64(len(steadyHR))) / mean
				if cv > 0.08 {
					return false
				}
			}
		}
	}
	return true
}
// IsSteadyRoadRun returns true for non-trail runs >= 5 km that are not
// interval workouts.
func IsSteadyRoadRun(act *ActivityDetail) bool {
	if act == nil || !IsRunActivity(act) {
		return false
	}
	if IsTrailRun(act) || act.Distance < 5000.0 || IsIntervalWorkout(act) {
		return false
	}
	return true
}

// GetSportCategory returns "running", "cycling", "skiing", or "" for an activity.
func GetSportCategory(act *ActivityDetail) string {
	if IsRunActivity(act) {
		return "running"
	}
	if IsRideActivity(act) {
		return "cycling"
	}
	if IsSkiTour(act) {
		return "skiing"
	}
	return ""
}

// RouteCluster represents a group of runs on a similar route.
type RouteCluster struct {
	ID        int
	Sport     string `json:"sport"`
	Distance  float64
	RouteName string
	Runs      []*RunStats
}

// RunStats contains calculated metrics for a single run or cardio activity.
type RunStats struct {
	Activity            *ActivityDetail
	Sport               string  `json:"sport"` // "running", "cycling", "skiing"
	AvgPaceMinKm        float64
	EF                  float64 // Efficiency Factor (Speed in m/min / Avg HR)
	DecouplingPct       float64 // Aerobic Decoupling percentage
	HasDecoupling       bool
	DownsampledPath     [][2]float64
	Prior7DaysDistance  float64 // meters
	Prior7DaysTime      int     // seconds
	Prior7DaysElev      float64 // meters
	Prior7DaysCount     int
	PreRunFatigueFactor float64
	AdjustedEF          float64 // EF * PreRunFatigueFactor
	AdjustedPaceMinKm   float64 // AvgPaceMinKm / PreRunFatigueFactor

	// Economy & Mechanics
	MetersPerBeat float64 // Raw distance (m) / total heartbeats
	StrideLengthM float64 // Running stride length in meters (0 if unavailable)

	// Flat speed (m/min) bucketed by 5-bpm heart rate bins (min 60s per bin)
	FlatSpeedByHR map[int]float64

	// Long-run durability (EF after 60+ min vs minutes 5–30)
	EarlyEF       float64
	LateEF        float64
	DurabilityPct float64 // (LateEF / EarlyEF) * 100
	HasDurability bool

	// Heart Rate Recovery (max valid 60s drop in bpm from >= 135 bpm)
	HRR60    int
	HasHRR60 bool

	// Ambient temperature recorded by device
	TempC   float64
	HasTemp bool
}

// YoYEFPoint represents a smoothed aerobic efficiency point on a shared
// day-of-year (1..366) calendar axis.
type YoYEFPoint struct {
	DayOfYear  int     `json:"day"`
	Date       string  `json:"date"`
	EF         float64 `json:"ef"`
	AdjustedEF float64 `json:"adjusted_ef"`
}

// TrainingLoadPoint represents a single day on the CTL / ATL / TSB curve.
type TrainingLoadPoint struct {
	Date  string  `json:"date"` // YYYY-MM-DD
	TRIMP float64 `json:"trimp"`
	CTL   float64 `json:"ctl"` // 42-day Fitness
	ATL   float64 `json:"atl"` // 7-day Fatigue
	TSB   float64 `json:"tsb"` // Form = prevCTL - prevATL
}

// SegmentEffortStats represents calculated metrics for a single segment effort, including fatigue adjustments.
type SegmentEffortStats struct {
	ID                  int64           `json:"id"`
	ActivityID          int64           `json:"activity_id"`
	Activity            *ActivityDetail `json:"-"`
	ActivityName        string          `json:"activity_name"`
	Sport               string    `json:"sport"` // "running", "cycling", "skiing"
	SegmentID           int64     `json:"segment_id"`
	SegmentName         string    `json:"segment_name"`
	StartDate           time.Time `json:"start_date"`
	StartDateLocal      string    `json:"start_date_local,omitempty"`
	Timezone            string    `json:"timezone,omitempty"`
	UtcOffset           float64   `json:"utc_offset,omitempty"`
	Distance            float64   `json:"distance"`     // meters
	MovingTime          int       `json:"moving_time"`  // seconds
	ElapsedTime         int       `json:"elapsed_time"` // seconds
	AvgPaceMinKm        float64   `json:"avg_pace_min_km"`
	AvgHeartrate        float64   `json:"avg_heartrate"`
	MaxHeartrate        float64   `json:"max_heartrate"`
	PRRank              *int      `json:"pr_rank"`
	EF                  float64   `json:"ef"`

	// In-run fatigue
	PreSegmentDistance  float64 `json:"pre_segment_distance"` // meters
	PreSegmentTime      int     `json:"pre_segment_time"`     // seconds
	InRunFatigueFactor  float64 `json:"in_run_fatigue_factor"`

	// Pre-run fatigue (prior 7 days)
	Prior7DaysDistance  float64 `json:"prior_7days_distance"` // meters
	Prior7DaysTime      int     `json:"prior_7days_time"`     // seconds
	Prior7DaysElev      float64 `json:"prior_7days_elevation"`// meters
	Prior7DaysCount     int     `json:"prior_7days_count"`
	PreRunFatigueFactor float64 `json:"pre_run_fatigue_factor"`

	// Total combined fatigue
	TotalFatigueFactor  float64 `json:"total_fatigue_factor"`
	FatigueBonusPct     float64 `json:"fatigue_bonus_pct"`

	// Fatigue-adjusted metrics
	AdjustedEF          float64 `json:"adjusted_ef"`
	AdjustedPaceMinKm   float64 `json:"adjusted_pace_min_km"`
}

// SegmentSummaryStats aggregates all efforts for a given segment.
type SegmentSummaryStats struct {
	SegmentID        int64                 `json:"segment_id"`
	SegmentName      string                `json:"segment_name"`
	Sport            string                `json:"sport"` // "running", "cycling", "skiing"
	Distance         float64               `json:"distance"` // meters
	AverageGrade     float64               `json:"average_grade"`
	MaximumGrade     float64               `json:"maximum_grade"`
	ElevationHigh    float64               `json:"elevation_high"`
	ElevationLow     float64               `json:"elevation_low"`
	ClimbCategory    int                   `json:"climb_category"`
	City             string                `json:"city"`
	State            string                `json:"state"`
	EffortCount      int                   `json:"effort_count"`
	BestPaceMinKm    float64               `json:"best_pace_min_km"`
	BestAdjustedPace float64               `json:"best_adjusted_pace_min_km"`
	BestEF           float64               `json:"best_ef"`
	BestAdjustedEF   float64               `json:"best_adjusted_ef"`
	Efforts          []*SegmentEffortStats `json:"efforts"`
}

// GetProgressAnalysis loads activity data (using cache), clusters them, and calculates fitness metrics.
func GetProgressAnalysis(dir string) ([]*RunStats, []*SegmentSummaryStats, []*RouteCluster, error) {
	return GetGlobalStore(dir).GetProgress()
}

// AnalyzeActivities loads all activity JSON files, clusters them, calculates fitness metrics, and displays a report.
func AnalyzeActivities(dir string) error {
	runs, segments, clusters, err := GetProgressAnalysis(dir)
	if err != nil {
		return err
	}

	if len(runs) == 0 {
		fmt.Println("No run activities with valid heart rate and GPS data found in the backup directory.")
		return nil
	}

	// Display Segment & Route Report
	printReport(segments, clusters)

	return nil
}

func calculateRunStats(act *ActivityDetail) *RunStats {
	stats := &RunStats{Activity: act}

	// Pace calculation
	speedMMin := act.Distance / (float64(act.MovingTime) / 60.0)
	stats.AvgPaceMinKm = 1000.0 / speedMMin

	// Efficiency Factor (EF): For running, normalize terrain with Grade-Adjusted Pace (Minetti cost: +7.5m flat per 1m climb)
	effectiveDist := act.Distance
	if IsRunActivity(act) && act.TotalElevationGain > 0 {
		effectiveDist += (7.5 * act.TotalElevationGain)
	}
	effSpeedMMin := effectiveDist / (float64(act.MovingTime) / 60.0)
	stats.EF = effSpeedMMin / act.AverageHeartrate

	// Economy & Mechanics: raw meters per heartbeat and running stride length
	if act.AverageHeartrate > 0 && act.MovingTime > 0 {
		totalBeats := act.AverageHeartrate * (float64(act.MovingTime) / 60.0)
		if totalBeats > 0 {
			stats.MetersPerBeat = act.Distance / totalBeats
		}
	}
	if IsRunActivity(act) && act.AverageCadence > 0 && speedMMin > 0 {
		totalSPM := act.AverageCadence
		if totalSPM < 120 {
			totalSPM *= 2.0 // Strava reports running cadence per foot
		}
		if totalSPM > 100 && totalSPM < 260 {
			stride := speedMMin / totalSPM
			if stride >= 0.4 && stride <= 2.5 {
				stats.StrideLengthM = stride
			}
		}
	}

	// Ambient temperature (Garmin/device average_temp in °C; 0 is omitted/unrecorded in JSON)
	if act.AverageTemp != 0 && act.AverageTemp >= -30 && act.AverageTemp <= 55 {
		stats.TempC = act.AverageTemp
		stats.HasTemp = true
	}

	// Decode and downsample polyline
	if act.Map.Polyline != "" {
		if coords, err := decodePolyline(act.Map.Polyline); err == nil {
			stats.DownsampledPath = downsamplePath(coords, 15)
		}
	}

	// Calculate Decoupling from Streams (steady-state 1st half vs 2nd half)
	if act.Streams != nil {
		hrStream, okHR := act.Streams["heartrate"]
		timeStream, okTime := act.Streams["time"]
		distStream, okDist := act.Streams["distance"]

		if okHR && okTime && okDist && len(hrStream.Data) > 1 {
			hr := getFloatSlice(hrStream.Data)
			t := getFloatSlice(timeStream.Data)
			d := getFloatSlice(distStream.Data)

			if len(hr) == len(t) && len(hr) == len(d) {
				totalDistance := d[len(d)-1]
				halfDistance := totalDistance / 2.0

				// Find midpoint index in stream based on distance
				midIdx := 0
				for i, distVal := range d {
					if distVal >= halfDistance {
						midIdx = i
						break
					}
				}

				if midIdx > 0 && midIdx < len(d)-1 && isSteadyForDecoupling(act, hr, t) {
					// First half stats
					d1 := d[midIdx] - d[0]
					t1 := t[midIdx] - t[0]
					hr1 := averageFloat(hr[:midIdx+1])

					// Second half stats
					d2 := d[len(d)-1] - d[midIdx]
					t2 := t[len(t)-1] - t[midIdx]
					hr2 := averageFloat(hr[midIdx:])

					// If altitude stream is available, adjust each half for vertical gain to prevent terrain-induced false drift
					if altStream, okAlt := act.Streams["altitude"]; okAlt && len(altStream.Data) == len(d) && IsRunActivity(act) {
						alt := getFloatSlice(altStream.Data)
						var elevGain1, elevGain2 float64
						for k := 1; k <= midIdx; k++ {
							if diff := alt[k] - alt[k-1]; diff > 0 {
								elevGain1 += diff
							}
						}
						for k := midIdx + 1; k < len(alt); k++ {
							if diff := alt[k] - alt[k-1]; diff > 0 {
								elevGain2 += diff
							}
						}
						d1 += 7.5 * elevGain1
						d2 += 7.5 * elevGain2
					}

					if t1 > 0 && t2 > 0 && hr1 > 0 && hr2 > 0 {
						speed1 := d1 / (t1 / 60.0)
						speed2 := d2 / (t2 / 60.0)
						ef1 := speed1 / hr1
						ef2 := speed2 / hr2

						if ef1 > 0 {
							drift := ((ef1 - ef2) / ef1) * 100.0
							// Only mark as valid decoupling if within plausible physiological bounds
							// (extreme values > 35% or < -20% reflect non-steady interval rests or anomalies)
							if drift >= -20.0 && drift <= 35.0 {
								stats.DecouplingPct = drift
								stats.HasDecoupling = true
							}
						}
					}
				}

				// Optional altitude stream for flat-grade filtering and durability GAP
				var alt []float64
				if altStream, okAlt := act.Streams["altitude"]; okAlt && len(altStream.Data) == len(d) {
					alt = getFloatSlice(altStream.Data)
				}
				isRun := IsRunActivity(act)
				minSpeedMS, maxSpeedMS := 1.2, 7.5
				if !isRun {
					minSpeedMS, maxSpeedMS = 2.0, 22.0
				}

				// 1. Flat speed (m/min) bucketed by 5-bpm heart rate bins
				type hrAccum struct {
					dist float64
					secs float64
				}
				bins := make(map[int]*hrAccum)
				for i := 1; i < len(t); i++ {
					dt := t[i] - t[i-1]
					dd := d[i] - d[i-1]
					if dt <= 0 || dt > 15 || dd <= 0 {
						continue
					}
					spd := dd / dt
					if spd < minSpeedMS || spd > maxSpeedMS {
						continue
					}
					if hr[i] < 100 || hr[i] > 210 {
						continue
					}
					// If altitude stream is present, keep only flat terrain (|grade| <= 2.5%)
					if len(alt) == len(d) {
						grade := (alt[i] - alt[i-1]) / dd
						if math.Abs(grade) > 0.025 {
							continue
						}
					}
					bin := int(math.Round(hr[i]/5.0)) * 5
					acc := bins[bin]
					if acc == nil {
						acc = &hrAccum{}
						bins[bin] = acc
					}
					acc.dist += dd
					acc.secs += dt
				}
				for bin, acc := range bins {
					if acc.secs >= 60.0 && acc.dist > 0 {
						if stats.FlatSpeedByHR == nil {
							stats.FlatSpeedByHR = make(map[int]float64)
						}
						stats.FlatSpeedByHR[bin] = acc.dist / (acc.secs / 60.0)
					}
				}

				// 2. Long-run durability: compare EF in minutes 5–30 vs after 60+ minutes
				totalElapsed := t[len(t)-1] - t[0]
				if totalElapsed >= 4200 { // >= 70 minutes elapsed
					var earlyDist, earlySecs, earlyHRSum, earlyElev float64
					var lateDist, lateSecs, lateHRSum, lateElev float64
					t0 := t[0]
					for i := 1; i < len(t); i++ {
						dt := t[i] - t[i-1]
						dd := d[i] - d[i-1]
						if dt <= 0 || dt > 15 || dd < 0 || hr[i] < 60 || hr[i] > 230 {
							continue
						}
						relT := t[i] - t0
						var elevDelta float64
						if len(alt) == len(d) && isRun {
							if diff := alt[i] - alt[i-1]; diff > 0 {
								elevDelta = diff
							}
						}
						if relT >= 300 && relT <= 1800 {
							earlyDist += dd
							earlySecs += dt
							earlyHRSum += hr[i] * dt
							earlyElev += elevDelta
						} else if relT >= 3600 {
							lateDist += dd
							lateSecs += dt
							lateHRSum += hr[i] * dt
							lateElev += elevDelta
						}
					}
					if earlySecs >= 600 && lateSecs >= 600 && earlyHRSum > 0 && lateHRSum > 0 {
						earlyHR := earlyHRSum / earlySecs
						lateHR := lateHRSum / lateSecs
						earlyEffDist := earlyDist + 7.5*earlyElev
						lateEffDist := lateDist + 7.5*lateElev
						earlyEF := (earlyEffDist / (earlySecs / 60.0)) / earlyHR
						lateEF := (lateEffDist / (lateSecs / 60.0)) / lateHR
						if earlyEF > 0 && lateEF > 0 {
							ratio := (lateEF / earlyEF) * 100.0
							if ratio >= 60.0 && ratio <= 120.0 {
								stats.EarlyEF = earlyEF
								stats.LateEF = lateEF
								stats.DurabilityPct = ratio
								stats.HasDurability = true
							}
						}
					}
				}

				// 3. Heart Rate Recovery (HRR60): max valid 60s HR drop from sustained effort >= 135 bpm
				maxDrop := 0
				j := 0
				for i := 0; i < len(t); i++ {
					if hr[i] < 135 || hr[i] > 225 {
						continue
					}
					// Verify sustained effort (avoid 1s optical HR spikes): 20s prior avg within 12 bpm
					priorSum, priorCnt := 0.0, 0
					for k := i - 1; k >= 0 && t[i]-t[k] <= 20; k-- {
						priorSum += hr[k]
						priorCnt++
					}
					if priorCnt < 3 || math.Abs(hr[i]-(priorSum/float64(priorCnt))) > 12 {
						continue
					}
					if j < i {
						j = i
					}
					for j < len(t) && t[j]-t[i] < 58 {
						j++
					}
					if j >= len(t) {
						break
					}
					if t[j]-t[i] <= 68 && hr[j] >= 50 && hr[j] < hr[i] {
						drop := int(math.Round(hr[i] - hr[j]))
						if drop >= 10 && drop <= 75 && drop > maxDrop {
							maxDrop = drop
						}
					}
				}
				if maxDrop >= 10 {
					stats.HRR60 = maxDrop
					stats.HasHRR60 = true
				}
			}
		}
	}

	return stats
}

// ComputeYoYEF builds per-year Gaussian-smoothed aerobic efficiency curves on
// a shared Jan-Dec day-of-year axis. When steadyRoadOnly is true, only steady
// road runs (>= 5 km, non-trail, non-interval) are included.
func ComputeYoYEF(runs []*RunStats, steadyRoadOnly bool) map[int][]YoYEFPoint {
	type sample struct {
		doy   int
		date  string
		ef    float64
		adjEF float64
	}

	byYear := make(map[int][]sample)
	for _, r := range runs {
		if r == nil || r.Activity == nil || r.EF <= 0 {
			continue
		}
		if steadyRoadOnly && !IsSteadyRoadRun(r.Activity) {
			continue
		}
		loc := r.Activity.LocalStartTime()
		yr := loc.Year()
		if yr <= 1970 {
			continue
		}
		adj := r.AdjustedEF
		if adj <= 0 {
			adj = r.EF
		}
		byYear[yr] = append(byYear[yr], sample{
			doy:   loc.YearDay(),
			date:  loc.Format("2006-01-02"),
			ef:    r.EF,
			adjEF: adj,
		})
	}

	const sigmaDays = 18.0
	const twoSigmaSq = 2.0 * sigmaDays * sigmaDays
	const maxWindowDays = 54.0 // 3 * sigma
	const maxNearestDays = 21  // omit grid days far from any recorded run

	out := make(map[int][]YoYEFPoint)
	for yr, pts := range byYear {
		if len(pts) < 2 {
			continue
		}
		sort.Slice(pts, func(i, j int) bool {
			return pts[i].doy < pts[j].doy
		})
		firstDOY := pts[0].doy
		lastDOY := pts[len(pts)-1].doy

		var curve []YoYEFPoint
		for d := firstDOY; d <= lastDOY; d += 5 {
			if d > lastDOY {
				d = lastDOY
			}
			var wSum, efSum, adjSum float64
			minDist := 999
			for _, p := range pts {
				diff := p.doy - d
				if diff < 0 {
					diff = -diff
				}
				if diff < minDist {
					minDist = diff
				}
				if float64(diff) > maxWindowDays {
					continue
				}
				w := math.Exp(-float64(diff*diff) / twoSigmaSq)
				wSum += w
				efSum += w * p.ef
				adjSum += w * p.adjEF
			}
			if minDist <= maxNearestDays && wSum > 0 {
				refDate := time.Date(yr, 1, 1, 0, 0, 0, 0, time.UTC).
					AddDate(0, 0, d-1).Format("2006-01-02")
				curve = append(curve, YoYEFPoint{
					DayOfYear:  d,
					Date:       refDate,
					EF:         math.Round((efSum/wSum)*1000) / 1000,
					AdjustedEF: math.Round((adjSum/wSum)*1000) / 1000,
				})
			}
		}
		// Ensure exact lastDOY is included if not already the last point.
		if len(curve) > 0 && curve[len(curve)-1].DayOfYear != lastDOY {
			var wSum, efSum, adjSum float64
			for _, p := range pts {
				diff := float64(p.doy - lastDOY)
				if math.Abs(diff) > maxWindowDays {
					continue
				}
				w := math.Exp(-(diff * diff) / twoSigmaSq)
				wSum += w
				efSum += w * p.ef
				adjSum += w * p.adjEF
			}
			if wSum > 0 {
				refDate := time.Date(yr, 1, 1, 0, 0, 0, 0, time.UTC).
					AddDate(0, 0, lastDOY-1).Format("2006-01-02")
				curve = append(curve, YoYEFPoint{
					DayOfYear:  lastDOY,
					Date:       refDate,
					EF:         math.Round((efSum/wSum)*1000) / 1000,
					AdjustedEF: math.Round((adjSum/wSum)*1000) / 1000,
				})
			}
		}
		if len(curve) >= 2 {
			out[yr] = curve
		}
	}
	return out
}

// ComputeTrainingLoadSeries computes a daily Banister HR TRIMP + CTL (42d) / ATL (7d) / TSB time series.
// dailyTRIMP maps "YYYY-MM-DD" to total TRIMP for that day. If year > 0, only dates in that year are returned,
// while EWMA state is still carried over from the beginning of history.
func ComputeTrainingLoadSeries(dailyTRIMP map[string]float64, year int) []TrainingLoadPoint {
	if len(dailyTRIMP) == 0 {
		return nil
	}

	dates := make([]string, 0, len(dailyTRIMP))
	for d := range dailyTRIMP {
		dates = append(dates, d)
	}
	sort.Strings(dates)

	startDate, err1 := time.Parse("2006-01-02", dates[0])
	endDate, err2 := time.Parse("2006-01-02", dates[len(dates)-1])
	if err1 != nil || err2 != nil || endDate.Before(startDate) {
		return nil
	}

	var out []TrainingLoadPoint
	ctl, atl := 0.0, 0.0
	for cur := startDate; !cur.After(endDate); cur = cur.AddDate(0, 0, 1) {
		key := cur.Format("2006-01-02")
		trimp := dailyTRIMP[key]
		tsb := ctl - atl
		ctl += (trimp - ctl) / 42.0
		atl += (trimp - atl) / 7.0

		if year == 0 || cur.Year() == year {
			out = append(out, TrainingLoadPoint{
				Date:  key,
				TRIMP: math.Round(trimp*10) / 10,
				CTL:   math.Round(ctl*10) / 10,
				ATL:   math.Round(atl*10) / 10,
				TSB:   math.Round(tsb*10) / 10,
			})
		}
	}
	return out
}

// computeActivityTRIMP computes Banister HR TRIMP for a single activity using stream BPM seconds if available.
func computeActivityTRIMP(act *ActivityDetail, hrSummary *ActivityHRSummary, hrMax float64) float64 {
	const hrRest = 55.0
	if hrMax <= hrRest+20 {
		hrMax = 190.0
	}
	denom := hrMax - hrRest

	if hrSummary != nil && len(hrSummary.BPMSeconds) > 0 {
		total := 0.0
		for bpm, secs := range hrSummary.BPMSeconds {
			if secs <= 0 || bpm <= int(hrRest) {
				continue
			}
			hrr := (float64(bpm) - hrRest) / denom
			if hrr < 0 {
				hrr = 0
			} else if hrr > 1.05 {
				hrr = 1.05
			}
			total += (float64(secs) / 60.0) * hrr * 0.64 * math.Exp(1.92*hrr)
		}
		return total
	}

	if act != nil && act.AverageHeartrate > hrRest && act.MovingTime > 0 {
		hrr := (act.AverageHeartrate - hrRest) / denom
		if hrr < 0 {
			hrr = 0
		} else if hrr > 1.05 {
			hrr = 1.05
		}
		return (float64(act.MovingTime) / 60.0) * hrr * 0.64 * math.Exp(1.92*hrr)
	}
	return 0
}

func decodePolyline(encoded string) ([][2]float64, error) {
	var coords [][2]float64
	var index, lat, lng int

	for index < len(encoded) {
		var shift, result int
		for {
			if index >= len(encoded) {
				return nil, fmt.Errorf("invalid polyline encoding")
			}
			b := int(encoded[index]) - 63
			index++
			result |= (b & 0x1f) << shift
			shift += 5
			if b < 0x20 {
				break
			}
		}
		var dlat int
		if (result & 1) != 0 {
			dlat = ^(result >> 1)
		} else {
			dlat = result >> 1
		}
		lat += dlat

		shift, result = 0, 0
		for {
			if index >= len(encoded) {
				return nil, fmt.Errorf("invalid polyline encoding")
			}
			b := int(encoded[index]) - 63
			index++
			result |= (b & 0x1f) << shift
			shift += 5
			if b < 0x20 {
				break
			}
		}
		var dlng int
		if (result & 1) != 0 {
			dlng = ^(result >> 1)
		} else {
			dlng = result >> 1
		}
		lng += dlng

		coords = append(coords, [2]float64{
			float64(lat) / 1e5,
			float64(lng) / 1e5,
		})
	}
	return coords, nil
}

func downsamplePath(coords [][2]float64, numPoints int) [][2]float64 {
	if len(coords) == 0 {
		return nil
	}
	if len(coords) < numPoints {
		// Simple fallback if there are too few points
		res := make([][2]float64, numPoints)
		for i := 0; i < numPoints; i++ {
			idx := (i * len(coords)) / numPoints
			res[i] = coords[idx]
		}
		return res
	}

	cumDist := make([]float64, len(coords))
	var totalDist float64
	for i := 1; i < len(coords); i++ {
		dy := coords[i][0] - coords[i-1][0]
		dx := (coords[i][1] - coords[i-1][1]) * math.Cos(coords[i-1][0]*math.Pi/180.0)
		dist := math.Sqrt(dx*dx + dy*dy)
		totalDist += dist
		cumDist[i] = totalDist
	}

	sampled := make([][2]float64, numPoints)
	sampled[0] = coords[0]
	sampled[numPoints-1] = coords[len(coords)-1]

	for i := 1; i < numPoints-1; i++ {
		target := float64(i) * totalDist / float64(numPoints-1)
		idx := 1
		for idx < len(coords) && cumDist[idx] < target {
			idx++
		}
		if idx >= len(coords) {
			sampled[i] = coords[len(coords)-1]
			continue
		}

		dPrev := cumDist[idx-1]
		dNext := cumDist[idx]
		fraction := 0.0
		if dNext != dPrev {
			fraction = (target - dPrev) / (dNext - dPrev)
		}

		lat := coords[idx-1][0] + fraction*(coords[idx][0]-coords[idx-1][0])
		lng := coords[idx-1][1] + fraction*(coords[idx][1]-coords[idx-1][1])
		sampled[i] = [2]float64{lat, lng}
	}
	return sampled
}

func pathDistance(path1, path2 [][2]float64) float64 {
	if len(path1) != len(path2) || len(path1) == 0 {
		return 999999.0
	}
	var sum float64
	for i := 0; i < len(path1); i++ {
		dy := path1[i][0] - path2[i][0]
		dx := (path1[i][1] - path2[i][1]) * math.Cos(path1[i][0]*math.Pi/180.0)
		distMeters := math.Sqrt(dx*dx+dy*dy) * 111000.0
		sum += distMeters
	}
	return sum / float64(len(path1))
}

func pathDistanceBiDirectional(path1, path2 [][2]float64) float64 {
	n := len(path1)
	if n != len(path2) || n == 0 {
		return 999999.0
	}

	var sum1, sum2 float64
	for i := 0; i < n; i++ {
		// Forward comparison: path1[i] vs path2[i]
		dy1 := path1[i][0] - path2[i][0]
		dx1 := (path1[i][1] - path2[i][1]) * math.Cos(path1[i][0]*math.Pi/180.0)
		sum1 += math.Sqrt(dx1*dx1 + dy1*dy1)

		// Reverse comparison: path1[i] vs path2[n - 1 - i]
		revIdx := n - 1 - i
		dy2 := path1[i][0] - path2[revIdx][0]
		dx2 := (path1[i][1] - path2[revIdx][1]) * math.Cos(path1[i][0]*math.Pi/180.0)
		sum2 += math.Sqrt(dx2*dx2 + dy2*dy2)
	}

	d1 := (sum1 / float64(n)) * 111000.0
	d2 := (sum2 / float64(n)) * 111000.0

	if d1 < d2 {
		return d1
	}
	return d2
}

func clusterRuns(runs []*RunStats) []*RouteCluster {
	var clusters []*RouteCluster

	for _, run := range runs {
		matchedClusterIdx := -1
		minDist := 150.0 // 150 meters similarity threshold

		for i, cluster := range clusters {
			// 1. Distance check: must be within 15% distance difference
			distDiffPct := math.Abs(run.Activity.Distance-cluster.Distance) / cluster.Distance
			if distDiffPct > 0.15 {
				continue
			}

			// 2. Spatial proximity check on start/end coordinates before running full path comparison
			if len(run.DownsampledPath) > 0 && len(cluster.Runs[0].DownsampledPath) > 0 {
				p1 := run.DownsampledPath
				p2 := cluster.Runs[0].DownsampledPath
				n2 := len(p2)

				// Fast bounding check: start of p1 vs start of p2 (forward) or end of p2 (reverse)
				// 0.008 degrees is ~800m. If starts are far apart in both directions, routes cannot match.
				fwdLatDiff := math.Abs(p1[0][0] - p2[0][0])
				fwdLngDiff := math.Abs(p1[0][1] - p2[0][1])
				revLatDiff := math.Abs(p1[0][0] - p2[n2-1][0])
				revLngDiff := math.Abs(p1[0][1] - p2[n2-1][1])

				if (fwdLatDiff > 0.008 || fwdLngDiff > 0.008) && (revLatDiff > 0.008 || revLngDiff > 0.008) {
					continue
				}

				dist := pathDistanceBiDirectional(p1, p2)
				if dist < minDist {
					minDist = dist
					matchedClusterIdx = i
				}
			}
		}

		if matchedClusterIdx != -1 {
			clusters[matchedClusterIdx].Runs = append(clusters[matchedClusterIdx].Runs, run)
		} else {
			// Create a new cluster
			newCluster := &RouteCluster{
				ID:        len(clusters) + 1,
				Distance:  run.Activity.Distance,
				RouteName: fmt.Sprintf("Route %d (~%.1f km)", len(clusters)+1, run.Activity.Distance/1000.0),
				Runs:      []*RunStats{run},
			}
			clusters = append(clusters, newCluster)
		}
	}

	return clusters
}

func printReport(segments []*SegmentSummaryStats, clusters []*RouteCluster) {
	if len(segments) > 0 {
		fmt.Println("\n================================================================================")
		fmt.Println("                      REPEATED SEGMENT PROGRESSION ANALYSIS                     ")
		fmt.Println("================================================================================")

		for _, seg := range segments {
			if len(seg.Efforts) < 2 {
				continue
			}

			fmt.Printf("\nSegment: %s (~%.1f km, Grade: %.1f%%, Efforts: %d)\n",
				seg.SegmentName, seg.Distance/1000.0, seg.AverageGrade, len(seg.Efforts))
			fmt.Println("--------------------------------------------------------------------------------")
			fmt.Printf("%-10s  %-8s  %-10s  %-10s  %-10s  %-8s  %-12s  %-10s\n",
				"Date", "Time", "Raw Pace", "Adj Pace", "Avg HR", "Raw EF", "Adj EF", "Fatigue Load")

			for _, effort := range seg.Efforts {
				dateStr := effort.LocalStartTime().Format("2006-01-02")
				timeStr := formatDuration(effort.MovingTime)
				rawPaceStr := formatPace(effort.AvgPaceMinKm)
				adjPaceStr := formatPace(effort.AdjustedPaceMinKm)
				hrStr := fmt.Sprintf("%.0f", effort.AvgHeartrate)
				rawEFStr := fmt.Sprintf("%.3f", effort.EF)
				adjEFStr := fmt.Sprintf("%.3f", effort.AdjustedEF)
				fatigueStr := fmt.Sprintf("+%.1f%%", effort.FatigueBonusPct)

				fmt.Printf("%-10s  %-8s  %-10s  %-10s  %-10s  %-8s  %-12s  %-10s\n",
					dateStr, timeStr, rawPaceStr, adjPaceStr, hrStr, rawEFStr, adjEFStr, fatigueStr)
			}
		}
	}

	// Sort clusters by number of runs descending so the most frequent routes appear first
	sort.Slice(clusters, func(i, j int) bool {
		return len(clusters[i].Runs) > len(clusters[j].Runs)
	})

	fmt.Println("\n================================================================================")
	fmt.Println("                       RUNNING FITNESS & ROUTE ANALYSIS                         ")
	fmt.Println("================================================================================")

	for _, cluster := range clusters {
		// Only display routes run more than once
		if len(cluster.Runs) < 2 {
			continue
		}

		fmt.Printf("\n%s (Total Runs: %d)\n", cluster.RouteName, len(cluster.Runs))
		fmt.Println("--------------------------------------------------------------------------------")
		fmt.Printf("%-10s  %-8s  %-8s  %-10s  %-10s  %-10s  %-10s\n",
			"Date", "Dist(km)", "Time", "Pace(/km)", "Avg HR(bpm)", "EF(m/beat)", "Decouple")

		for _, run := range cluster.Runs {
			dateStr := run.Activity.LocalStartTime().Format("2006-01-02")
			distKm := run.Activity.Distance / 1000.0
			duration := formatDuration(run.Activity.MovingTime)
			paceStr := formatPace(run.AvgPaceMinKm)
			hrStr := fmt.Sprintf("%.0f", run.Activity.AverageHeartrate)
			efStr := fmt.Sprintf("%.3f", run.EF)

			decoupleStr := "N/A"
			if run.HasDecoupling {
				decoupleStr = fmt.Sprintf("%+.1f%%", run.DecouplingPct)
			}

			fmt.Printf("%-10s  %-8.2f  %-8s  %-10s  %-10s  %-10s  %-10s\n",
				dateStr, distKm, duration, paceStr, hrStr, efStr, decoupleStr)
		}

		// Trend analysis for this cluster
		firstRun := cluster.Runs[0]
		lastRun := cluster.Runs[len(cluster.Runs)-1]
		efDiff := lastRun.EF - firstRun.EF
		efImprovementPct := (efDiff / firstRun.EF) * 100.0

		fmt.Printf("Trend: Efficiency change: %+.1f%% ", efImprovementPct)
		if efImprovementPct > 3.0 {
			fmt.Println("[+] (Cardiovascular fitness is improving on this route)")
		} else if efImprovementPct < -3.0 {
			fmt.Println("[-] (Cardiovascular efficiency is down on this route)")
		} else {
			fmt.Println("[=] (Efficiency remains stable)")
		}
	}
	fmt.Println("================================================================================")
	fmt.Println()
}

func getFloatSlice(data []interface{}) []float64 {
	res := make([]float64, len(data))
	for i, v := range data {
		if f, ok := v.(float64); ok {
			res[i] = f
		}
	}
	return res
}

func averageFloat(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	var sum float64
	for _, v := range data {
		sum += v
	}
	return sum / float64(len(data))
}

func formatDuration(secs int) string {
	h := secs / 3600
	m := (secs % 3600) / 60
	s := secs % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

func formatPace(paceDecimal float64) string {
	min := int(paceDecimal)
	sec := int((paceDecimal - float64(min)) * 60)
	return fmt.Sprintf("%d:%02d", min, sec)
}
