import asyncio
import time
from pyrate_limiter import Duration, Rate, Limiter, InMemoryBucket

import httpx

from schemas import TestResult

RECEIVER_URL = "http://localhost:3000/receive"
TARGET_RATE = 20  # req/s
TEST_DURATION = 10  # seconds


async def test_pyrate_limiter() -> TestResult:
    """
    使用 pyrate-limiter 測試 rate limiter
    """
    # 設定 pyrate-limiter: 20 req/s
    # pyrate-limiter 支援多種配置方式：

    # 方法 1: 使用較小的時間窗口避免 burst（目前使用）
    # 優點：透過縮小時間窗口來減少初始可用配額，更均勻地分配請求
    # 每 0.1 秒允許 2 個請求 = 20 req/s
    # Duration.SECOND = 1000 (毫秒)，所以 1000 // 10 = 100ms = 0.1 秒
    # 順帶一提：Duration.SECOND竟然是字符串型別
    rate = Rate(2, str(int(Duration.SECOND) // 10))  # 2 requests per 100ms (0.1 second)

    # 方法 2: 傳統的每秒配置
    # rate = Rate(20, Duration.SECOND)  # 20 requests per second (1000ms)
    basic_bucket = InMemoryBucket([rate])  # 使用 InMemoryBucket 來儲存 token
    limiter = Limiter(basic_bucket)

    success_count = 0
    failure_count = 0
    total_requests = TARGET_RATE * TEST_DURATION  # 20 * 10 = 200 requests

    print("⏱️  開始發送請求 (目標: 20 req/s, 持續 10 秒)...")

    start_time = time.time()

    async with httpx.AsyncClient() as client:
        tasks = []

        # 順序發送請求，讓 rate limiter 自動控制速率
        for i in range(1, total_requests + 1):
            allowed = False
            while not allowed:
                try:
                    # try_acquire 實作上發現沒有跟document說明一樣的阻塞功能，所以用while迴圈來實現阻塞
                    allowed = limiter.try_acquire('test-key')
                    print(f"allowed: {allowed}")
                except Exception:
                    await asyncio.sleep(0.01)

            # 異步發送請求（不等待完成）
            async def send_request(num: int):
                nonlocal success_count, failure_count
                try:
                    response = await client.get(RECEIVER_URL)
                    if response.status_code == 200:
                        success_count += 1
                        if num % 50 == 0:
                            print(f"✅ 已發送 {num} 個請求...")
                    else:
                        failure_count += 1
                except Exception as e:
                    failure_count += 1
                    print(f"❌ 請求 #{num} 失敗: {e}")

            task = asyncio.create_task(send_request(i))
            tasks.append(task)

        # 等待所有請求完成
        await asyncio.gather(*tasks)

    duration = time.time() - start_time
    actual_rate = success_count / duration if duration > 0 else 0

    result = TestResult(
        limiter_type="pyrate-limiter",
        total_requests=total_requests,
        success_count=success_count,
        failure_count=failure_count,
        duration_seconds=round(duration, 2),
        target_rate=f"{TARGET_RATE} req/s",
        actual_rate=round(actual_rate, 2),
    )

    print("\n✅ 測試完成!")
    print(f"   總請求數: {result.total_requests}")
    print(f"   成功: {result.success_count}, 失敗: {result.failure_count}")
    print(f"   實際速率: {result.actual_rate} req/s\n")

    return result
