import asyncio
import time
from limits import RateLimitItemPerSecond
from limits.storage import MemoryStorage
from limits.strategies import FixedWindowRateLimiter
import httpx

from schemas import TestResult

RECEIVER_URL = "http://localhost:3000/receive"
TARGET_RATE = 20  # req/s
TEST_DURATION = 10  # seconds


async def test_limits_library() -> TestResult:
    """
    使用 limits 庫測試 rate limiter
    """
    # 設定 limits: 20 req/s
    # limits 庫支援多種策略：FixedWindow, MovingWindow, SlidingWindowCounter
    storage = MemoryStorage()
    limiter = FixedWindowRateLimiter(storage)
    rate_limit = RateLimitItemPerSecond(20)

    success_count = 0
    failure_count = 0
    total_requests = TARGET_RATE * TEST_DURATION  # 20 * 10 = 200 requests

    print("⏱️  開始發送請求 (目標: 20 req/s, 持續 10 秒)...")

    start_time = time.time()

    async with httpx.AsyncClient() as client:
        tasks = []

        # 順序發送請求，讓 rate limiter 自動控制速率
        for i in range(1, total_requests + 1):

            limit_keys = (rate_limit, "test_namespace", "test-key")
            while not limiter.test(*limit_keys):
                await asyncio.sleep(0.01)
            limiter.hit(*limit_keys)

            # 異步發送請求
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
        limiter_type="limits (FixedWindow)",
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
