import { RateLimiter } from "limiter";
import axios from "axios";
import { TestResult } from "../entities/TestResult";

const RECEIVER_URL = "http://localhost:3000/receive";
const TARGET_RATE = 20; // req/s
const TEST_DURATION = 10; // seconds

/**
 * 使用 limiter 套件測試 rate limiter
 */
export async function testLimiter(): Promise<TestResult> {
  // 設定 RateLimiter: 20 req/s
  // limiter 套件支援多種配置方式：

  // 方法 1: 使用更細粒度的時間控制（目前使用）
  // 優點：避免初始 burst，更均勻的請求分布
  // 每 50ms 1 個 token (1000ms / 20 = 50ms)
  const rateLimiter = new RateLimiter({
    tokensPerInterval: 1,
    interval: 50, // 50ms（也可以用 'millisecond' 但數字更精確）
  });

  // 方法 2: 傳統的每秒配置（有初始 burst 問題）
  // const rateLimiter = new RateLimiter({
  //   tokensPerInterval: 20,
  //   interval: "second",
  // });

  let successCount = 0;
  let failureCount = 0;
  const totalRequests = TARGET_RATE * TEST_DURATION; // 20 * 10 = 200 requests

  console.log("⏱️  開始發送請求 (目標: 20 req/s, 持續 10 秒)...");

  const startTime = Date.now();
  const promises: Promise<void>[] = [];

  // 排隊所有請求，讓 rate limiter 自動控制速率
  for (let i = 1; i <= totalRequests; i++) {
    const reqNum = i;

    const promise = (async () => {
      try {
        // 移除 1 個 token（會等待直到有可用的 token）
        await rateLimiter.removeTokens(1);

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
      } catch (error) {
        failureCount++;
        console.log(`❌ Rate limiter 錯誤 #${reqNum}:`, error);
      }
    })();

    promises.push(promise);
  }

  // 等待所有請求完成
  await Promise.all(promises);

  const duration = (Date.now() - startTime) / 1000;
  const actualRate = successCount / duration;

  const result: TestResult = {
    limiter_type: "limiter",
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
