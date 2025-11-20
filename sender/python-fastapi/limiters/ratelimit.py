import asyncio
import time
from ratelimit import limits, sleep_and_retry
import httpx

from schemas import TestResult

RECEIVER_URL = "http://localhost:3000/receive"
TARGET_RATE = 20  # req/s
TEST_DURATION = 10  # seconds


# 使用 ratelimit 裝飾器來控制速率
# 每秒最多 20 個請求
@sleep_and_retry
@limits(calls=20, period=1)
def rate_limited_request():
    """受 rate limit 保護的請求函數"""
    pass


async def test_ratelimit() -> TestResult:
    """
    使用 ratelimit 套件測試 rate limiter
    """
    # ratelimit 套件使用裝飾器方式
    # 優點：簡單易用，自動處理等待
    # 缺點：較難精細控制時間窗口

    success_count = 0
    failure_count = 0
    total_requests = TARGET_RATE * TEST_DURATION  # 20 * 10 = 200 requests

    print("⏱️  開始發送請求 (目標: 20 req/s, 持續 10 秒)...")

    start_time = time.time()

    async with httpx.AsyncClient() as client:
        for i in range(1, total_requests + 1):
            req_num = i

            # ratelimit 太老了沒有異步方法，所以用 asyncio.to_thread 在線程池中調用同步的 rate_limited_request
            await asyncio.to_thread(rate_limited_request)

            try:
                response = await client.get(RECEIVER_URL)
                if response.status_code == 200:
                    success_count += 1
                    if req_num % 50 == 0:
                        print(f"✅ 已發送 {req_num} 個請求...")
                else:
                    failure_count += 1
            except Exception as e:
                failure_count += 1
                print(f"❌ 請求 #{req_num} 失敗: {e}")

    duration = time.time() - start_time
    actual_rate = success_count / duration if duration > 0 else 0

    result = TestResult(
        limiter_type="ratelimit",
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
