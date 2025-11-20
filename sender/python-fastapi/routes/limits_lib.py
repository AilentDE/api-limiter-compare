from fastapi import APIRouter

from limiters.limits_lib import test_limits_library
from schemas import TestResult

router = APIRouter()


@router.get("/limits", response_model=TestResult)
async def test_limits_endpoint():
    """Limits Library 測試端點"""
    print("\n🧪 開始測試: Limits Library")

    try:
        result = await test_limits_library()
        return result
    except Exception as e:
        print(f"❌ 測試失敗: {e}")
        raise
