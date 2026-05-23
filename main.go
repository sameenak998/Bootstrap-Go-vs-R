package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"time"
)

// StudyResult holds the results from one iteration
type StudyResult struct {
	n          int
	sampleMean float64
	bootMean   float64
	bootMedian float64
}

// BootstrapSample holds bootstrap sample statistics
type BootstrapSample struct {
	bootMean   float64
	bootMedian float64
}

func main() {
	startTime := time.Now()

	// Study parameters - matching R script
	B := 100 // number of bootstrap samples
	popMean := 100.0
	popSD := 10.0
	studySampleSizes := []int{25, 100, 225, 400}
	iterations := 100

	fmt.Printf("\nRunning study with %d bootstrap samples\n", B)
	fmt.Println("\nStudy conditions:")
	fmt.Printf("  Population mean: %v SD: %v\n", popMean, popSD)

	// Set random seed for reproducibility (matching R's set.seed(9999))
	rand.Seed(9999)

	var studyResults []StudyResult

	// Main study loop
	for iteration := 0; iteration < iterations; iteration++ {
		for _, n := range studySampleSizes {
			// Generate sample from normal distribution
			thisSample := generateNormalSample(n, popMean, popSD)
			thisSampleMean := mean(thisSample)

			// Perform bootstrap sampling
			bootstrapResults := make([]BootstrapSample, 0, B)
			for b := 0; b < B; b++ {
				thisBootstrapSample := bootstrapSample(thisSample, n)
				thisBootstrapMean := mean(thisBootstrapSample)
				thisBootstrapMedian := median(thisBootstrapSample)

				bootstrapResults = append(bootstrapResults, BootstrapSample{
					bootMean:   thisBootstrapMean,
					bootMedian: thisBootstrapMedian,
				})
			}

			// Calculate bootstrap statistics
			bootMeanValues := make([]float64, len(bootstrapResults))
			bootMedianValues := make([]float64, len(bootstrapResults))
			for i, br := range bootstrapResults {
				bootMeanValues[i] = br.bootMean
				bootMedianValues[i] = br.bootMedian
			}

			bootMean := mean(bootMeanValues)
			bootMedian := mean(bootMedianValues)

			result := StudyResult{
				n:          n,
				sampleMean: thisSampleMean,
				bootMean:   bootMean,
				bootMedian: bootMedian,
			}

			studyResults = append(studyResults, result)
		}
	}

	// Analyze and report results
	fmt.Printf("\nEstimated standard errors using %d bootstrap samples\n", B)
	for _, n := range studySampleSizes {
		var nStudyResults []float64
		var bootMeanResults []float64
		var bootMedianResults []float64

		for _, result := range studyResults {
			if result.n == n {
				nStudyResults = append(nStudyResults, result.sampleMean)
				bootMeanResults = append(bootMeanResults, result.bootMean)
				bootMedianResults = append(bootMedianResults, result.bootMedian)
			}
		}

		// Theoretical SE from CLT
		theoreticalSE := popSD / math.Sqrt(float64(n))

		// Sample-based SE for mean
		sampleMeanSE := standardDeviation(nStudyResults)

		// Bootstrap SE for mean
		bootMeanSE := standardDeviation(bootMeanResults)

		// Bootstrap SE for median
		bootMedianSE := standardDeviation(bootMedianResults)

		fmt.Printf("\nSamples of size n = %d\n", n)
		fmt.Printf("  SE Mean from Central Limit Theorem: %.2f\n", theoreticalSE)
		fmt.Printf("  SE Mean from Samples: %.2f\n", sampleMeanSE)
		fmt.Printf("  SE Mean from Bootstrap Samples: %.2f\n", bootMeanSE)
		fmt.Printf("  SE Median from Bootstrap Samples: %.2f\n", bootMedianSE)
	}

	elapsedTime := time.Since(startTime)
	fmt.Printf("\n----- Run Complete -----\n")
	fmt.Printf("Total execution time: %v\n", elapsedTime)
}

// generateNormalSample generates a sample from normal distribution
func generateNormalSample(n int, mean, sd float64) []float64 {
	sample := make([]float64, n)
	for i := 0; i < n; i++ {
		sample[i] = rand.NormFloat64()*sd + mean
	}
	return sample
}

// bootstrapSample performs bootstrap sampling with replacement
func bootstrapSample(sample []float64, n int) []float64 {
	bootstrapped := make([]float64, n)
	for i := 0; i < n; i++ {
		bootstrapped[i] = sample[rand.Intn(len(sample))]
	}
	return bootstrapped
}

// mean calculates the arithmetic mean
func mean(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range data {
		sum += v
	}
	return sum / float64(len(data))
}

// median calculates the median
func median(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}

	// Make a copy to avoid modifying the original
	sorted := make([]float64, len(data))
	copy(sorted, data)
	sort.Float64s(sorted)

	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2.0
}

// standardDeviation calculates the sample standard deviation
func standardDeviation(data []float64) float64 {
	if len(data) <= 1 {
		return 0
	}
	m := mean(data)
	sumSquaredDiff := 0.0
	for _, v := range data {
		diff := v - m
		sumSquaredDiff += diff * diff
	}
	return math.Sqrt(sumSquaredDiff / float64(len(data)-1))
}
