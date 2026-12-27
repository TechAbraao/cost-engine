package schemas

type S3Input struct {
	Region       string `json:"region"`
	StorageClass string `json:"storageClass"`
	PutRequests  int    `json:"putRequests"`
	GetRequests  int    `json:"getRequests"`
}
