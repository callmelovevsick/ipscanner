package scanner

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/callmelovevsick/ipscanner/internal/engine"
	"github.com/callmelovevsick/ipscanner/internal/models"
)

type Scanner struct {
	Options models.ScanOptions
	Rate    *engine.RateController
}

func New(opts models.ScanOptions) *Scanner {
	return &Scanner{
		Options: opts,
		Rate:    engine.NewRateController(opts.RateLimit),
	}
}

func (s *Scanner) ScanIP(ctx context.Context, ip string) (*models.ScanResult, error) {
	if !s.isAlive(ip) {
		return nil, nil
	}

	result := &models.ScanResult{
		IP:        ip,
		Timestamp: time.Now(),
		Services:  make(map[int]string),
	}

	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, port := range s.Options.Ports {
		s.Rate.Wait(ctx)
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			address := fmt.Sprintf("%s:%d", ip, p)
			conn, err := net.DialTimeout("tcp", address, s.Options.Timeout)
			
			if err == nil {
				conn.Close()
				mu.Lock()
				result.Ports = append(result.Ports, p)
				mu.Unlock()
				s.Rate.AdjustRate(true)
			} else {
				s.Rate.AdjustRate(false)
			}
		}(port)
	}

	wg.Wait()
	if len(result.Ports) == 0 {
		return nil, nil
	}
	return result, nil
}

func (s *Scanner) isAlive(ip string) bool {
	d := net.Dialer{Timeout: s.Options.Timeout}
	conn, err := d.Dial("tcp", net.JoinHostPort(ip, "80"))
	if err == nil {
		conn.Close()
		return true
	}
	conn, err = d.Dial("tcp", net.JoinHostPort(ip, "443"))
	if err == nil {
		conn.Close()
		return true
	}
	return false
}