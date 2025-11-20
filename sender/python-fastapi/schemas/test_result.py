from pydantic import BaseModel


class TestResult(BaseModel):
    """測試結果資料類別"""

    limiter_type: str
    total_requests: int
    success_count: int
    failure_count: int
    duration_seconds: float
    target_rate: str
    actual_rate: float
