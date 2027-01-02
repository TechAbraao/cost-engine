package schemas

type GlueInput struct {
	Region                 string  `json:"region"`
	WorkerType             string  `json:"workerType"`
	NumberOfWorkers        int     `json:"numberOfWorkers"`
	Runs                   int64   `json:"runs"`
	AverageDurationMinutes float64 `json:"averageDurationMinutes"`
}
