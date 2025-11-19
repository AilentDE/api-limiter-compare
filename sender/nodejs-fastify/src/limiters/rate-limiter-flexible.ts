import { RateLimiterMemory } from "rate-limiter-flexible";
import axios from "axios";
import { TestResult } from "../entities/TestResult";

const RECEIVER_URL = "http://localhost:3000/receive";
const TARGET_RATE = 20; // req/s
const TEST_DURATION = 10; // seconds

/**
 * 使用 rate-limiter-flexible 測試 rate limiter
 */
export async function testRateLimiterFlexible(): Promise<TestResult> {
  // 設定 RateLimiterMemory: 20 req/s
  // rate-limiter-flexible 支援多種配置方式：

  // 方法 1: 使用較小的時間窗口避免 burst（目前使用）
  // 優點：透過縮小時間窗口來減少初始可用配額，更均勻地分配請求
  // 每 100ms 允許 2 個請求 = 20 req/s
  const rateLimiter = new RateLimiterMemory({
    points: 2, // 每個時間窗口 2 個請求
    duration: 0.1, // 100ms = 0.1 秒
  });

  // 方法 2: 傳統的每秒配置（會有初始 burst 問題）
  // const rateLimiter = new RateLimiterMemory({
  //   points: 20, // 每秒 20 個請求
  //   duration: 1, // 每 1 秒
  // });

  let successCount = 0;
  let failureCount = 0;
  const totalRequests = TARGET_RATE * TEST_DURATION; // 20 * 10 = 200 requests

  console.log("⏱️  開始發送請求 (目標: 20 req/s, 持續 10 秒)...");

  const startTime = Date.now();
  const promises: Promise<void>[] = [];

  // 排隊所有請求，完全依靠 rate limiter 控速
  for (let i = 1; i <= totalRequests; i++) {
    const reqNum = i;

    const promise = (async () => {
      // 持續嘗試消耗 point，如果失敗就等待後重試
      let consumed = false;
      while (!consumed) {
        try {
          await rateLimiter.consume("test-key", 1);
          consumed = true;
        } catch (rejRes: any) {
          // rate limiter 阻止請求，等待後重試
          if (rejRes && rejRes.msBeforeNext) {
            await new Promise((resolve) =>
              setTimeout(resolve, rejRes.msBeforeNext)
            );
          } else {
            // 其他錯誤，短暫等待後重試
            await new Promise((resolve) => setTimeout(resolve, 10));
          }
        }
      }

      // 成功通過 rate limiter，發送請求
      try {
        await axios.get(RECEIVER_URL);
        successCount++;
        if (reqNum % 50 === 0) {
          console.log(`✅ 已發送 ${reqNum} 個請求...`);
        }
      } catch (error) {
        failureCount++;
        console.log(`❌ 請求 #${reqNum} 失敗:`, error);
      }
    })();

    promises.push(promise);
  }

  // 等待所有請求完成
  await Promise.all(promises);

  const duration = (Date.now() - startTime) / 1000;
  const actualRate = successCount / duration;

  const result: TestResult = {
    limiter_type: "rate-limiter-flexible",
    total_requests: totalRequests,
    success_count: successCount,
    failure_count: failureCount,
    duration_seconds: parseFloat(duration.toFixed(2)),
    target_rate: `${TARGET_RATE} req/s`,
    actual_rate: parseFloat(actualRate.toFixed(2)),
  };

  console.log("\n✅ 測試完成!");
  console.log(`   總請求數: ${result.total_requests}`);
  console.log(
    `   成功: ${result.success_count}, 失敗: ${result.failure_count}`
  );
  console.log(`   實際速率: ${result.actual_rate} req/s\n`);

  return result;
}
