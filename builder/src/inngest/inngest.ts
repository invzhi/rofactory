import path from "node:path";
import { Inngest } from "inngest";
import { Codex } from "@openai/codex-sdk";
import { initRepository, openRepository } from "es-git";
import { create, add, officialAddons } from "sv";
import addon from "../svelte/addon.js";
import { Octokit } from "octokit";

export const inngest = new Inngest({ id: "rofactory-builder" });

const codexApiKey = process.env.CODEX_API_KEY;
if (!codexApiKey) {
  throw new Error("CODEX_API_KEY is required");
}

const gitUserName = process.env.GIT_USER_NAME;
if (!gitUserName) {
  throw new Error("GIT_USER_NAME is required");
}

const gitUserEmail = process.env.GIT_USER_EMAIL;
if (!gitUserEmail) {
  throw new Error("GIT_USER_EMAIL is required");
}

const githubUsername = process.env.GITHUB_USERNAME;
if (!githubUsername) {
  throw new Error("GITHUB_USERNAME is required");
}

const githubToken = process.env.GITHUB_TOKEN;
if (!githubToken) {
  throw new Error("GITHUB_TOKEN is required");
}

const buildRobloxWebsite = inngest.createFunction(
  {
    id: "build-roblox-website",
    triggers: [{ event: "cloudflare/domain.prepared" }],
  },
  async ({ event, step }) => {
    const workingDirectory = path.join("/projects", event.data.projectName);

    await step.run("create-project", async () => {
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

    await step.run("git-init-and-commit", async () => {
      const repo = await initRepository(workingDirectory);

      // A retried step must not create a duplicate initial commit.
      if (!repo.isEmpty()) {
        return repo.head().target();
      }

      const index = repo.index();
      index.addAll(["*"]);
      index.write();

      const tree = repo.getTree(index.writeTree());
      const signature = {
        name: gitUserName,
        email: gitUserEmail,
      };
      return repo.commit(tree, "Initialize via inngest step", {
        updateRef: "HEAD",
        author: signature,
        committer: signature,
      });
    });

    await step.run("build-with-codex", async () => {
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

    await step.run("git-commit", async () => {
      const repo = await openRepository(workingDirectory);

      const index = repo.index();
      index.addAll(["*"]);
      index.write();

      const tree = repo.getTree(index.writeTree());
      const signature = {
        name: gitUserName,
        email: gitUserEmail,
      };
      return repo.commit(tree, "Build website with codex", {
        updateRef: "HEAD",
        author: signature,
        committer: signature,
        parents: [repo.head().target()!],
      });
    });

    const response = await step.run("create-github-repository", async () => {
      const octokit = new Octokit({
        auth: githubToken,
      });

      return await octokit.rest.repos.createForAuthenticatedUser({
        name: event.data.projectName,
        private: true,
      });
    });

    await step.run("git-push-to-github", async () => {
      const repo = await openRepository(workingDirectory);
      const origin = repo.createRemote("origin", response.data.clone_url);
      await origin.push(["HEAD:refs/heads/main"], {
        credential: {
          type: "Plain",
          username: githubUsername,
          password: githubToken,
        },
      });
    });
  },
);

export const functions = [buildRobloxWebsite];
