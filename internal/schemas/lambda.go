package schemas

type LambdaInput struct {
	Region       string  `json:"region"`
	Invocations  int64   `json:"invocations"`
	DurationMs   float64 `json:"durationMs"`
	MemoryMB     int     `json:"memoryMb"`
	Architecture string  `json:"architecture"`
}
