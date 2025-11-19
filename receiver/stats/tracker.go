package stats

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// Stats 統計資料結構
type Stats struct {
	TotalRequests      int                `json:"total_requests"`
	StartTime          string             `json:"start_time"`
	EndTime            string             `json:"end_time"`
	DurationSeconds    float64            `json:"duration_seconds"`
	AverageRate        float64            `json:"average_rate"`
	RequestsPerSecond  map[string]int     `json:"requests_per_second"`
}

// Tracker 請求追蹤器
type Tracker struct {
	mu                sync.Mutex
	requestCount      int
	startTime         time.Time
	lastRequestTime   time.Time
	requestTimestamps []time.Time
	hasStarted        bool
	stopTimer         *time.Timer
}

// NewTracker 建立新的追蹤器
func NewTracker() *Tracker {
	return &Tracker{
		requestTimestamps: make([]time.Time, 0),
	}
}

// RecordRequest 記錄一個請求
func (t *Tracker) RecordRequest() {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()
	t.requestCount++
	t.lastRequestTime = now
	t.requestTimestamps = append(t.requestTimestamps, now)

	// 如果是第一個請求，記錄開始時間
	if !t.hasStarted {
		t.hasStarted = true
		t.startTime = now
		fmt.Printf("\n✅ 開始接收請求 [%s]\n", now.Format("15:04:05.000"))
	}

	// 顯示請求資訊
	fmt.Printf("📨 請求 #%d - %s\n", t.requestCount, now.Format("15:04:05.000"))

	// 重置或建立停止計時器
	if t.stopTimer != nil {
		t.stopTimer.Stop()
	}
	t.stopTimer = time.AfterFunc(5*time.Second, func() {
		t.generateReport()
	})
}

// generateReport 產生並輸出統計報告
func (t *Tracker) generateReport() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.requestCount == 0 {
		return
	}

	endTime := t.lastRequestTime
	duration := endTime.Sub(t.startTime).Seconds()
	averageRate := 0.0
	if duration > 0 {
		averageRate = float64(t.requestCount) / duration
	}

	// 計算每秒請求分布
	requestsPerSecond := make(map[string]int)
	for _, ts := range t.requestTimestamps {
		elapsed := ts.Sub(t.startTime).Seconds()
		// 使用 floor 確保邊界處理正確：[0, 1), [1, 2), [2, 3), ...
		secondOffset := int(elapsed)
		key := fmt.Sprintf("%d-%ds", secondOffset, secondOffset+1)
		requestsPerSecond[key]++
	}

	stats := Stats{
		TotalRequests:     t.requestCount,
		StartTime:         t.startTime.Format(time.RFC3339Nano),
		EndTime:           endTime.Format(time.RFC3339Nano),
		DurationSeconds:   duration,
		AverageRate:       averageRate,
		RequestsPerSecond: requestsPerSecond,
	}

	// 產生檔案名稱
	filename := fmt.Sprintf("stats_%s.json", time.Now().Format("20060102_150405"))

	// 輸出 JSON 檔案
	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("❌ 無法建立統計檔案: %v\n", err)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(stats); err != nil {
		fmt.Printf("❌ 無法寫入統計檔案: %v\n", err)
		return
	}

	// Console 輸出摘要
	fmt.Printf("\n%s\n", strings.Repeat("=", 60))
	fmt.Printf("📊 統計報告\n")
	fmt.Printf("%s\n", strings.Repeat("=", 60))
	fmt.Printf("總請求數: %d\n", stats.TotalRequests)
	fmt.Printf("開始時間: %s\n", t.startTime.Format("15:04:05.000"))
	fmt.Printf("結束時間: %s\n", endTime.Format("15:04:05.000"))
	fmt.Printf("持續時間: %.2f 秒\n", stats.DurationSeconds)
	fmt.Printf("平均速率: %.2f req/s\n", stats.AverageRate)
	fmt.Printf("✅ 統計資料已儲存至: %s\n", filename)
	fmt.Printf("%s\n\n", strings.Repeat("=", 60))

	// 重置追蹤器以便下次測試
	t.requestCount = 0
	t.hasStarted = false
	t.requestTimestamps = make([]time.Time, 0)
	
	fmt.Println("📊 等待接收請求...")
}

