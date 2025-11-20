from contextlib import asynccontextmanager

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware

from routes import pyrate_limiter, ratelimit, limits_lib


@asynccontextmanager
async def lifespan(app: FastAPI):
    """應用程式生命週期管理"""
    # Startup
    print("🚀 發送端伺服器啟動於 http://localhost:4000")
    print("📝 可用端點:")
    print("   - GET /test/pyrate-limiter    (Pyrate Limiter)")
    print("   - GET /test/ratelimit         (Ratelimit)")
    print("   - GET /test/limits            (Limits Library)")
    yield
    # Shutdown
    print("👋 伺服器關閉")


app = FastAPI(title="Python FastAPI Rate Limiter Sender", lifespan=lifespan)

# 啟用 CORS
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# 註冊路由 (使用 FastAPI router 方式)
app.include_router(pyrate_limiter.router, prefix='/test')
app.include_router(ratelimit.router, prefix='/test')
app.include_router(limits_lib.router, prefix='/test')
