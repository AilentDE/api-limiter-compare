package limiters

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"go.uber.org/ratelimit"
)

// TestUberLimiter 使用 go.uber.org/ratelimit 測試
func TestUberLimiter(receiverURL string) TestResult {
	// 設定: 20 req/s (100次/5秒)
	limiter := ratelimit.New(20)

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
				// Take() 會阻塞直到可以發送下一個請求
				limiter.Take()

				// 檢查 context 是否已取消
				if ctx.Err() != nil {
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
		LimiterType:   "go.uber.org/ratelimit",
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
