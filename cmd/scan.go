package cmd

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/callmelovevsick/ipscanner/internal/asn"
	"github.com/callmelovevsick/ipscanner/internal/models"
	"github.com/callmelovevsick/ipscanner/internal/scanner"
	"github.com/spf13/cobra"
)

var scanCmd = &cobra.Command{
	Use:   "scan [target]",
	Short: "Scan a single IP or CIDR range",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		target := args[0]
		
		opts := models.ScanOptions{
			Ports:     []int{80, 443, 22, 21, 3389, 8080}, 
			RateLimit: 500,
			Timeout:   time.Second * 2,
		}

		s := scanner.New(opts)
		ips, _ := parseTarget(target)

		fmt.Printf("Starting scan on %d targets...\n", len(ips))

		for _, ip := range ips {
			res, _ := s.ScanIP(context.Background(), ip)
			if res != nil {
				asn.EnrichISP(res)
				printResult(res)
			}
		}
	},
}

func parseTarget(target string) ([]string, error) {
	ip, ipnet, err := net.ParseCIDR(target)
	if err != nil {
		return []string{target}, nil
	}

	var ips []string
	for ip := ip.Mask(ipnet.Mask); ipnet.Contains(ip); inc(ip) {
		ips = append(ips, ip.String())
	}
	return ips[1 : len(ips)-1], nil
}

func inc(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

func printResult(r *models.ScanResult) {
	fmt.Printf("[+] %s\n", r.IP)
	fmt.Printf("    ISP     : %s\n", r.ISP)
	fmt.Printf("    Ports   : %v\n", r.Ports)
	fmt.Println("-----------------------")
}