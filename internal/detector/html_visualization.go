package detector

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"vacuum-effect-detector/internal/types"
	"vacuum-effect-detector/pkg/utils"
)

// PlotData represents data for JavaScript plotting (DEPRECATED - use CreateSimpleHTMLReport instead)
type PlotData struct {
	Timestamps      []string            `json:"timestamps"`
	Weight1         []float64           `json:"weight1"`
	Weight2         []float64           `json:"weight2"`
	Weight3         []float64           `json:"weight3"`
	Weight4         []float64           `json:"weight4"`
	TotalWeight     []float64           `json:"totalWeight"`
	Detections      []Detection         `json:"detections"`
	VacuumEvents    []VacuumEvent       `json:"vacuumEvents"`
	FrequencyData   []FrequencySpectrum `json:"frequencyData"`
	CorrelationData CorrelationMatrix   `json:"correlationData"`
	PhaseData       []PhaseRelationship `json:"phaseData"`
}

// FrequencySpectrum represents FFT analysis results
type FrequencySpectrum struct {
	Channel     int       `json:"channel"`
	Frequencies []float64 `json:"frequencies"`
	PowerValues []float64 `json:"powerValues"`
	PeakFreq    float64   `json:"peakFreq"`
	PeakPower   float64   `json:"peakPower"`
}

// CorrelationMatrix represents cross-channel correlations
type CorrelationMatrix struct {
	Labels []string    `json:"labels"`
	Values [][]float64 `json:"values"`
}

// PhaseRelationship represents phase differences between channels
type PhaseRelationship struct {
	Timestamp   string  `json:"timestamp"`
	Frequency   float64 `json:"frequency"`
	Phase14     float64 `json:"phase14"`     // Phase difference between channels 1 and 4
	Phase23     float64 `json:"phase23"`     // Phase difference between channels 2 and 3
	IsAntiPhase bool    `json:"isAntiPhase"` // Whether this represents anti-phase behavior
}

// Detection represents a sinusoidal detection for HTML
type Detection struct {
	Timestamp string  `json:"timestamp"`
	Channel   int     `json:"channel"`
	Frequency float64 `json:"frequency"`
	Power     float64 `json:"power"`
	Color     string  `json:"color"`
}

// VacuumEvent represents a vacuum event for HTML
type VacuumEvent struct {
	Timestamp string `json:"timestamp"`
	Details   string `json:"details"`
}

// DataSummary contains statistical information about the data
type DataSummary struct {
	Filename             string                 `json:"filename"`
	TotalSamples         int                    `json:"totalSamples"`
	Duration             string                 `json:"duration"`
	SamplingRate         float64                `json:"samplingRate"`
	VacuumEventCount     int                    `json:"vacuumEventCount"`
	SinusoidalDetections map[string]int         `json:"sinusoidalDetections"`
	WeightStats          map[string]WeightStats `json:"weightStats"`
	Parameters           ParameterSummary       `json:"parameters"`
}

// WeightStats contains statistics for each weight channel
type WeightStats struct {
	Min    float64 `json:"min"`
	Max    float64 `json:"max"`
	Mean   float64 `json:"mean"`
	StdDev float64 `json:"stdDev"`
	Range  float64 `json:"range"`
}

// ParameterSummary contains the detection parameters used
type ParameterSummary struct {
	WindowSize        float64 `json:"windowSize"`
	PowerRatioThresh  float64 `json:"powerRatioThresh"`
	CoDetectionWindow float64 `json:"coDetectionWindow"`
}

// CreateSimpleHTMLReport creates a working HTML report using a simplified approach
func CreateSimpleHTMLReport(result *types.DetectionResult, dataset *types.WeightDataSet, outputPath string) error {
	// Prepare basic data
	timestamps := make([]string, len(dataset.Data))
	weight1 := make([]float64, len(dataset.Data))
	weight2 := make([]float64, len(dataset.Data))
	weight3 := make([]float64, len(dataset.Data))
	weight4 := make([]float64, len(dataset.Data))
	totalWeight := make([]float64, len(dataset.Data))

	for i, data := range dataset.Data {
		timestamps[i] = data.Timestamp.Format("15:04:05.000")
		weight1[i] = data.Weight1
		weight2[i] = data.Weight2
		weight3[i] = data.Weight3
		weight4[i] = data.Weight4
		totalWeight[i] = data.TotalWeight()
	}

	// Get filename
	filename := filepath.Base(result.Filename)
	if ext := filepath.Ext(filename); ext != "" {
		filename = filename[:len(filename)-len(ext)]
	}

	// Format data for JavaScript
	timeArrayJS := "['" + strings.Join(timestamps, "','") + "']"

	weight1JS := "["
	for i, w := range weight1 {
		if i > 0 {
			weight1JS += ","
		}
		weight1JS += fmt.Sprintf("%.3f", w)
	}
	weight1JS += "]"

	weight2JS := "["
	for i, w := range weight2 {
		if i > 0 {
			weight2JS += ","
		}
		weight2JS += fmt.Sprintf("%.3f", w)
	}
	weight2JS += "]"

	weight3JS := "["
	for i, w := range weight3 {
		if i > 0 {
			weight3JS += ","
		}
		weight3JS += fmt.Sprintf("%.3f", w)
	}
	weight3JS += "]"

	weight4JS := "["
	for i, w := range weight4 {
		if i > 0 {
			weight4JS += ","
		}
		weight4JS += fmt.Sprintf("%.3f", w)
	}
	weight4JS += "]"

	totalWeightJS := "["
	for i, w := range totalWeight {
		if i > 0 {
			totalWeightJS += ","
		}
		totalWeightJS += fmt.Sprintf("%.3f", w)
	}
	totalWeightJS += "]"

	// Vacuum events
	vacuumTimes := make([]string, len(result.VacuumEvents))
	for i, event := range result.VacuumEvents {
		vacuumTimes[i] = event.Timestamp.Format("15:04:05.000")
	}
	vacuumTimesJS := ""
	if len(vacuumTimes) > 0 {
		vacuumTimesJS = "['" + strings.Join(vacuumTimes, "','") + "']"
	}

	// Sinusoidal detections
	var allDetectionTimes []string
	var allDetectionChannels []int
	for channel, detections := range result.SinusoidalDetections {
		for _, detection := range detections {
			allDetectionTimes = append(allDetectionTimes, detection.Timestamp.Format("15:04:05.000"))
			allDetectionChannels = append(allDetectionChannels, channel)
		}
	}

	detectionTimesJS := ""
	detectionChannelsJS := ""
	if len(allDetectionTimes) > 0 {
		detectionTimesJS = "['" + strings.Join(allDetectionTimes, "','") + "']"

		detectionChannelsJS = "["
		for i, ch := range allDetectionChannels {
			if i > 0 {
				detectionChannelsJS += ","
			}
			detectionChannelsJS += fmt.Sprintf("%d", ch)
		}
		detectionChannelsJS += "]"
	}

	// Generate HTML
	html := `<!DOCTYPE html>
<html>
<head>
    <title>` + filename + ` - Weight Sensor Analysis</title>
    <script src="https://cdn.plot.ly/plotly-latest.min.js"></script>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; background: #f0f0f0; }
        .container { max-width: 1200px; margin: 0 auto; background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        .header { text-align: center; margin-bottom: 20px; color: #333; }
        .info { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 15px; margin-bottom: 20px; }
        .info-item { background: #f8f9fa; padding: 15px; border-radius: 5px; text-align: center; border-left: 4px solid #007bff; }
        .info-item strong { display: block; color: #495057; margin-bottom: 5px; }
        .info-item .value { color: #007bff; font-size: 18px; font-weight: bold; }
        .plot-container { margin: 20px 0; }
        .footer { text-align: center; color: #6c757d; margin-top: 20px; font-size: 14px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>` + filename + `</h1>
            <h2>Weight Sensor Data Analysis</h2>
        </div>
        
        <div class="info">
            <div class="info-item">
                <strong>Window Size</strong>
                <span class="value">` + fmt.Sprintf("%.1fs", result.Parameters.WindowSizeSec) + `</span>
            </div>
            <div class="info-item">
                <strong>Power Threshold</strong>
                <span class="value">` + fmt.Sprintf("%.3f", result.Parameters.PowerRatioThreshold) + `</span>
            </div>
            <div class="info-item">
                <strong>Co-detection</strong>
                <span class="value">` + fmt.Sprintf("%.3fs", result.Parameters.CoDetectionWindowSec) + `</span>
            </div>
            <div class="info-item">
                <strong>Vacuum Events</strong>
                <span class="value">` + fmt.Sprintf("%d", len(result.VacuumEvents)) + `</span>
            </div>
            <div class="info-item">
                <strong>Data Points</strong>
                <span class="value">` + fmt.Sprintf("%d", len(dataset.Data)) + `</span>
            </div>
        </div>
        
        <div class="plot-container">
            <div id="weightPlot" style="height: 600px;"></div>
        </div>
        
        <div class="footer">
            Generated by Vacuum Effect Detector v1.0 | ` + time.Now().Format("2006-01-02 15:04:05") + `
        </div>
    </div>

    <script>
        var timeData = ` + timeArrayJS + `;
        var weight1Data = ` + weight1JS + `;
        var weight2Data = ` + weight2JS + `;
        var weight3Data = ` + weight3JS + `;
        var weight4Data = ` + weight4JS + `;
        var totalWeightData = ` + totalWeightJS + `;`

	if len(vacuumTimes) > 0 {
		html += `
        var vacuumTimeData = ` + vacuumTimesJS + `;`
	}

	if len(allDetectionTimes) > 0 {
		html += `
        var detectionTimeData = ` + detectionTimesJS + `;
        var detectionChannels = ` + detectionChannelsJS + `;`
	}

	html += `
        
        // Calculate Y-axis range for proper scaling
        var allYValues = weight1Data.concat(weight2Data, weight3Data, weight4Data, totalWeightData);
        var minY = Math.min.apply(null, allYValues);
        var maxY = Math.max.apply(null, allYValues);
        var yRange = maxY - minY;
        var yPadding = yRange * 0.1; // 10% padding
        var yMin = minY - yPadding;
        var yMax = maxY + yPadding;
        
        var data = [
            {
                x: timeData,
                y: weight1Data,
                type: 'scatter',
                mode: 'lines',
                name: 'Weight 1',
                line: {color: '#800080', width: 2}
            },
            {
                x: timeData,
                y: weight2Data,
                type: 'scatter',
                mode: 'lines',
                name: 'Weight 2',
                line: {color: '#008000', width: 2}
            },
            {
                x: timeData,
                y: weight3Data,
                type: 'scatter',
                mode: 'lines',
                name: 'Weight 3',
                line: {color: '#0000ff', width: 2}
            },
            {
                x: timeData,
                y: weight4Data,
                type: 'scatter',
                mode: 'lines',
                name: 'Weight 4',
                line: {color: '#ffa500', width: 2}
            },
            {
                x: timeData,
                y: totalWeightData,
                type: 'scatter',
                mode: 'lines',
                name: 'Total Weight',
                line: {color: '#000000', width: 3}
            }`

	// Add legend entries for detection types
	if len(result.VacuumEvents) > 0 {
		html += `,
            {
                x: [null],
                y: [null],
                type: 'scatter',
                mode: 'lines',
                name: 'Vacuum Events',
                line: {color: '#ff0000', width: 3},
                showlegend: true
            }`
	}

	// Add legend entries for sinusoidal detections per channel
	channelColors := []string{"#800080", "#008000", "#0000ff", "#ffa500"}
	channelNames := []string{"Ch1 Detections", "Ch2 Detections", "Ch3 Detections", "Ch4 Detections"}

	for channel, detections := range result.SinusoidalDetections {
		if len(detections) > 0 {
			html += `,
            {
                x: [null],
                y: [null],
                type: 'scatter',
                mode: 'lines',
                name: '` + channelNames[channel] + `',
                line: {color: '` + channelColors[channel] + `', width: 2, dash: 'dash'},
                showlegend: true
            }`
		}
	}

	html += `
        ];

        var shapes = [];`

	if len(vacuumTimes) > 0 {
		html += `
        
        // Add vertical lines for vacuum events
        for (var i = 0; i < vacuumTimeData.length; i++) {
            shapes.push({
                type: 'line',
                x0: vacuumTimeData[i],
                x1: vacuumTimeData[i],
                y0: yMin,
                y1: yMax,
                line: {
                    color: '#ff0000',
                    width: 3
                }
            });
        }`
	}

	if len(allDetectionTimes) > 0 {
		html += `
        
        // Add vertical lines for sinusoidal detections
        var channelColors = ['#800080', '#008000', '#0000ff', '#ffa500'];
        for (var i = 0; i < detectionTimeData.length; i++) {
            var channelColor = channelColors[detectionChannels[i]];
            shapes.push({
                type: 'line',
                x0: detectionTimeData[i],
                x1: detectionTimeData[i],
                y0: yMin,
                y1: yMax,
                line: {
                    color: channelColor,
                    width: 2,
                    dash: 'dash'
                }
            });
        }`
	}

	html += `

        var layout = {
            title: 'Weight Sensor Data with Detections',
            xaxis: {
                title: 'Time',
                gridcolor: '#e0e0e0',
                showgrid: true,
                tickmode: 'array',
                tickvals: timeData.filter((_, i) => i % Math.max(1, Math.floor(timeData.length / 8)) === 0),
                tickangle: -45,
                tickformat: '%H:%M:%S'
            },
            yaxis: {
                title: 'Weight (g)',
                gridcolor: '#e0e0e0',
                showgrid: true,
                range: [yMin, yMax]
            },
            hovermode: 'closest',
            showlegend: true,
            plot_bgcolor: '#ffffff',
            paper_bgcolor: '#ffffff',
            shapes: shapes,
            margin: {
                b: 100
            }
        };

        Plotly.newPlot('weightPlot', data, layout);
    </script>
</body>
</html>`

	// Write to file
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create HTML file: %w", err)
	}
	defer file.Close()

	_, err = file.WriteString(html)
	if err != nil {
		return fmt.Errorf("failed to write HTML content: %w", err)
	}

	fmt.Printf("Saved HTML report to: %s\n", outputPath)
	return nil
}

// GenerateHTML creates an HTML report for the detection results
func GenerateHTML(result *types.DetectionResult, dataset *types.WeightDataSet, outputPath string) error {
	// Direct call to simple HTML generation to avoid any template issues
	return CreateSimpleHTMLReport(result, dataset, outputPath)
}

// preparePlotData converts detection results to plot-friendly format (DEPRECATED - use CreateSimpleHTMLReport instead)
func preparePlotData(result *types.DetectionResult, dataset *types.WeightDataSet) PlotData {
	// This function is deprecated and should not be used anymore
	panic("preparePlotData is deprecated - use CreateSimpleHTMLReport instead")
	plotData := PlotData{
		Timestamps:   make([]string, len(dataset.Data)),
		Weight1:      make([]float64, len(dataset.Data)),
		Weight2:      make([]float64, len(dataset.Data)),
		Weight3:      make([]float64, len(dataset.Data)),
		Weight4:      make([]float64, len(dataset.Data)),
		TotalWeight:  make([]float64, len(dataset.Data)),
		Detections:   []Detection{},
		VacuumEvents: []VacuumEvent{},
	}

	// Fill weight data
	for i, data := range dataset.Data {
		plotData.Timestamps[i] = data.Timestamp.Format("2006-01-02T15:04:05.000Z")
		plotData.Weight1[i] = data.Weight1
		plotData.Weight2[i] = data.Weight2
		plotData.Weight3[i] = data.Weight3
		plotData.Weight4[i] = data.Weight4
		plotData.TotalWeight[i] = data.TotalWeight()
	}

	// Add sinusoidal detections
	colors := []string{"#800080", "#008000", "#0000ff", "#ffa500"}
	for channel, detections := range result.SinusoidalDetections {
		for _, detection := range detections {
			plotData.Detections = append(plotData.Detections, Detection{
				Timestamp: detection.Timestamp.Format("2006-01-02T15:04:05.000Z"),
				Channel:   channel,
				Frequency: detection.Frequency,
				Power:     detection.PowerRatio,
				Color:     colors[channel],
			})
		}
	}

	// Add vacuum events
	for _, event := range result.VacuumEvents {
		// Convert pairs to channel names
		var channelPairs []string
		for _, pair := range event.Pairs {
			channelPairs = append(channelPairs, fmt.Sprintf("W%d/W%d", pair[0]+1, pair[1]+1))
		}

		plotData.VacuumEvents = append(plotData.VacuumEvents, VacuumEvent{
			Timestamp: event.Timestamp.Format("2006-01-02T15:04:05.000Z"),
			Details:   fmt.Sprintf("Pairs: %s", strings.Join(channelPairs, ", ")),
		})
	}

	// Calculate frequency spectra for each channel
	samplingRate := dataset.SamplingRate
	if samplingRate == 0 {
		samplingRate = 83.33 // Default fallback
	}

	weightChannels := [][]float64{plotData.Weight1, plotData.Weight2, plotData.Weight3, plotData.Weight4}
	for channel, weights := range weightChannels {
		if len(weights) > 0 {
			freqs, powers := utils.CalculateFrequencySpectrum(weights, samplingRate)
			peakFreq, peakPower := utils.FindPeakFrequency(freqs, powers)

			plotData.FrequencyData = append(plotData.FrequencyData, FrequencySpectrum{
				Channel:     channel,
				Frequencies: freqs,
				PowerValues: powers,
				PeakFreq:    peakFreq,
				PeakPower:   peakPower,
			})
		}
	}

	// Calculate correlation matrix
	correlationMatrix := CorrelationMatrix{
		Labels: []string{"Weight 1", "Weight 2", "Weight 3", "Weight 4"},
		Values: make([][]float64, 4),
	}

	for i := 0; i < 4; i++ {
		correlationMatrix.Values[i] = make([]float64, 4)
		for j := 0; j < 4; j++ {
			if i == j {
				correlationMatrix.Values[i][j] = 1.0
			} else {
				correlationMatrix.Values[i][j] = utils.CalculateCorrelation(weightChannels[i], weightChannels[j])
			}
		}
	}
	plotData.CorrelationData = correlationMatrix

	// Calculate phase relationships for vacuum events
	for _, event := range result.VacuumEvents {
		// Find detections around this vacuum event time
		for _, detection1 := range event.Detections {
			for _, detection2 := range event.Detections {
				if detection1.Channel != detection2.Channel {
					// Calculate phase difference
					phaseDiff := math.Abs(detection1.Phase - detection2.Phase)
					if phaseDiff > math.Pi {
						phaseDiff = 2*math.Pi - phaseDiff
					}

					var phase14, phase23 float64
					isAntiPhase := false

					// Check for anti-phase pairs (1,4) and (2,3)
					if (detection1.Channel == 0 && detection2.Channel == 3) ||
						(detection1.Channel == 3 && detection2.Channel == 0) {
						phase14 = phaseDiff
						isAntiPhase = math.Abs(phaseDiff-math.Pi) < 0.3 // ~17 degrees tolerance
					} else if (detection1.Channel == 1 && detection2.Channel == 2) ||
						(detection1.Channel == 2 && detection2.Channel == 1) {
						phase23 = phaseDiff
						isAntiPhase = math.Abs(phaseDiff-math.Pi) < 0.3
					}

					if isAntiPhase {
						plotData.PhaseData = append(plotData.PhaseData, PhaseRelationship{
							Timestamp:   event.Timestamp.Format("2006-01-02T15:04:05.000Z"),
							Frequency:   detection1.Frequency,
							Phase14:     phase14,
							Phase23:     phase23,
							IsAntiPhase: isAntiPhase,
						})
						break // Only add one entry per vacuum event
					}
				}
			}
		}
	}

	return plotData
}

// prepareDataSummary creates statistical summary of the data (DEPRECATED - use CreateSimpleHTMLReport instead)
func prepareDataSummary(result *types.DetectionResult, dataset *types.WeightDataSet) DataSummary {
	// This function is deprecated and should not be used anymore
	panic("prepareDataSummary is deprecated - use CreateSimpleHTMLReport instead")
	if len(dataset.Data) == 0 {
		return DataSummary{}
	}

	// Calculate duration
	duration := dataset.Data[len(dataset.Data)-1].Timestamp.Sub(dataset.Data[0].Timestamp)

	// Calculate sampling rate
	samplingRate := float64(len(dataset.Data)-1) / duration.Seconds()

	// Count sinusoidal detections per channel
	sinusoidalDetections := make(map[string]int)
	for channel, detections := range result.SinusoidalDetections {
		channelName := fmt.Sprintf("Ch%d", channel+1)
		sinusoidalDetections[channelName] = len(detections)
	}

	// Calculate weight statistics
	weightStats := make(map[string]WeightStats)

	// Helper function to calculate stats
	calculateStats := func(values []float64) WeightStats {
		if len(values) == 0 {
			return WeightStats{}
		}

		min, max := values[0], values[0]
		sum := 0.0

		for _, v := range values {
			if v < min {
				min = v
			}
			if v > max {
				max = v
			}
			sum += v
		}

		mean := sum / float64(len(values))

		// Calculate standard deviation
		sumSquaredDiff := 0.0
		for _, v := range values {
			diff := v - mean
			sumSquaredDiff += diff * diff
		}
		var stdDev float64
		if len(values) > 1 {
			stdDev = sumSquaredDiff / float64(len(values)-1)
		}

		return WeightStats{
			Min:    min,
			Max:    max,
			Mean:   mean,
			StdDev: stdDev,
			Range:  max - min,
		}
	}

	// Extract weight data
	weight1, weight2, weight3, weight4, totalWeight := make([]float64, len(dataset.Data)), make([]float64, len(dataset.Data)), make([]float64, len(dataset.Data)), make([]float64, len(dataset.Data)), make([]float64, len(dataset.Data))
	for i, data := range dataset.Data {
		weight1[i] = data.Weight1
		weight2[i] = data.Weight2
		weight3[i] = data.Weight3
		weight4[i] = data.Weight4
		totalWeight[i] = data.TotalWeight()
	}

	weightStats["Weight 1"] = calculateStats(weight1)
	weightStats["Weight 2"] = calculateStats(weight2)
	weightStats["Weight 3"] = calculateStats(weight3)
	weightStats["Weight 4"] = calculateStats(weight4)
	weightStats["Total Weight"] = calculateStats(totalWeight)

	// Get clean filename
	filename := filepath.Base(result.Filename)
	if ext := filepath.Ext(filename); ext != "" {
		filename = filename[:len(filename)-len(ext)]
	}

	return DataSummary{
		Filename:             filename,
		TotalSamples:         len(dataset.Data),
		Duration:             fmt.Sprintf("%.2f seconds", duration.Seconds()),
		SamplingRate:         samplingRate,
		VacuumEventCount:     len(result.VacuumEvents),
		SinusoidalDetections: sinusoidalDetections,
		WeightStats:          weightStats,
		Parameters: ParameterSummary{
			WindowSize:        result.Parameters.WindowSizeSec,
			PowerRatioThresh:  result.Parameters.PowerRatioThreshold,
			CoDetectionWindow: result.Parameters.CoDetectionWindowSec,
		},
	}
}
