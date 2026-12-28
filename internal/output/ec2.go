package output

import (
	"encoding/json"

	"github.com/TechAbraao/cost-engine/internal/schemas"
)

type EC2Configuration struct {
	InstanceType    string  `json:"instanceType"`
	Hours           float64 `json:"hours"`
	Region          string  `json:"region"`
	OperatingSystem string  `json:"operatingSystem"`
	Tenancy         string  `json:"tenancy"`
}

func FormatEC2Configuration(input schemas.EC2Input) ([]byte, error) {
	return json.MarshalIndent(ec2Configuration(input), "", "  ")
}

func ec2Configuration(input schemas.EC2Input) EC2Configuration {
	return EC2Configuration{
		InstanceType:    input.InstanceType,
		Hours:           input.Hours,
		Region:          input.Region,
		OperatingSystem: input.OperatingSystem,
		Tenancy:         input.Tenancy,
	}
}
