package asn

import (
	"github.com/callmelovevsick/ipscanner/internal/models"
)

const (
	Viettel = "Viettel"
	VNPT    = "VNPT"
	FPT     = "FPT Telecom"
	CMC     = "CMC Telecom"
)

var vnASNMap = map[uint]string{
	7552:  Viettel,
	45899: VNPT,
	18403: FPT,
	24086: CMC,
}

func EnrichISP(result *models.ScanResult) {
	if name, ok := vnASNMap[result.ASN]; ok {
		result.ISP = name
	} else {
		result.ISP = "Unknown ISP"
	}
}