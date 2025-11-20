from fastapi import APIRouter

from limiters import test_ratelimit
from schemas import TestResult

router = APIRouter()


@router.get("/ratelimit", response_model=TestResult)
async def test_ratelimit_endpoint():
    """Ratelimit 測試端點"""
    print("\n🧪 開始測試: Ratelimit")

    try:
        result = await test_ratelimit()
        return result
    except Exception as e:
        print(f"❌ 測試失敗: {e}")
        raise
