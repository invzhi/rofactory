import path from "node:path";
import { Inngest } from "inngest";
import { create, add, officialAddons } from "sv";
import addon from "../svelte/addon.js";
import { initRepository, openRepository } from "es-git";
import { Codex } from "@openai/codex-sdk";
import { Octokit } from "octokit";
import Cloudflare from "cloudflare";
import { google } from "googleapis";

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

const cloudflareAccountId = process.env.CLOUDFLARE_ACCOUNT_ID;
if (!cloudflareAccountId) {
  throw new Error("CLOUDFLARE_ACCOUNT_ID is required");
}

const googleOAuth2ClientId = process.env.GOOGLE_OAUTH2_CLIENT_ID;
if (!googleOAuth2ClientId) {
  throw new Error("GOOGLE_OAUTH2_CLIENT_ID is required");
}

const googleOAuth2ClientSecret = process.env.GOOGLE_OAUTH2_CLIENT_SECRET;
if (!googleOAuth2ClientSecret) {
  throw new Error("GOOGLE_OAUTH2_CLIENT_SECRET is required");
}

const googleOAuth2RefreshToken = process.env.GOOGLE_OAUTH2_REFRESH_TOKEN;
if (!googleOAuth2RefreshToken) {
  throw new Error("GOOGLE_OAUTH2_REFRESH_TOKEN is required");
}

const buildRobloxSite = inngest.createFunction(
  {
    id: "build-roblox-site",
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
        Build a site for Roblox game.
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
      return repo.commit(tree, "Build site with codex", {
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

    await step.sendEvent("send-repository-pushed", {
      name: "github/repository.pushed",
      data: {
        zone_id: event.data.zone.id,
        hostname: event.data.zone.name,
        projectName: event.data.projectName,
        githubUserId: response.data.owner.id,
        githubUsername: response.data.owner.login,
        githubRepositoryId: response.data.id,
        githubRepositoryName: response.data.name,
      },
    });
  },
);

const deployRobloxSite = inngest.createFunction(
  {
    id: "deploy-roblox-site",
    triggers: [{ event: "github/repository.pushed" }],
  },
  async ({ event, step }) => {
    const cloudflare = new Cloudflare();

    // See also https://developers.cloudflare.com/workers/ci-cd/builds/api-reference/.

    const worker = await step.run("create-worker", async () => {
      return await cloudflare.workers.beta.workers.create({
        account_id: cloudflareAccountId,
        name: event.data.projectName,
      });
    });

    const connectionUpsertResponse = await step.run(
      "create-build-connection-to-github",
      async () => {
        // See also https://developers.cloudflare.com/api/resources/workers_builds/subresources/repos/subresources/connections/methods/upsert/.
        interface ConnectionUpsertResponse {
          repo_connection_uuid: string;
        }
        return await cloudflare
          .put<{ result: ConnectionUpsertResponse }>(
            `/accounts/${cloudflareAccountId}/builds/repos/connections`,
            {
              body: {
                provider_account_id: event.data.githubUserId.toString(),
                provider_account_name: event.data.githubUsername,
                provider_type: "github",
                repo_id: event.data.githubRepositoryId.toString(),
                repo_name: event.data.githubRepositoryName,
              },
            },
          )
          ._thenUnwrap((obj) => obj.result);
      },
    );

    const buildTokenCreateResponse = await step.run(
      "create-build-token",
      async () => {
        const tokenVerifyResponse = await cloudflare.user.tokens.verify();

        // See also https://developers.cloudflare.com/api/resources/workers_builds/subresources/tokens/methods/create/.
        interface BuildTokenCreateResponse {
          build_token_uuid: string;
        }
        return await cloudflare
          .post<{ result: BuildTokenCreateResponse }>(
            `/accounts/${cloudflareAccountId}/builds/tokens`,
            {
              body: {
                build_token_name: `${event.data.projectName} build token`,
                build_token_secret: process.env.CLOUDFLARE_API_TOKEN,
                cloudflare_token_id: tokenVerifyResponse.id,
              },
            },
          )
          ._thenUnwrap((obj) => obj.result);
      },
    );

    const triggerCreateReponse = await step.run(
      "create-build-trigger",
      async () => {
        // See also https://developers.cloudflare.com/api/resources/workers_builds/subresources/triggers/methods/create/
        interface TriggerCreateResponse {
          trigger_uuid: string;
        }
        return await cloudflare
          .post<{ result: TriggerCreateResponse }>(
            `/accounts/${cloudflareAccountId}/builds/triggers`,
            {
              body: {
                branch_includes: ["main"],
                build_command: "pnpm run build",
                build_token_uuid: buildTokenCreateResponse.build_token_uuid,
                deploy_command: "pnpx wrangler deploy",
                external_script_id: worker.id,
                path_includes: ["*"],
                repo_connection_uuid:
                  connectionUpsertResponse.repo_connection_uuid,
                root_directory: "/",
                trigger_name: "Production Deploy",
              },
            },
          )
          ._thenUnwrap((obj) => obj.result);
      },
    );

    await step.run("set-build-environment-variables", async () => {
      // See also https://developers.cloudflare.com/api/resources/workers_builds/subresources/triggers/subresources/environment_variables/methods/upsert/.
      return await cloudflare
        .patch<{ result: unknown }>(
          `/accounts/${cloudflareAccountId}/builds/triggers/${triggerCreateReponse.trigger_uuid}/environment_variables`,
          {
            body: {
              PNPM_VERSION: {
                is_secret: false,
                value: "10.34.5",
              },
            },
          },
        )
        ._thenUnwrap((obj) => obj.result);
    });

    await step.run("trigger-build", async () => {
      // See also https://developers.cloudflare.com/api/resources/workers_builds/subresources/triggers/methods/create_build/.
      return await cloudflare
        .post<{ result: unknown }>(
          `/accounts/${cloudflareAccountId}/builds/triggers/${triggerCreateReponse.trigger_uuid}/builds`,
          {
            body: {
              branch: "main",
            },
          },
        )
        ._thenUnwrap((obj) => obj.result);
    });

    await step.run("attach-domain", async () => {
      return await cloudflare.workers.domains.update({
        account_id: cloudflareAccountId,
        hostname: event.data.hostname,
        service: worker.name,
        zone_id: event.data.zone_id,
      });
    });

    await step.sendEvent("send-worker-deployed", {
      name: "cloudflare/worker.deployed",
      data: {
        hostname: event.data.hostname,
      },
    });
  },
);

const integrateSiteToGoogle = inngest.createFunction(
  {
    id: "integrate-site-to-google",
    triggers: [{ event: "cloudflare/worker.deployed" }],
  },
  async ({ event, step }) => {
    return await step.run("add-to-search-console", async () => {
      const googleHttpsProxy = process.env.GOOGLE_HTTPS_PROXY;
      // See also https://developers.google.com/webmaster-tools/v1/how-tos/authorizing.
      const auth = new google.auth.OAuth2({
        clientId: googleOAuth2ClientId,
        clientSecret: googleOAuth2ClientSecret,
        transporterOptions: googleHttpsProxy
          ? { proxy: googleHttpsProxy }
          : undefined,
      });
      auth.setCredentials({ refresh_token: googleOAuth2RefreshToken });

      const webmasters = google.webmasters({ version: "v3", auth });
      await webmasters.sites.add({
        siteUrl: `sc-domain:${event.data.hostname}`,
      });
    });
  },
);

export const functions = [
  buildRobloxSite,
  deployRobloxSite,
  integrateSiteToGoogle,
];
