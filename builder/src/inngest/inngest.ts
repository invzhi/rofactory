import { mkdir } from "node:fs/promises";
import path from "node:path";
import { Inngest } from "inngest";
import { Codex } from "@openai/codex-sdk";

export const inngest = new Inngest({ id: "rofactory-builder" });

const codexApiKey = process.env.CODEX_API_KEY;
if (!codexApiKey) {
  throw new Error("CODEX_API_KEY is required");
}

const buildRobloxWebsite = inngest.createFunction(
  {
    id: "build-roblox-website",
    triggers: [{ event: "cloudflare/domain.prepared" }],
  },
  async ({ event, step }) => {
    return step.run("build-website-with-codex", async () => {
      const workingDirectory = path.join(
        "/app/projects",
        event.data.projectName,
      );
      await mkdir(workingDirectory);

      const codexHttpsProxy = process.env.CODEX_HTTPS_PROXY;
      const codex = new Codex({
        apiKey: codexApiKey,
        ...(codexHttpsProxy && {
          env: { HTTPS_PROXY: codexHttpsProxy },
        }),
      });
      const thread = codex.startThread({
        model: "gpt-5.6-sol",
        workingDirectory: workingDirectory,
        skipGitRepoCheck: true,
        networkAccessEnabled: true,
      });

      const result = await thread.run("hello");

      return {
        directory: workingDirectory,
        threadId: thread.id,
        summary: result.finalResponse,
        usage: result.usage,
      };
    });
  },
);

export const functions = [buildRobloxWebsite];
