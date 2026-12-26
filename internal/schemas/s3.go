package schemas

type S3Input struct {
	Region string
	StorageClass string
	PutRequests int
	GetRequests int
}
