import { FastifyPluginAsync } from "fastify";
import { testBottleneckLimiter } from "../limiters/bottleneck";

/**
 * Bottleneck 測試路由
 */
export const bottleneckRoute: FastifyPluginAsync = async (fastify) => {
  fastify.get("/test/bottleneck", async (request, reply) => {
    console.log("\n🧪 開始測試: Bottleneck");

    try {
      const result = await testBottleneckLimiter();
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
