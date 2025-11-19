/**
 * 測試結果介面
 * 用於回傳 rate limiter 測試的統計資料
 */
export interface TestResult {
  limiter_type: string;
  total_requests: number;
  success_count: number;
  failure_count: number;
  duration_seconds: number;
  target_rate: string;
  actual_rate: number;
}

