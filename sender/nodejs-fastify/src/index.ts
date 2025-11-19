import Fastify from "fastify";
import cors from "@fastify/cors";
import { bottleneckRoute } from "./routes/bottleneck";
import { rateLimiterFlexibleRoute } from "./routes/rate-limiter-flexible";
import { limiterRoute } from "./routes/limiter";

const PORT = 4000;

async function start() {
  // 建立 Fastify 實例
  const app = Fastify({
    logger: false,
  });

  // 註冊 CORS
  await app.register(cors, {
    origin: "*",
  });

  // 註冊路由 (使用 Fastify plugin 方式)
  await app.register(bottleneckRoute);
  await app.register(rateLimiterFlexibleRoute);
  await app.register(limiterRoute);

  // 啟動伺服器
  try {
    await app.listen({ port: PORT, host: "0.0.0.0" });

    console.log("🚀 發送端伺服器啟動於 http://localhost:4000");
    console.log("📝 可用端點:");
    console.log("   - GET /test/bottleneck              (Bottleneck)");
    console.log(
      "   - GET /test/flexible                (Rate Limiter Flexible)"
    );
    console.log("   - GET /test/limiter                 (Limiter)");
  } catch (error) {
    console.error("❌ 伺服器啟動失敗:", error);
    process.exit(1);
  }
}

start();
