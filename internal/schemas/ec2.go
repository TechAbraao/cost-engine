package schemas

import "encoding/json"

type EC2Input struct {
	InstanceType            string
	Hours                   float64
	Region                  string
	OperatingSystem         string
	Tenancy                 string
	CurrentResourceSettings json.RawMessage
}

type CalculatorConfig struct {
	Service                 string          `json:"service"`
	Description             string          `json:"description"`
	Region                  string          `json:"region"`
	AnalysisPeriodHours     float64         `json:"analysisPeriodHours"`
	ResourceID              string          `json:"resourceId"`
	CurrentResourceSettings json.RawMessage `json:"currentResourceSettings"`
}

type EC2Terms struct {
	Product struct {
		SKU string `json:"sku"`
	} `json:"product"`
	Terms struct {
		OnDemand map[string]struct {
			PriceDimensions map[string]struct {
				Unit         string `json:"unit"`
				Description  string `json:"description"`
				PricePerUnit struct {
					USD string `json:"USD"`
				} `json:"pricePerUnit"`
			} `json:"priceDimensions"`
		} `json:"OnDemand"`
	} `json:"terms"`
}

// type EC2CurrentResourceSettings struct {
// 	InstanceType string `json:"instanceType"`
// 	OperatingSystem string `json:"operatingSystem"`
// }
