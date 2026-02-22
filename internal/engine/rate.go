package engine

import (
	"context"
	"sync"
	"golang.org/x/time/rate"
)

type RateController struct {
	limiter *rate.Limiter
	mu      sync.Mutex
}

func NewRateController(rps int) *RateController {
	return &RateController{
		limiter: rate.NewLimiter(rate.Limit(rps), rps),
	}
}

func (rc *RateController) Wait(ctx context.Context) error {
	return rc.limiter.Wait(ctx)
}

func (rc *RateController) AdjustRate(success bool) {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	
	curr := float64(rc.limiter.Limit())
	if !success {
		rc.limiter.SetLimit(rate.Limit(curr * 0.8))
	} else {
		rc.limiter.SetLimit(rate.Limit(curr * 1.05))
	}
}