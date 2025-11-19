import { FastifyPluginAsync } from "fastify";
import { testRateLimiterFlexible } from "../limiters/rate-limiter-flexible";

/**
 * Rate Limiter Flexible 測試路由
 */
export const rateLimiterFlexibleRoute: FastifyPluginAsync = async (fastify) => {
  fastify.get("/test/flexible", async (request, reply) => {
    console.log("\n🧪 開始測試: Rate Limiter Flexible");

    try {
      const result = await testRateLimiterFlexible();
      return reply.send(result);
    } catch (error) {
      console.error("❌ 測試失敗:", error);
      return reply.status(500).send({
        error: "Test failed",
        message: error instanceof Error ? error.message : "Unknown error",
      });
    }
  });
};
