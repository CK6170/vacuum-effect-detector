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

// DetectSinusoidalNoiseWeights analyzes weight sensor data to detect sinusoidal noise patterns
func DetectSinusoidalNoiseWeights(filename string, winSizeSec, powerRatioThresh, coDetectionWindowSec float64) (*types.DetectionResult, error) {
	startTime := time.Now()

	fmt.Printf("Processing file: %s\n", filename)

	// Create detection parameters
	params := types.DefaultDetectionParameters()
	params.WindowSizeSec = winSizeSec
	params.PowerRatioThreshold = powerRatioThresh
	params.CoDetectionWindowSec = coDetectionWindowSec

	// Load data from Excel file
	dataset, err := utils.ReadExcelWeightData(filename)
	if err != nil {
		return &types.DetectionResult{
			Filename: filepath.Base(filename),
			Error:    fmt.Errorf("failed to load data: %w", err),
		}, err
	}

	fmt.Printf("Estimated fs: %.3f Hz\n", dataset.SamplingRate)

	// Calculate window size in samples
	windowSize := int(math.Round(params.WindowSizeSec * dataset.SamplingRate))
	params.MinGapSamples = int(math.Round(params.CoDetectionWindowSec * dataset.SamplingRate))

	fmt.Printf("FFT window: %d samples (%.2f s)\n", windowSize, params.WindowSizeSec)

	// Initialize detection results
	result := &types.DetectionResult{
		Filename:             filepath.Base(filename),
		SinusoidalDetections: make([][]types.SinusoidalDetection, 4),
		Parameters:           params,
	}

	// Create FFT analyzer
	analyzer := NewFFTAnalyzer()

	// Process each weight channel
	for channel := 0; channel < 4; channel++ {
		// Extract signal for this channel
		signal := make([]float64, len(dataset.Data))
		for i, data := range dataset.Data {
			signal[i] = data.GetWeight(channel)
		}

		// Perform sliding window analysis
		detectionPoints := analyzer.SlidingWindowAnalysis(
			signal,
			dataset.SamplingRate,
			windowSize,
			params.PowerRatioThreshold,
			params.MinimumAmplitude,
			params.MinGapSamples,
		)

		// Convert detection points to sinusoidal detections
		channelDetections := make([]types.SinusoidalDetection, len(detectionPoints))
		for i, dp := range detectionPoints {
			channelDetections[i] = types.SinusoidalDetection{
				Index:      dp.Index,
				Timestamp:  dataset.Data[dp.Index].Timestamp,
				Frequency:  dp.Frequency,
				Phase:      dp.Phase,
				PowerRatio: dp.PowerRatio,
				Channel:    channel,
			}
		}

		result.SinusoidalDetections[channel] = channelDetections
	}

	// Detect vacuum events by analyzing anti-phase patterns
	vacuumEvents := detectVacuumEvents(result.SinusoidalDetections, params, dataset.Data)
	result.VacuumEvents = vacuumEvents

	// Extract vacuum timestamps
	result.VacuumTimes = make([]time.Time, len(vacuumEvents))
	for i, event := range vacuumEvents {
		result.VacuumTimes[i] = event.Timestamp
	}

	// Save results to files (CSV and visualization)
	err = saveResults(result, filename)
	if err != nil {
		fmt.Printf("Warning: failed to save results: %v\n", err)
	}

	// Save visualization
	err = SaveResultsWithVisualization(result, dataset, filename)
	if err != nil {
		fmt.Printf("Warning: failed to save visualization: %v\n", err)
	}

	result.ProcessingTime = time.Since(startTime)
	return result, nil
}

// detectVacuumEvents analyzes sinusoidal detections to find vacuum events
func detectVacuumEvents(detections [][]types.SinusoidalDetection, params types.DetectionParameters, data []types.WeightData) []types.VacuumEvent {
	var allDetections []timeIndexedDetection
	var vacuumEvents []types.VacuumEvent

	// Create master timeline of all detections
	for channel, channelDetections := range detections {
		for detIdx, detection := range channelDetections {
			allDetections = append(allDetections, timeIndexedDetection{
				detection: detection,
				channel:   channel,
				detIndex:  detIdx,
			})
		}
	}

	// Sort detections by timestamp
	for i := 0; i < len(allDetections); i++ {
		for j := i + 1; j < len(allDetections); j++ {
			if allDetections[i].detection.Timestamp.After(allDetections[j].detection.Timestamp) {
				allDetections[i], allDetections[j] = allDetections[j], allDetections[i]
			}
		}
	}

	// Analyze temporal coincidence and phase relationships
	coDetectionWindowDuration := time.Duration(params.CoDetectionWindowSec * float64(time.Second))

	for i := 0; i < len(allDetections); i++ {
		baseTime := allDetections[i].detection.Timestamp

		// Find all detections within co-detection window
		var windowDetections []timeIndexedDetection
		for j := 0; j < len(allDetections); j++ {
			timeDiff := allDetections[j].detection.Timestamp.Sub(baseTime)
			if timeDiff >= -coDetectionWindowDuration/2 && timeDiff <= coDetectionWindowDuration/2 {
				windowDetections = append(windowDetections, allDetections[j])
			}
		}

		// Create channel info structure
		channelInfo := make([]channelDetectionInfo, 4)
		for _, wd := range windowDetections {
			ch := wd.channel
			channelInfo[ch].hasDetection = true
			channelInfo[ch].frequency = wd.detection.Frequency
			channelInfo[ch].phase = wd.detection.Phase
			channelInfo[ch].detection = wd.detection
		}

		// Check for anti-phase patterns
		found14 := checkAntiPhase(channelInfo, 0, 3, params)
		found23 := checkAntiPhase(channelInfo, 1, 2, params)

		// Vacuum event detected if both pairs show anti-phase behavior
		if found14 && found23 {
			// Check for duplicate detection (avoid events too close in time)
			isDuplicate := false
			for _, existingEvent := range vacuumEvents {
				timeDiff := baseTime.Sub(existingEvent.Timestamp)
				if math.Abs(timeDiff.Seconds()) < 0.1 {
					isDuplicate = true
					break
				}
			}

			if !isDuplicate {
				// Create vacuum event
				event := types.VacuumEvent{
					Timestamp: baseTime,
					Pairs:     [][2]int{{0, 3}, {1, 2}}, // Weight1/Weight4 and Weight2/Weight3
				}

				// Add contributing detections
				for _, wd := range windowDetections {
					event.Detections = append(event.Detections, wd.detection)
				}

				vacuumEvents = append(vacuumEvents, event)
				fmt.Printf("Antiphase (same freq) at %v: W1/W4 and W2/W3\n", baseTime)
			}
		}
	}

	return vacuumEvents
}

// timeIndexedDetection wraps a detection with its channel and index information
type timeIndexedDetection struct {
	detection types.SinusoidalDetection
	channel   int
	detIndex  int
}

// channelDetectionInfo holds detection information for a specific channel
type channelDetectionInfo struct {
	hasDetection bool
	frequency    float64
	phase        float64
	detection    types.SinusoidalDetection
}

// checkAntiPhase checks if two channels have anti-phase behavior with matching frequencies
func checkAntiPhase(channelInfo []channelDetectionInfo, ch1, ch2 int, params types.DetectionParameters) bool {
	if !channelInfo[ch1].hasDetection || !channelInfo[ch2].hasDetection {
		return false
	}

	// Check frequency matching
	freqDiff := math.Abs(channelInfo[ch1].frequency - channelInfo[ch2].frequency)
	if freqDiff >= params.FrequencyTolerance {
		return false
	}

	// Check phase difference for anti-phase behavior
	return utils.IsAntiPhase(channelInfo[ch1].phase, channelInfo[ch2].phase, params.PhaseDifferenceThresh)
}

// saveResults saves detection results to output files
func saveResults(result *types.DetectionResult, inputFilename string) error {
	// Create output directory
	dirPath, basename := filepath.Split(inputFilename)
	name := basename[:len(basename)-len(filepath.Ext(basename))] // Remove extension
	outdir := filepath.Join(dirPath, name)

	err := os.MkdirAll(outdir, 0755)
	if err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Create parameter string for filename
	params := result.Parameters
	paramStr := fmt.Sprintf("win_size_sec=%.1f_thr=%.2f_codet=%.2f",
		params.WindowSizeSec, params.PowerRatioThreshold, params.CoDetectionWindowSec)

	// Clean parameter string for filename (remove problematic characters)
	paramStr = strings.ReplaceAll(paramStr, ".", "_")
	paramStr = strings.ReplaceAll(paramStr, "=", "_")

	// Save detection results as CSV
	csvFilename := fmt.Sprintf("%s_detections_go.csv", paramStr)
	csvPath := filepath.Join(outdir, csvFilename)

	err = saveDetectionCSV(result, csvPath)
	if err != nil {
		return fmt.Errorf("failed to save CSV: %w", err)
	}

	fmt.Printf("Saved detection summary to: %s\n", csvPath)
	fmt.Printf("  • %d vacuum events\n", len(result.VacuumEvents))
	fmt.Printf("  • %d total sinusoidal detections\n", result.TotalSinusoidalDetections())

	return nil
}

// saveDetectionCSV saves detection results to a CSV file
func saveDetectionCSV(result *types.DetectionResult, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Write statistics summary as comments at the top
	err = writeStatisticsSummary(file, result)
	if err != nil {
		return err
	}

	// Write CSV header right before the data
	header := "detection_type,timestamp,frequency_hz,phase_radians,phase_degrees\n"
	_, err = file.WriteString(header)
	if err != nil {
		return err
	}

	// Write vacuum events
	for _, event := range result.VacuumEvents {
		line := fmt.Sprintf("vacuum_event,%s,,,\n", event.Timestamp.Format("2006-01-02 15:04:05.000"))
		_, err = file.WriteString(line)
		if err != nil {
			return err
		}
	}

	// Write sinusoidal detections for each channel
	for channel, detections := range result.SinusoidalDetections {
		channelName := fmt.Sprintf("weight_%d", channel+1)
		for _, detection := range detections {
			line := fmt.Sprintf("sinusoidal_%s,%s,%.3f,%.3f,%.1f\n",
				channelName,
				detection.Timestamp.Format("2006-01-02 15:04:05.000"),
				detection.Frequency,
				detection.Phase,
				detection.Phase*180.0/math.Pi)

			_, err = file.WriteString(line)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// writeStatisticsSummary writes statistics summary to the CSV file as comments
func writeStatisticsSummary(file *os.File, result *types.DetectionResult) error {
	// Calculate statistics
	totalSinusoidalDetections := result.TotalSinusoidalDetections()
	totalVacuumEvents := len(result.VacuumEvents)

	// Count detections per channel
	channelCounts := make([]int, 4)
	var allFrequencies []float64
	var allPhases []float64

	for channel, detections := range result.SinusoidalDetections {
		channelCounts[channel] = len(detections)
		for _, detection := range detections {
			allFrequencies = append(allFrequencies, detection.Frequency)
			allPhases = append(allPhases, detection.Phase)
		}
	}

	// Calculate frequency statistics
	var freqMean, freqMin, freqMax, freqStd float64
	if len(allFrequencies) > 0 {
		freqMin = allFrequencies[0]
		freqMax = allFrequencies[0]
		freqSum := 0.0

		for _, freq := range allFrequencies {
			if freq < freqMin {
				freqMin = freq
			}
			if freq > freqMax {
				freqMax = freq
			}
			freqSum += freq
		}

		freqMean = freqSum / float64(len(allFrequencies))

		// Calculate standard deviation
		if len(allFrequencies) > 1 {
			sumSquaredDiff := 0.0
			for _, freq := range allFrequencies {
				diff := freq - freqMean
				sumSquaredDiff += diff * diff
			}
			freqStd = math.Sqrt(sumSquaredDiff / float64(len(allFrequencies)-1))
		}
	}

	// Calculate processing time and file info
	processingTime := result.ProcessingTime
	timestamp := time.Now()

	// Write summary as CSV comments
	summary := fmt.Sprintf(`# ============================================================
# VACUUM EFFECT DETECTION - STATISTICS SUMMARY
# ============================================================
# File: %s
# Generated: %s
# Processing Time: %v
# 
# DETECTION PARAMETERS:
# Window Size: %.1f seconds
# Power Ratio Threshold: %.3f
# Co-detection Window: %.3f seconds
# 
# DETECTION RESULTS:
# Total Vacuum Events: %d
# Total Sinusoidal Detections: %d
# 
# DETECTIONS BY CHANNEL:
# Weight 1 (Ch1): %d detections
# Weight 2 (Ch2): %d detections
# Weight 3 (Ch3): %d detections
# Weight 4 (Ch4): %d detections
# 
# FREQUENCY ANALYSIS:
# Mean Frequency: %.3f Hz
# Min Frequency: %.3f Hz
# Max Frequency: %.3f Hz
# Frequency Std Dev: %.3f Hz
# 
# VACUUM EVENT DETAILS:`,
		result.Filename,
		timestamp.Format("2006-01-02 15:04:05"),
		processingTime,
		result.Parameters.WindowSizeSec,
		result.Parameters.PowerRatioThreshold,
		result.Parameters.CoDetectionWindowSec,
		totalVacuumEvents,
		totalSinusoidalDetections,
		channelCounts[0], channelCounts[1], channelCounts[2], channelCounts[3],
		freqMean, freqMin, freqMax, freqStd)

	// Add vacuum event details
	for i, event := range result.VacuumEvents {
		summary += fmt.Sprintf("\n# Vacuum Event %d: %s", i+1, event.Timestamp.Format("2006-01-02 15:04:05.000"))
		summary += fmt.Sprintf(" (Channels: %s)", formatChannelPairs(event.Pairs))
	}

	summary += "\n# ============================================================\n# DATA SECTION\n# ============================================================\n"

	_, err := file.WriteString(summary)
	return err
}

// formatChannelPairs formats channel pairs for display
func formatChannelPairs(pairs [][2]int) string {
	var pairStrs []string
	for _, pair := range pairs {
		pairStrs = append(pairStrs, fmt.Sprintf("W%d/W%d", pair[0]+1, pair[1]+1))
	}
	return strings.Join(pairStrs, ", ")
}
