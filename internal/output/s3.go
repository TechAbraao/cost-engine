package output

import (
	"encoding/json"

	"github.com/TechAbraao/cost-engine/internal/schemas"
)

type S3Configuration struct {
	Region       string `json:"region"`
	StorageClass string `json:"storageClass"`
	PutRequests  int    `json:"putRequests"`
	GetRequests  int    `json:"getRequests"`
}

func FormatS3Configuration(input schemas.S3Input) ([]byte, error) {
	return json.MarshalIndent(s3Configuration(input), "", "  ")
}

func s3Configuration(input schemas.S3Input) S3Configuration {
	return S3Configuration{
		Region:       input.Region,
		StorageClass: input.StorageClass,
		PutRequests:  input.PutRequests,
		GetRequests:  input.GetRequests,
	}
}
