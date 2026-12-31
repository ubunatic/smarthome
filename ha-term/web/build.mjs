import { readFileSync, writeFileSync, mkdirSync } from "node:fs";
import { build } from "esbuild";

const result = await build({
  entryPoints: ["main.js"],
  bundle: true,
  minify: true,
  format: "iife",
  target: ["es2020"],
  write: false,
});

const js = result.outputFiles[0].text;
const css = readFileSync("node_modules/@xterm/xterm/css/xterm.css", "utf8");
const template = readFileSync("index.html", "utf8");

const out = template
  .replace("<!--INLINE_CSS-->", () => `<style>${css}</style>`)
  .replace("<!--INLINE_JS-->", () => `<script>${js.replace(/<\/script>/gi, "<\\/script>")}</script>`);

mkdirSync("dist", { recursive: true });
writeFileSync("dist/template.html", out);
