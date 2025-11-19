import { FastifyPluginAsync } from "fastify";
import { testLimiter } from "../limiters/limiter";

/**
 * Limiter 測試路由
 */
export const limiterRoute: FastifyPluginAsync = async (fastify) => {
  fastify.get("/test/limiter", async (request, reply) => {
    console.log("\n🧪 開始測試: Limiter");

    try {
      const result = await testLimiter();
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

