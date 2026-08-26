import path from "node:path";
import { Inngest } from "inngest";
import { Codex } from "@openai/codex-sdk";
import { create, add, officialAddons } from "sv";
import addon from "../svelte/addon.js";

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
    const workingDirectory = path.join("/app/projects", event.data.projectName);

    step.run("create-project", async () => {
      create({
        cwd: workingDirectory,
        name: event.data.projectName,
        template: "minimal",
        types: "typescript",
      });

      return await add({
        cwd: workingDirectory,
        addons: {
          prettier: officialAddons.prettier,
          eslint: officialAddons.eslint,
          sveltekitAdapter: officialAddons.sveltekitAdapter,
          addon,
        },
        options: {
          sveltekitAdapter: { adapter: "static" },
        },
        packageManager: "pnpm",
      });
    });

    return step.run("build-with-codex", async () => {
      const codexHttpsProxy = process.env.CODEX_HTTPS_PROXY;
      const codex = new Codex({
        apiKey: codexApiKey,
        ...(codexHttpsProxy && {
          env: { HTTPS_PROXY: codexHttpsProxy },
        }),
      });
      const thread = codex.startThread({
        model: "gpt-5.6-sol",
        sandboxMode: "danger-full-access",
        workingDirectory: workingDirectory,
        skipGitRepoCheck: true,
        networkAccessEnabled: true,
      });

      const turn = await thread.run(`$roblox-site-architect
        Build a website for Roblox game.
        Roblox game url: ${event.data.robloxGameUrl}
        Domain name: ${event.data.zone.name}
      `);
      return {
        threadId: thread.id,
        turn,
      };
    });
  },
);

export const functions = [buildRobloxWebsite];
