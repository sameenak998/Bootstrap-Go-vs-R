package main

import (
	"math"
	"math/rand"
	"testing"
)

// BenchmarkBootstrapSimulation benchmarks the entire simulation
func BenchmarkBootstrapSimulation(b *testing.B) {
	for i := 0; i < b.N; i++ {
		runBootstrapSimulation()
	}
}

// BenchmarkBootstrapSampling benchmarks just the bootstrap sampling
func BenchmarkBootstrapSampling(b *testing.B) {
	rand.Seed(9999)
	sample := generateNormalSample(100, 100, 10)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bootstrapSample(sample, 100)
	}
}

// BenchmarkMedianCalculation benchmarks median calculation
func BenchmarkMedianCalculation(b *testing.B) {
	rand.Seed(9999)
	data := generateNormalSample(1000, 100, 10)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = median(data)
	}
}

// TestMedianCalculation validates median calculation
func TestMedianCalculation(t *testing.T) {
	tests := []struct {
		data     []float64
		expected float64
	}{
		{[]float64{1, 2, 3}, 2.0},
		{[]float64{1, 2, 3, 4}, 2.5},
		{[]float64{5}, 5.0},
		{[]float64{3, 1, 4, 1, 5, 9, 2, 6}, 3.5},
	}

	for _, test := range tests {
		result := median(test.data)
		if math.Abs(result-test.expected) > 1e-9 {
			t.Errorf("median(%v) = %v, want %v", test.data, result, test.expected)
		}
	}
}

// TestMeanCalculation validates mean calculation
func TestMeanCalculation(t *testing.T) {
	tests := []struct {
		data     []float64
		expected float64
	}{
		{[]float64{1, 2, 3}, 2.0},
		{[]float64{1, 1, 1, 1}, 1.0},
		{[]float64{10}, 10.0},
		{[]float64{0, 10}, 5.0},
	}

	for _, test := range tests {
		result := mean(test.data)
		if math.Abs(result-test.expected) > 1e-9 {
			t.Errorf("mean(%v) = %v, want %v", test.data, result, test.expected)
		}
	}
}

// TestBootstrapSampleLength validates bootstrap sample has correct length
func TestBootstrapSampleLength(t *testing.T) {
	rand.Seed(9999)
	sample := generateNormalSample(100, 100, 10)
	bootstrapped := bootstrapSample(sample, 100)

	if len(bootstrapped) != 100 {
		t.Errorf("bootstrapSample returned length %d, want 100", len(bootstrapped))
	}
}

// Helper function to run the bootstrap simulation
func runBootstrapSimulation() {
	B := 100
	popMean := 100.0
	popSD := 10.0
	studySampleSizes := []int{25, 100, 225, 400}
	iterations := 100

	rand.Seed(9999)

	var studyResults []StudyResult

	for iteration := 0; iteration < iterations; iteration++ {
		for _, n := range studySampleSizes {
			thisSample := generateNormalSample(n, popMean, popSD)
			thisSampleMean := mean(thisSample)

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

	_ = studyResults // avoid unused variable warning
}
