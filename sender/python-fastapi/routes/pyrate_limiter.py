from fastapi import APIRouter

from limiters import test_pyrate_limiter
from schemas import TestResult

router = APIRouter()


@router.get("/pyrate-limiter", response_model=TestResult)
async def test_pyrate_limiter_endpoint():
    """Pyrate Limiter 測試端點"""
    print("\n🧪 開始測試: Pyrate Limiter")

    try:
        result = await test_pyrate_limiter()
        return result
    except Exception as e:
        print(f"❌ 測試失敗: {e}")
        raise
