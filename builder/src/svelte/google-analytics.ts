import { defineAddon, defineAddonOptions } from "sv";
import { transforms } from "@sveltejs/sv-utils";

export default defineAddon({
  id: "google-analytics",
  options: defineAddonOptions()
    .add("measurementId", {
      question: "What is your Google Analytics measurement ID?",
      type: "string",
      default: "",
      placeholder: "G-XXXXXXXXXX",
    })
    .build(),

  setup: ({ isKit, unsupported }) => {
    if (!isKit) unsupported("Requires SvelteKit");
  },

  run: ({ sv, options }) => {
    const measurementId = options.measurementId;
    const encodedMeasurementId = encodeURIComponent(measurementId);

    sv.file(
      "src/app.html",
      transforms.text(({ content }) => {
        // Do not add a second Google tag if the addon is run more than once.
        if (content.includes("https://www.googletagmanager.com/gtag/js")) {
          return false;
        }

        const closingBodyIndex = content.toLowerCase().lastIndexOf("</body>");
        if (closingBodyIndex === -1) {
          throw new Error("Could not find the </body> tag in src/app.html");
        }

        const lineStart = content.lastIndexOf("\n", closingBodyIndex) + 1;
        const closingBodyIndent = content.slice(lineStart, closingBodyIndex);
        const bodyIndent = /^[\t ]*$/.test(closingBodyIndent)
          ? closingBodyIndent
          : "";
        const childIndent = `${bodyIndent}\t`;
        const nestedIndent = `${childIndent}\t`;
        const lineBreak = bodyIndent === closingBodyIndent ? "" : "\n";
        const googleAnalytics = `${lineBreak}\t<div style="display: none">
${nestedIndent}<!-- Google Analytics -->
${nestedIndent}<script async src="https://www.googletagmanager.com/gtag/js?id=${encodedMeasurementId}"></script>
${nestedIndent}<script>
${nestedIndent}\twindow.dataLayer = window.dataLayer || [];
${nestedIndent}\tfunction gtag() {
${nestedIndent}\t\tdataLayer.push(arguments);
${nestedIndent}\t}
${nestedIndent}\tgtag('js', new Date());

${nestedIndent}\tgtag('config', '${measurementId}');
${nestedIndent}</script>
${childIndent}</div>
${bodyIndent}`;

        return (
          content.slice(0, closingBodyIndex) +
          googleAnalytics +
          content.slice(closingBodyIndex)
        );
      }),
    );
  },
});
