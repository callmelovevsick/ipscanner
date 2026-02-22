package models

import "time"

type ScanResult struct {
	IP        string            `json:"ip"`
	Country   string            `json:"country"`
	ASN       uint              `json:"asn"`
	ISP       string            `json:"isp"`
	Ports     []int             `json:"ports"`
	Services  map[int]string    `json:"services"`
	Timestamp time.Time         `json:"timestamp"`
}

type ScanOptions struct {
	Targets    []string
	Ports      []int
	External   bool
	Country    string
	GroupBy    string
	Stealth    bool
	RateLimit  int
	Timeout    time.Duration
	ExportPath string
}
