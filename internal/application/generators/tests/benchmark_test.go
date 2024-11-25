package generator_test

import (
	generator "flame/internal/application/generators"
	domain "flame/internal/domain"
	"testing"
)

func createConfig(iterations, threads int) domain.Config {
	config := domain.Config{
		Width:            1920,
		Height:           1080,
		Iterations:       iterations,
		Threads:          threads,
		SymmetricalParts: 6,
	}
	config.AddTransformators(6)

	return config
}

func BenchmarkGenerators(b *testing.B) {
	testCases := []struct {
		name       string
		iterations int
		threads    int
	}{
		{"1000it", 1000, 100},
		{"10000it", 10000, 1000},
		{"100000it", 100000, 10000},
		{"1000000it", 1000000, 100000},
	}

	for _, tc := range testCases {
		config := createConfig(tc.iterations, tc.threads)

		b.Run("SingleThreaded_"+tc.name, func(b *testing.B) {
			gen := generator.NewSingleThreadedGenerator()

			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				gen.Generate(config)
			}
		})

		b.Run("MultiThreaded_"+tc.name, func(b *testing.B) {
			gen := generator.NewMultiThreadedGenerator()

			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				gen.Generate(config)
			}
		})
	}
}
