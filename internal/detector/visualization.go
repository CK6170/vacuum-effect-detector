package detector

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"vacuum-effect-detector/internal/types"

	"github.com/wcharczuk/go-chart/v2"
	"github.com/wcharczuk/go-chart/v2/drawing"
)

// PlotResults creates and saves a visualization of the weight data and detection results
func PlotResults(result *types.DetectionResult, dataset *types.WeightDataSet, outputPath string) error {
	// Prepare time series data
	timestamps := make([]time.Time, len(dataset.Data))
	weight1 := make([]float64, len(dataset.Data))
	weight2 := make([]float64, len(dataset.Data))
	weight3 := make([]float64, len(dataset.Data))
	weight4 := make([]float64, len(dataset.Data))
	totalWeight := make([]float64, len(dataset.Data))

	for i, data := range dataset.Data {
		timestamps[i] = data.Timestamp
		weight1[i] = data.Weight1
		weight2[i] = data.Weight2
		weight3[i] = data.Weight3
		weight4[i] = data.Weight4
		totalWeight[i] = data.TotalWeight()
	}

	// Create chart
	graph := chart.Chart{
		Title: fmt.Sprintf("Weight Sensor Data - %s", result.Filename),
		TitleStyle: chart.Style{
			FontSize: 14,
		},
		Width:  1400,
		Height: 700,
		Background: chart.Style{
			Padding: chart.Box{
				Top:    40,
				Left:   40,
				Right:  40,
				Bottom: 40,
			},
		},
		XAxis: chart.XAxis{
			Name: "Time",
			Style: chart.Style{
				TextRotationDegrees: 45.0,
			},
			ValueFormatter: chart.TimeValueFormatterWithFormat("15:04:05"),
			GridMajorStyle: chart.Style{
				StrokeColor: drawing.Color{R: 200, G: 200, B: 200, A: 255},
				StrokeWidth: 1,
			},
			GridMinorStyle: chart.Style{
				StrokeColor: drawing.Color{R: 230, G: 230, B: 230, A: 255},
				StrokeWidth: 0.5,
			},
		},
		YAxis: chart.YAxis{
			Name: "Weight (g)",
			GridMajorStyle: chart.Style{
				StrokeColor: drawing.Color{R: 200, G: 200, B: 200, A: 255},
				StrokeWidth: 1,
			},
			GridMinorStyle: chart.Style{
				StrokeColor: drawing.Color{R: 230, G: 230, B: 230, A: 255},
				StrokeWidth: 0.5,
			},
		},
	}

	// Define colors for each channel
	colors := []drawing.Color{
		drawing.Color{R: 128, G: 0, B: 128, A: 255}, // Purple for Weight 1
		drawing.ColorGreen,                          // Green for Weight 2
		drawing.ColorBlue,                           // Blue for Weight 3
		drawing.Color{R: 255, G: 165, B: 0, A: 255}, // Orange for Weight 4
		drawing.ColorBlack,                          // Black for Total Weight
	}

	// Add weight data series
	series := []chart.Series{
		chart.TimeSeries{
			Name:    "Weight 1",
			XValues: timestamps,
			YValues: weight1,
			Style: chart.Style{
				StrokeColor: colors[0],
				StrokeWidth: 2, // Thicker weight lines
			},
		},
		chart.TimeSeries{
			Name:    "Weight 2",
			XValues: timestamps,
			YValues: weight2,
			Style: chart.Style{
				StrokeColor: colors[1],
				StrokeWidth: 2, // Thicker weight lines
			},
		},
		chart.TimeSeries{
			Name:    "Weight 3",
			XValues: timestamps,
			YValues: weight3,
			Style: chart.Style{
				StrokeColor: colors[2],
				StrokeWidth: 2, // Thicker weight lines
			},
		},
		chart.TimeSeries{
			Name:    "Weight 4",
			XValues: timestamps,
			YValues: weight4,
			Style: chart.Style{
				StrokeColor: colors[3],
				StrokeWidth: 2, // Thicker weight lines
			},
		},
		chart.TimeSeries{
			Name:    "Total Weight",
			XValues: timestamps,
			YValues: totalWeight,
			Style: chart.Style{
				StrokeColor: colors[4],
				StrokeWidth: 3, // Total weight slightly thicker
			},
		},
	}

	// Add vertical lines for sinusoidal detections (dashed lines)
	// First, add invisible legend entries for each channel that has detections
	minY, _ := findYRange([][]float64{weight1, weight2, weight3, weight4, totalWeight})
	for channel, detections := range result.SinusoidalDetections {
		if len(detections) > 0 {
			// Add a single invisible point for legend entry (within data range)
			series = append(series, chart.TimeSeries{
				Name:    fmt.Sprintf("Ch%d Detection", channel+1),
				XValues: []time.Time{timestamps[0], timestamps[0]}, // Two identical points
				YValues: []float64{minY, minY},                     // At the bottom of data range
				Style: chart.Style{
					StrokeColor: colors[channel],
					StrokeWidth: 0, // Invisible line (no width)
				},
			})
		}
	}

	// Then add all detection lines without names
	for channel, detections := range result.SinusoidalDetections {
		if len(detections) > 0 {
			for _, detection := range detections {
				dashSeries := createDashedVerticalLine(detection.Timestamp, timestamps,
					[][]float64{weight1, weight2, weight3, weight4, totalWeight},
					colors[channel], "") // No name to avoid duplicate legend entries
				// Add all dash segments to the series
				for _, dashSegment := range dashSeries {
					series = append(series, dashSegment)
				}
			}
		}
	}

	// Add vertical lines for vacuum events
	if len(result.VacuumEvents) > 0 {
		// First, add invisible legend entry for vacuum events
		series = append(series, chart.TimeSeries{
			Name:    "Vacuum Event",
			XValues: []time.Time{timestamps[0], timestamps[0]}, // Two identical points
			YValues: []float64{minY, minY},                     // At the bottom of data range
			Style: chart.Style{
				StrokeColor: drawing.ColorRed,
				StrokeWidth: 0, // Invisible line (no width)
			},
		})

		// Then add all vacuum lines without names
		for _, event := range result.VacuumEvents {
			vacuumLine := createVerticalLine(event.Timestamp, timestamps,
				[][]float64{weight1, weight2, weight3, weight4, totalWeight},
				drawing.ColorRed, "") // No name to avoid duplicate legend entries
			// Make vacuum lines thicker and more prominent
			vacuumLine.Style.StrokeWidth = 3
			series = append(series, vacuumLine)
		}
	}

	graph.Series = series

	// Enable legend
	graph.Elements = []chart.Renderable{
		chart.LegendThin(&graph),
	}

	// Save the chart
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	err = graph.Render(chart.PNG, file)
	if err != nil {
		return fmt.Errorf("failed to render chart: %w", err)
	}

	fmt.Printf("Saved figure as PNG to: %s\n", outputPath)
	return nil
}

// findYRange finds the minimum and maximum Y values across multiple series
func findYRange(series [][]float64) (float64, float64) {
	if len(series) == 0 {
		return 0, 0
	}

	minY := series[0][0]
	maxY := series[0][0]

	for _, s := range series {
		for _, val := range s {
			if val < minY {
				minY = val
			}
			if val > maxY {
				maxY = val
			}
		}
	}

	return minY, maxY
}

// SaveResultsWithVisualization saves both CSV and visualization for detection results
func SaveResultsWithVisualization(result *types.DetectionResult, dataset *types.WeightDataSet, inputFilename string) error {
	// Create output directory
	dir, basename := filepath.Split(inputFilename)
	name := basename[:len(basename)-len(filepath.Ext(basename))]
	outdir := filepath.Join(dir, name)

	err := os.MkdirAll(outdir, 0755)
	if err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Create parameter string for filename
	params := result.Parameters
	paramStr := fmt.Sprintf("win_size_sec%.1f_thr%.2f_codet%.2f",
		params.WindowSizeSec, params.PowerRatioThreshold, params.CoDetectionWindowSec)

	// Replace dots with underscores for filename compatibility
	paramStr = replaceChars(paramStr, ".", "")
	paramStr = replaceChars(paramStr, "=", "_")

	// Save visualization
	pngFilename := fmt.Sprintf("%s_graph_go.png", paramStr)
	pngPath := filepath.Join(outdir, pngFilename)

	err = PlotResults(result, dataset, pngPath)
	if err != nil {
		return fmt.Errorf("failed to save visualization: %w", err)
	}

	// Save HTML report
	htmlFilename := fmt.Sprintf("%s_report_go.html", paramStr)
	htmlPath := filepath.Join(outdir, htmlFilename)

	err = CreateSimpleHTMLReport(result, dataset, htmlPath)
	if err != nil {
		return fmt.Errorf("failed to save HTML report: %w", err)
	}

	return nil
}

// replaceChars replaces all occurrences of old with new in string s
func replaceChars(s, old, new string) string {
	result := ""
	for i := 0; i < len(s); i++ {
		if i <= len(s)-len(old) && s[i:i+len(old)] == old {
			result += new
			i += len(old) - 1
		} else {
			result += string(s[i])
		}
	}
	return result
}

// createVerticalLine creates a vertical line at the specified timestamp
func createVerticalLine(timestamp time.Time, timestamps []time.Time,
	allSeries [][]float64, color drawing.Color, name string) chart.TimeSeries {

	// Find the Y range for the vertical line
	minY, maxY := findYRange(allSeries)

	// Create two points for the vertical line (bottom and top)
	xValues := []time.Time{timestamp, timestamp}
	yValues := []float64{minY, maxY}

	return chart.TimeSeries{
		Name:    name,
		XValues: xValues,
		YValues: yValues,
		Style: chart.Style{
			StrokeColor: color,
			StrokeWidth: 2,
		},
	}
}

// createDashedVerticalLine creates alternating line segments to simulate a true dashed line
func createDashedVerticalLine(timestamp time.Time, timestamps []time.Time,
	allSeries [][]float64, color drawing.Color, name string) []chart.TimeSeries {

	// Find the Y range for the vertical line
	minY, maxY := findYRange(allSeries)

	var dashSeries []chart.TimeSeries

	// Create proper dashed effect with alternating line segments and gaps
	totalHeight := maxY - minY
	dashLength := totalHeight / 16 // Length of each dash
	gapLength := totalHeight / 16  // Length of each gap
	segmentLength := dashLength + gapLength

	// Calculate number of complete dash-gap pairs that fit
	numSegments := int(totalHeight / segmentLength)

	for i := 0; i < numSegments; i++ {
		// Calculate start and end of this dash (skip the gap)
		yStart := minY + float64(i)*segmentLength
		yEnd := yStart + dashLength

		// Ensure we don't exceed the total height
		if yEnd > maxY {
			yEnd = maxY
		}

		// Create each dash as a separate line segment
		dashSeries = append(dashSeries, chart.TimeSeries{
			Name:    name, // Use the name as passed (will be empty for actual lines)
			XValues: []time.Time{timestamp, timestamp},
			YValues: []float64{yStart, yEnd},
			Style: chart.Style{
				StrokeColor: color,
				StrokeWidth: 1, // Thinner dashed lines
			},
		})
	}

	return dashSeries
}
