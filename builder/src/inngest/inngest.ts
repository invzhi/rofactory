import path from "node:path";
import { Inngest } from "inngest";
import { create, add, officialAddons } from "sv";
import builder from "../svelte/builder.js";
import { initRepository, openRepository } from "es-git";
import { Codex } from "@openai/codex-sdk";
import { Octokit } from "octokit";
import Cloudflare from "cloudflare";
import google from "@google-analytics/admin";
import googleAnalytics from "../svelte/google-analytics.js";

export const inngest = new Inngest({ id: "rofactory-builder" });

const defaultBranch = "main";

const codexApiKey = process.env.CODEX_API_KEY;
if (!codexApiKey) {
  throw new Error("CODEX_API_KEY is required");
}

const codexModel = process.env.CODEX_MODEL;
if (!codexModel) {
  throw new Error("CODEX_MODEL is required");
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

const googleAnalyticsAccountId = process.env.GOOGLE_ANALYTICS_ACCOUNT_ID;
if (!googleAnalyticsAccountId) {
  throw new Error("GOOGLE_ANALYTICS_ACCOUNT_ID is required");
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
          sveltekitAdapter: officialAddons["sveltekit-adapter"],
          builder: builder,
        },
        options: {
          prettier: {},
          eslint: {},
          "sveltekit-adapter": { adapter: "static" },
          builder: {},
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
      const codexBaseUrl = process.env.CODEX_BASE_URL;
      const codexHttpsProxy = process.env.CODEX_HTTPS_PROXY;
      const codex = new Codex({
        apiKey: codexApiKey,
        ...(codexBaseUrl && { baseUrl: codexBaseUrl }),
        ...(codexHttpsProxy && {
          env: { HTTPS_PROXY: codexHttpsProxy },
        }),
      });
      const thread = codex.startThread({
        model: codexModel,
        sandboxMode: "danger-full-access",
        workingDirectory: workingDirectory,
        skipGitRepoCheck: true,
        networkAccessEnabled: true,
      });

      const turn = await thread.run(`$roblox-site-architect
        Build a site for Roblox game.
        Roblox game url: https://www.roblox.com${event.data.snapshot.canonical_url_path}
        Domain name: ${event.data.zone.name}
        Make sure the format and lint scripts are passed.
      `);
      return {
        threadId: thread.id,
        turn,
      };
    });

    const repo = await openRepository(workingDirectory);

    await step.run("git-commit", async () => {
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
      let origin = repo.findRemote("origin");
      if (!origin) {
        origin = repo.createRemote("origin", response.data.clone_url);
      }
      await origin.push([`HEAD:refs/heads/${defaultBranch}`], {
        credential: {
          type: "Plain",
          username: githubUsername,
          password: githubToken,
        },
        proxy: { url: process.env.GIT_PUSH_PROXY },
      });
    });

    await step.sendEvent("send-repository-pushed", {
      name: "github/repository.pushed",
      data: {
        ...event.data,
        github: {
          userId: response.data.owner.id,
          username: response.data.owner.login,
          repositoryId: response.data.id,
          repositoryName: response.data.name,
        },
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
                provider_account_id: event.data.github.userId.toString(),
                provider_account_name: event.data.github.username,
                provider_type: "github",
                repo_id: event.data.github.repositoryId.toString(),
                repo_name: event.data.github.repositoryName,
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
                branch_includes: [defaultBranch],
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
                value: "11.28.12",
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
              branch: defaultBranch,
            },
          },
        )
        ._thenUnwrap((obj) => obj.result);
    });

    await step.run("attach-domain", async () => {
      return await cloudflare.workers.domains.update({
        account_id: cloudflareAccountId,
        hostname: event.data.zone.name,
        service: worker.name,
        zone_id: event.data.zone.id,
      });
    });

    await step.sendEvent("send-worker-deployed", {
      name: "cloudflare/worker.deployed",
      data: {
        ...event.data,
        worker: worker,
      },
    });
  },
);

const integrateGoogleAnalytics = inngest.createFunction(
  {
    id: "integrate-google-analytics",
    triggers: [{ event: "cloudflare/worker.deployed" }],
  },
  async ({ event, step }) => {
    const client = new google.AnalyticsAdminServiceClient();

    const property = await step.run("create-property", async () => {
      const parent = `accounts/${googleAnalyticsAccountId}`;
      const [property] = await client.createProperty({
        property: {
          parent,
          displayName: event.data.projectName,
          industryCategory: "OTHER",
          timeZone: "America/Los_Angeles",
          currencyCode: "USD",
        },
      });
      return property;
    });

    const dataStream = await step.run("create-data-stream", async () => {
      const [dataStream] = await client.createDataStream({
        parent: property.name,
        dataStream: {
          type: "WEB_DATA_STREAM",
          displayName: event.data.projectName,
          webStreamData: {
            defaultUri: `https://${event.data.zone.name}`,
          },
        },
      });
      return dataStream;
    });

    const measurementId = dataStream.webStreamData?.measurementId;
    if (!measurementId) {
      throw new Error("measurementId not found");
    }

    const workingDirectory = path.join("/projects", event.data.projectName);

    await step.run("install-google-tag", async () => {
      return await add({
        cwd: workingDirectory,
        addons: { googleAnalytics },
        options: { "google-analytics": { measurementId: measurementId } },
      });
    });

    const repo = await openRepository(workingDirectory);

    await step.run("git-commit", async () => {
      const index = repo.index();
      index.addAll(["*"]);
      index.write();

      const tree = repo.getTree(index.writeTree());
      const signature = {
        name: gitUserName,
        email: gitUserEmail,
      };
      return repo.commit(tree, "Integrate Google Analytics", {
        updateRef: "HEAD",
        author: signature,
        committer: signature,
        parents: [repo.head().target()!],
      });
    });

    await step.run("git-push-to-github", async () => {
      const origin = repo.findRemote("origin");
      if (!origin) {
        throw new Error("origin not found");
      }
      await origin.push([`HEAD:refs/heads/${defaultBranch}`], {
        credential: {
          type: "Plain",
          username: githubUsername,
          password: githubToken,
        },
        proxy: { url: process.env.GIT_PUSH_PROXY },
      });
    });
  },
);

export const functions = [
  buildRobloxSite,
  deployRobloxSite,
  integrateGoogleAnalytics,
];
