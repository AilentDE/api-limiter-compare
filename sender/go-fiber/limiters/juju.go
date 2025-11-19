package limiters

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/juju/ratelimit"
)

// TestJujuLimiter 使用 github.com/juju/ratelimit 測試
func TestJujuLimiter(receiverURL string) TestResult {
	// 設定: 20 req/s (100次/5秒)
	// fillRate = 20 tokens/s, capacity = 1 (限制 burst)
	bucket := ratelimit.NewBucketWithRate(20, 1)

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
				// 等待 token 可用
				waitDuration := bucket.Take(1)
				if waitDuration > 0 {
					time.Sleep(waitDuration)
				}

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
		LimiterType:   "github.com/juju/ratelimit",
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
