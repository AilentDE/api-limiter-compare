package limiters

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// TestResult 測試結果結構
type TestResult struct {
	LimiterType    string  `json:"limiter_type"`
	TotalRequests  int     `json:"total_requests"`
	SuccessCount   int     `json:"success_count"`
	FailureCount   int     `json:"failure_count"`
	DurationSec    float64 `json:"duration_seconds"`
	TargetRate     string  `json:"target_rate"`
	ActualRate     float64 `json:"actual_rate"`
}

// TestBasicLimiter 使用 golang.org/x/time/rate 測試
func TestBasicLimiter(receiverURL string) TestResult {
	// 設定: 20 req/s (100次/5秒)
	limiter := rate.NewLimiter(rate.Limit(20), 1)
	
	var wg sync.WaitGroup
	var mu sync.Mutex
	successCount := 0
	failureCount := 0
	totalRequests := 0

	startTime := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Println("⏱️  開始發送請求 (目標: 20 req/s, 持續 10 秒)...")

	// 啟動請求發送器
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				// 等待 limiter 允許
				err := limiter.Wait(ctx)
				if err != nil {
					return
				}

				wg.Add(1)
				totalRequests++
				reqNum := totalRequests

				go func(num int) {
					defer wg.Done()
					
					resp, err := http.Get(receiverURL)
					mu.Lock()
					if err != nil {
						failureCount++
						fmt.Printf("❌ 請求 #%d 失敗: %v\n", num, err)
					} else {
						successCount++
						resp.Body.Close()
						if num%50 == 0 {
							fmt.Printf("✅ 已發送 %d 個請求...\n", num)
						}
					}
					mu.Unlock()
				}(reqNum)
			}
		}
	}()

	// 等待 10 秒
	<-ctx.Done()
	wg.Wait()

	duration := time.Since(startTime).Seconds()
	actualRate := float64(successCount) / duration

	result := TestResult{
		LimiterType:   "golang.org/x/time/rate",
		TotalRequests: totalRequests,
		SuccessCount:  successCount,
		FailureCount:  failureCount,
		DurationSec:   duration,
		TargetRate:    "20 req/s",
		ActualRate:    actualRate,
	}

	fmt.Printf("\n✅ 測試完成!\n")
	fmt.Printf("   總請求數: %d\n", result.TotalRequests)
	fmt.Printf("   成功: %d, 失敗: %d\n", result.SuccessCount, result.FailureCount)
	fmt.Printf("   實際速率: %.2f req/s\n\n", result.ActualRate)

	return result
}

