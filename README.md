# API Rate Limiter 效能比較專案

這個專案包含兩個 Go Fiber 應用程式，用於測試和比較三種不同 rate limiter 實作的效果。

## 專案結構

```
api-limiter-compare/
├── receiver/          # 接收端專案
│   ├── main.go
│   ├── go.mod
│   └── stats/
│       └── tracker.go # 統計追蹤器
├── sender/
│   └── go-fiber/      # Go Fiber 發送端專案
│       ├── main.go
│       ├── go.mod
│       └── limiters/
│           ├── basic.go   # golang.org/x/time/rate
│           ├── juju.go    # github.com/juju/ratelimit
│           └── uber.go    # go.uber.org/ratelimit
└── README.md
```

## 功能說明

### 接收端 (Receiver)

- **端點**: `GET /receive`
- **Port**: 3000
- **功能**:
  - 即時在 console 顯示接收到的每個請求
  - 追蹤統計資訊（總請求數、開始/結束時間、平均速率等）
  - 偵測 5 秒內沒有新請求後，自動產生 JSON 統計檔案
  - 統計檔案格式: `stats_YYYYMMDD_HHMMSS.json`

### 發送端 (Sender)

- **Port**: 4000
- **測試設定**: 20 req/s (100 次/5 秒)，執行 10 秒
- **三個測試端點**:

#### 1. `/test/basic` - 基本庫 Limiter

使用 `golang.org/x/time/rate` 實作

#### 2. `/test/juju` - Juju Ratelimit

使用 `github.com/juju/ratelimit` 實作

#### 3. `/test/uber` - Uber Ratelimit

使用 `go.uber.org/ratelimit` 實作

## 安裝與執行

### 前置需求

- Go 1.21 或更高版本

### 安裝依賴

#### 接收端

```bash
cd receiver
go mod download
```

#### 發送端

```bash
cd sender/go-fiber
go mod download
```

### 啟動服務

#### 1. 啟動接收端

在第一個終端視窗執行：

```bash
cd receiver
go run main.go
```

你應該會看到：

```
🚀 接收端伺服器啟動於 http://localhost:3000
📊 等待接收請求...
```

#### 2. 啟動發送端

在第二個終端視窗執行：

```bash
cd sender/go-fiber
go run main.go
```

你應該會看到：

```
🚀 發送端伺服器啟動於 http://localhost:4000
📝 可用端點:
   - GET /test/basic  (基本庫 Limiter)
   - GET /test/juju   (Juju Ratelimit)
   - GET /test/uber   (Uber Ratelimit)
```

## 執行測試

在第三個終端視窗，執行以下命令來測試不同的 limiter：

### 測試基本庫 Limiter

```bash
curl http://localhost:4000/test/basic
```

### 測試 Juju Ratelimit

```bash
curl http://localhost:4000/test/juju
```

### 測試 Uber Ratelimit

```bash
curl http://localhost:4000/test/uber
```

## 輸出結果

### 接收端 Console 輸出範例

```
✅ 開始接收請求 [14:30:00.123]
📨 請求 #1 - 14:30:00.123
📨 請求 #2 - 14:30:00.173
📨 請求 #3 - 14:30:00.223
...
============================================================
📊 統計報告
============================================================
總請求數: 200
開始時間: 14:30:00.123
結束時間: 14:30:10.123
持續時間: 10.00 秒
平均速率: 20.00 req/s
✅ 統計資料已儲存至: stats_20251118_143010.json
============================================================
```

### 發送端 Response 範例

```json
{
  "limiter_type": "golang.org/x/time/rate",
  "total_requests": 200,
  "success_count": 200,
  "failure_count": 0,
  "duration_seconds": 10.05,
  "target_rate": "20 req/s",
  "actual_rate": 19.9
}
```

### JSON 統計檔案範例 (receiver 目錄下)

```json
{
  "total_requests": 200,
  "start_time": "2025-11-18T14:30:00.123456Z",
  "end_time": "2025-11-18T14:30:10.123456Z",
  "duration_seconds": 10.0,
  "average_rate": 20.0,
  "requests_per_second": {
    "0-1s": 20,
    "1-2s": 20,
    "2-3s": 20,
    "3-4s": 20,
    "4-5s": 20,
    "5-6s": 20,
    "6-7s": 20,
    "7-8s": 20,
    "8-9s": 20,
    "9-10s": 20
  }
}
```

## Rate Limiter 比較

| Limiter | 套件                        | 特點                             |
| ------- | --------------------------- | -------------------------------- |
| Basic   | `golang.org/x/time/rate`    | Go 官方擴展庫，Token Bucket 算法 |
| Juju    | `github.com/juju/ratelimit` | 簡單易用的 Token Bucket 實作     |
| Uber    | `go.uber.org/ratelimit`     | Uber 開發的 Leaky Bucket 算法    |

## 測試建議

1. 先執行一次測試以確保兩個服務都正常運作
2. 依序測試三種不同的 limiter
3. 比較各個 limiter 產生的統計檔案
4. 觀察實際速率與目標速率的差異
5. 分析每秒請求分布的均勻程度

## 注意事項

- 確保 port 3000 和 4000 未被其他程式佔用
- 每次測試完成後，接收端會在 5 秒後自動產生統計檔案
- 統計檔案會儲存在 receiver 目錄下
- 可以連續執行多個測試，每次都會產生新的統計檔案

## 依賴套件

### Receiver

- `github.com/gofiber/fiber/v2` - Web 框架

### Sender

- `github.com/gofiber/fiber/v2` - Web 框架
- `golang.org/x/time/rate` - Go 官方 rate limiter
- `github.com/juju/ratelimit` - Juju rate limiter
- `go.uber.org/ratelimit` - Uber rate limiter

## 授權

本專案僅供測試與學習使用。
