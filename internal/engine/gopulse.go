package engine

import (
	"net/http"
	"sync"
	"time"
)

type CustomCall func() (*http.Response, error)

type GoPulse struct {
	MaxRPS     int `json:"max_rps"`
	StartRPS   int `json:"start_rps"`
	CurrentRPS int `json:"current_rps"`

	RampUpSpeed    int           `json:"ramp_up_speed"`
	RampUpInterval time.Duration `json:"ramp_up_interval"`

	Mu sync.Mutex
	Wg sync.WaitGroup

	SuccessCount  int
	FailureCount  int
	ResponseTimes []time.Duration

	MetricInterval        time.Duration `json:"metric_interval"`
	SuccessIntervalCount  int
	FailureIntervalCount  int
	IntervalResponseTimes []time.Duration `json:"response_time_interval"`

	TestDuration time.Duration
	CustomCall   CustomCall
}

func (gp *GoPulse) Start() {

	metricTicker := time.NewTicker(gp.RampUpInterval)
	defer metricTicker.Stop()

	rampUpTicker := time.NewTicker(gp.RampUpInterval)
	defer rampUpTicker.Stop()

	done := time.After(gp.TestDuration)

	for {
		select {

		case <-done:
			gp.Wg.Wait()
			gp.finalResults()
			return

		case <-metricTicker.C:
			gp.Mu.Lock()
			gp.printStats()
			gp.SuccessIntervalCount, gp.FailureIntervalCount = 0, 0
			gp.IntervalResponseTimes = nil
			gp.Mu.Unlock()

		case <-rampUpTicker.C:
			gp.RampUp()

		default:
			sleepInterval := time.Second / time.Duration(gp.CurrentRPS)
			time.Sleep(sleepInterval)

			gp.Wg.Add(1)
			go gp.Call()

		}
	}

}

func (gp *GoPulse) finalResults() {
	if len(gp.ResponseTimes) == 0 {
		return
	}

	var total time.Duration
	minRs, maxRs := gp.ResponseTimes[0], gp.ResponseTimes[0]
	for _, d := range gp.ResponseTimes {
		total += d
		if d < minRs {
			minRs = d
		}
		if d > maxRs {
			maxRs = d
		}
	}
	avg := total / time.Duration(len(gp.ResponseTimes))
	successRate := float64(gp.SuccessCount) / float64(gp.SuccessCount+gp.FailureCount) * 100

	println("\n=== FINAL Load Test Results ===\n")
	println("Cumulative Requests: %d | Success Rate: %.2f%%\n", gp.SuccessCount+gp.FailureCount, successRate)
	println("Avg: %v | Min: %v | Max: %v\n", avg, minRs, maxRs)
}

func (gp *GoPulse) printStats() {
	if len(gp.IntervalResponseTimes) == 0 {
		return
	}

	var total time.Duration
	minRs, maxRs := gp.IntervalResponseTimes[0], gp.IntervalResponseTimes[0]
	for _, d := range gp.IntervalResponseTimes {
		total += d
		if d < minRs {
			minRs = d
		}
		if d > maxRs {
			maxRs = d
		}
	}
	avg := total / time.Duration(len(gp.IntervalResponseTimes))
	successRate := float64(gp.SuccessIntervalCount) / float64(gp.SuccessIntervalCount+gp.FailureIntervalCount) * 100

	println("\n--- Interval Stats ---\n")
	println("Interval Requests: %d | Interval RPS: %d | Successes: %d | Failures: %d\n", gp.SuccessIntervalCount+gp.FailureIntervalCount, (gp.SuccessIntervalCount+gp.FailureIntervalCount)/int(gp.MetricInterval.Seconds()), gp.SuccessIntervalCount, gp.FailureIntervalCount)
	println("Cumulative Requests: %d | Success Rate: %.2f%%\n", gp.SuccessIntervalCount+gp.FailureIntervalCount, successRate)
	println("Avg: %v | Min: %v | Max: %v\n", avg, minRs, maxRs)
}

func (gp *GoPulse) RampUp() {
	if gp.CurrentRPS < gp.MaxRPS {
		gp.CurrentRPS += gp.RampUpSpeed
	}
}

func (gp *GoPulse) Call() {
	defer gp.Wg.Done()

	start := time.Now()

	resp, err := gp.CustomCall()
	duration := time.Since(start)

	gp.Mu.Lock()
	defer gp.Mu.Unlock()

	if err != nil {
		gp.FailureCount++
		gp.FailureIntervalCount++
		return
	}
	defer resp.Body.Close()

	gp.ResponseTimes = append(gp.ResponseTimes, duration)
	gp.IntervalResponseTimes = append(gp.IntervalResponseTimes, duration)
	if resp.StatusCode == 200 {
		gp.SuccessCount++
		gp.SuccessIntervalCount++
	} else {
		gp.FailureCount++
		gp.FailureIntervalCount++
	}

	return
}
