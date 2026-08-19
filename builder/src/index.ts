import Fastify from "fastify";
import { fastifyPlugin } from "inngest/fastify";
import { inngest, functions } from "./inngest/inngest.js";

const fastify = Fastify({ logger: true });

fastify.register(fastifyPlugin, {
  client: inngest,
  functions: functions,
  options: {},
});

fastify.listen({ port: 3000 }, function (err) {
  if (err) {
    fastify.log.error(err);
    process.exit(1);
  }
});
