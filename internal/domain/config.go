package domain

type Config struct {
	Width            int              `yaml:"width"`
	Height           int              `yaml:"height"`
	SymmetricalParts int              `yaml:"num_symmetrical_parts"`
	Iterations       int              `yaml:"num_iterations"`
	Threads          int              `yaml:"num_threads"`
	Transformations  []Transformation `yaml:"transformations"`
}

func (config *Config) AddTransformators(numbers ...int) {
	for _, number := range numbers {
		config.Transformations = append(config.Transformations, Transformations[number])
	}
}
