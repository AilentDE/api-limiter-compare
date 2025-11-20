# API Rate Limiter 效能比較專案

這個專案用於測試和比較不同程式語言與框架中的 rate limiter 實作效果，包含 Go Fiber、Node.js Fastify 和 Python FastAPI 三種實作。

## 專案結構

```
api-limiter-compare/
├── receiver/              # 接收端專案 (Go)
│   ├── main.go
│   ├── go.mod
│   └── stats/
│       └── tracker.go     # 統計追蹤器
├── sender/
│   ├── go-fiber/          # Go Fiber 發送端專案
│   │   ├── main.go
│   │   ├── go.mod
│   │   └── limiters/
│   │       ├── basic.go   # golang.org/x/time/rate
│   │       ├── juju.go    # github.com/juju/ratelimit
│   │       └── uber.go    # go.uber.org/ratelimit
│   ├── nodejs-fastify/    # Node.js Fastify 發送端專案
│   │   ├── package.json
│   │   ├── tsconfig.json
│   │   └── src/
│   │       ├── index.ts
│   │       ├── entities/
│   │       │   └── TestResult.ts
│   │       ├── limiters/
│   │       │   ├── bottleneck.ts
│   │       │   ├── rate-limiter-flexible.ts
│   │       │   └── limiter.ts
│   │       └── routes/
│   │           ├── bottleneck.ts
│   │           ├── rate-limiter-flexible.ts
│   │           └── limiter.ts
│   └── python-fastapi/    # Python FastAPI 發送端專案
│       ├── requirements.txt
│       ├── main.py
│       ├── schemas/
│       │   ├── __init__.py
│       │   └── test_result.py
│       ├── limiters/
│       │   ├── __init__.py
│       │   ├── pyrate_limiter.py
│       │   ├── ratelimit.py
│       │   └── limits_lib.py
│       └── routes/
│           ├── __init__.py
│           ├── pyrate_limiter.py
│           ├── ratelimit.py
│           └── limits_lib.py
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
- **測試設定**: 20 req/s，執行 10 秒
- **三種實作**:

#### Go Fiber 實作

測試三種 Go rate limiter：

1. `/test/basic` - 使用 `golang.org/x/time/rate` (Go 官方擴展庫)
2. `/test/juju` - 使用 `github.com/juju/ratelimit` (Token Bucket)
3. `/test/uber` - 使用 `go.uber.org/ratelimit` (Leaky Bucket)

#### Node.js Fastify 實作 (TypeScript)

測試三種 Node.js rate limiter：

1. `/test/bottleneck` - 使用 `bottleneck` (功能豐富的 rate limiter)
2. `/test/rate-limiter-flexible` - 使用 `rate-limiter-flexible` (靈活的解決方案)
3. `/test/limiter` - 使用 `limiter` (輕量級 token bucket)

#### Python FastAPI 實作

測試三種 Python rate limiter：

1. `/test/pyrate-limiter` - 使用 `pyrate-limiter` (功能完整的 rate limiter)
2. `/test/ratelimit` - 使用 `ratelimit` (簡單的裝飾器式 rate limiter)
3. `/test/limits` - 使用 `limits` (支援多種策略與儲存後端)

## 安裝與執行

### 前置需求

- Go 1.21 或更高版本
- Node.js 18 或更高版本 (如果要執行 Node.js 版本)
- Python 3.9 或更高版本 (如果要執行 Python 版本)

### 安裝依賴

#### 接收端

```bash
cd receiver
go mod download
```

#### 發送端 - Go Fiber

```bash
cd sender/go-fiber
go mod download
```

#### 發送端 - Node.js Fastify

```bash
cd sender/nodejs-fastify
npm install
```

#### 發送端 - Python FastAPI

```bash
cd sender/python-fastapi
pip install -r requirements.txt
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

選擇其中一個發送端執行（三者使用相同的 port 4000，不能同時運行）：

**選項 A：Go Fiber 發送端**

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

**選項 B：Node.js Fastify 發送端**

在第二個終端視窗執行：

```bash
cd sender/nodejs-fastify
npm run dev
```

你應該會看到：

```
🚀 發送端伺服器啟動於 http://localhost:4000
📝 可用端點:
   - GET /test/bottleneck              (Bottleneck)
   - GET /test/rate-limiter-flexible   (Rate Limiter Flexible)
   - GET /test/limiter                 (Limiter)
```

**選項 C：Python FastAPI 發送端**

在第二個終端視窗執行：

```bash
cd sender/python-fastapi
python main.py
```

你應該會看到：

```
🚀 發送端伺服器啟動於 http://localhost:4000
📝 可用端點:
   - GET /test/pyrate-limiter    (Pyrate Limiter)
   - GET /test/ratelimit         (Ratelimit)
   - GET /test/limits            (Limits Library)
```

## 執行測試

在第三個終端視窗，執行以下命令來測試不同的 limiter：

### Go Fiber 發送端測試

```bash
# 測試基本庫 Limiter
curl http://localhost:4000/test/basic

# 測試 Juju Ratelimit
curl http://localhost:4000/test/juju

# 測試 Uber Ratelimit
curl http://localhost:4000/test/uber
```

### Node.js Fastify 發送端測試

```bash
# 測試 Bottleneck
curl http://localhost:4000/test/bottleneck

# 測試 Rate Limiter Flexible
curl http://localhost:4000/test/rate-limiter-flexible

# 測試 Limiter
curl http://localhost:4000/test/limiter
```

### Python FastAPI 發送端測試

```bash
# 測試 Pyrate Limiter
curl http://localhost:4000/test/pyrate-limiter

# 測試 Ratelimit
curl http://localhost:4000/test/ratelimit

# 測試 Limits
curl http://localhost:4000/test/limits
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

### Go 實作

| Limiter | 套件                        | 特點                             |
| ------- | --------------------------- | -------------------------------- |
| Basic   | `golang.org/x/time/rate`    | Go 官方擴展庫，Token Bucket 算法 |
| Juju    | `github.com/juju/ratelimit` | 簡單易用的 Token Bucket 實作     |
| Uber    | `go.uber.org/ratelimit`     | Uber 開發的 Leaky Bucket 算法    |

### Node.js 實作

| Limiter               | 套件                    | 特點                                  |
| --------------------- | ----------------------- | ------------------------------------- |
| Bottleneck            | `bottleneck`            | 功能豐富，支援多種 rate limiting 模式 |
| Rate Limiter Flexible | `rate-limiter-flexible` | 靈活的解決方案，支援多種後端儲存      |
| Limiter               | `limiter`               | 輕量級 Token Bucket 實作              |

### Python 實作

| Limiter        | 套件             | 特點                                                   |
| -------------- | ---------------- | ------------------------------------------------------ |
| Pyrate Limiter | `pyrate-limiter` | 功能完整，支援多種 rate limiting 策略與非同步操作      |
| Ratelimit      | `ratelimit`      | 簡單的裝飾器式 rate limiter，易於使用                  |
| Limits         | `limits`         | 支援多種策略（FixedWindow、MovingWindow 等）與儲存後端 |

## 測試建議

1. 先執行一次測試以確保所有服務都正常運作
2. 依序測試不同語言實作中的各種 limiter
3. 比較各個 limiter 產生的統計檔案
4. 觀察實際速率與目標速率的差異
5. 分析每秒請求分布的均勻程度
6. 比較 Go、Node.js 和 Python 實作在相同 rate limiter 概念下的差異
7. 評估不同 rate limiting 策略（Token Bucket、Leaky Bucket、Fixed Window 等）的效果
8. 測試不同程式語言在高併發情況下的效能表現

## 注意事項

- 確保 port 3000 和 4000 未被其他程式佔用
- Go Fiber、Node.js Fastify 和 Python FastAPI 發送端都使用 port 4000，**不能同時運行**
- 每次測試完成後，接收端會在 5 秒後自動產生統計檔案
- 統計檔案會儲存在 receiver 目錄下
- 可以連續執行多個測試，每次都會產生新的統計檔案
- 測試不同語言實作時，需要先停止當前的發送端，再啟動另一個

## 依賴套件

### Receiver (Go)

- `github.com/gofiber/fiber/v2` - Web 框架

### Sender - Go Fiber

- `github.com/gofiber/fiber/v2` - Web 框架
- `golang.org/x/time/rate` - Go 官方 rate limiter
- `github.com/juju/ratelimit` - Juju rate limiter
- `go.uber.org/ratelimit` - Uber rate limiter

### Sender - Node.js Fastify (TypeScript)

- `fastify` - Web 框架
- `@fastify/cors` - CORS 支援
- `axios` - HTTP 客戶端
- `bottleneck` - Bottleneck rate limiter
- `rate-limiter-flexible` - Rate Limiter Flexible
- `limiter` - Limiter 套件
- `typescript` - TypeScript 編譯器

### Sender - Python FastAPI

- `fastapi` - Web 框架
- `uvicorn` - ASGI 伺服器
- `httpx` - 異步 HTTP 客戶端
- `pyrate-limiter` - Pyrate Limiter (v3.9.0)
- `ratelimit` - Ratelimit (v2.2.1)
- `limits` - Limits (v3.13.0)
