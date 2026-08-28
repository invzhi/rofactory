import { basename, resolve } from "node:path";
import { defineAddon, defineAddonOptions } from "sv";
import { svelteConfig } from "@sveltejs/sv-utils";

export default defineAddon({
  id: "rofactory-builder",
  options: defineAddonOptions().build(),

  setup: ({ isKit, unsupported }) => {
    if (!isKit) unsupported("Requires SvelteKit");
  },

  run: ({ sv, cwd }) => {
    const projectName = basename(resolve(cwd));
    const compatibilityDate = new Date().toISOString().slice(0, 10);

    // Set bundle strategy to single.
    // See also https://svelte.dev/docs/kit/configuration#output.
    svelteConfig.edit({ sv, cwd }, ({ override }) => {
      override({
        output: {
          bundleStrategy: "single",
        },
      });
    });

    // Enable prerender for all pages.
    // See also https://svelte.dev/docs/kit/page-options.
    sv.file("src/routes/+layout.ts", () => {
      return "export const prerender = true;";
    });

    // Cloudflare configuration.
    // See also https://developers.cloudflare.com/workers/wrangler/configuration/.
    sv.file("wrangler.jsonc", () => {
      return JSON.stringify(
        {
          name: projectName,
          compatibility_date: compatibilityDate,
          assets: {
            directory: "build",
          },
        },
        null,
        2,
      );
    });
  },
});
