// Loads the web terminal in headless Chromium, takes a screenshot and measures
// how busy the page is while frames.sh runs. Usage: node browser.mjs OUTDIR
import { execFileSync, spawn } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const out = process.argv[2] ?? ".";
const profile = mkdtempSync(join(tmpdir(), "ha-term-chromium-"));
const chromium = spawn("chromium", ["--headless=new", "--remote-debugging-port=9333",
  "--user-data-dir=" + profile, "--window-size=1280,720",
  "--use-angle=gl-egl", "--ignore-gpu-blocklist", "about:blank"], { stdio: "ignore" });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

let page;
for (let i = 0; i < 50 && !page; i++) {
  await sleep(200);
  page = await fetch("http://127.0.0.1:9333/json").then((r) => r.json())
    .then((l) => l.find((t) => t.type === "page"), () => undefined);
}
const ws = new WebSocket(page.webSocketDebuggerUrl);
await new Promise((r) => (ws.onopen = r));
let id = 0;
const pending = new Map();
ws.onmessage = (e) => {
  const m = JSON.parse(e.data);
  pending.get(m.id)?.(m.result);
};
const send = (method, params = {}) => new Promise((r, fail) => {
  const timer = setTimeout(() => fail(new Error(method + ": no answer in 30s")), 30000);
  pending.set(++id, (result) => { clearTimeout(timer); r(result); });
  ws.send(JSON.stringify({ id, method, params }));
});
const evaluate = async (expression) =>
  (await send("Runtime.evaluate", { expression, awaitPromise: true, returnByValue: true })).result.value;
const type = async (text) => {
  // Real key events: xterm ignores inserted text in screen reader mode.
  for (const c of text) {
    await send("Input.dispatchKeyEvent", { type: "keyDown", key: c, text: c });
    await send("Input.dispatchKeyEvent", { type: "keyUp", key: c });
  }
  const enter = { key: "Enter", code: "Enter", windowsVirtualKeyCode: 13, text: "\r" };
  await send("Input.dispatchKeyEvent", { type: "keyDown", ...enter });
  await send("Input.dispatchKeyEvent", { type: "keyUp", ...enter });
};
const shot = async (name) =>
  writeFileSync(join(out, name), Buffer.from((await send("Page.captureScreenshot")).data, "base64"));
const metric = async (name) =>
  (await send("Performance.getMetrics")).metrics.find((m) => m.name === name).value;
await send("Performance.enable");

const gl = await evaluate(`(() => {
  const gl = document.createElement("canvas").getContext("webgl2");
  return gl ? gl.getParameter(gl.RENDERER) : "none";
})()`);
console.log("WebGL:", gl);

const variants = ["screenReaderMode=false", "screenReaderMode=true",
  "screenReaderMode=false&rendererType=dom"];
for (const [i, query] of variants.entries()) {
  // Each variant starts from a fresh shell.
  try { execFileSync("docker", ["exec", "ha-term-app", "tmux", "kill-server"], { stdio: "ignore" }); } catch {}
  try {
  await send("Page.navigate", { url: "http://127.0.0.1:8099/?" + query });
  await sleep(4000);
  await type("clear; cd /tmp; ls --color /usr; echo 'glyphs:     ❯ ▀▄ ── ü'");
  await sleep(2000);
  if (i === 0) await shot("prompt.png");
  await type("sh /tmp/frames.sh; clear");
  await sleep(1000);
  const busy = await metric("TaskDuration");
  const painted = await evaluate(`new Promise((done) => {
    let n = 0, worst = 0, last = performance.now();
    const start = last;
    const tick = (now) => {
      worst = Math.max(worst, now - last);
      last = now;
      n++;
      if (now - start < 6000) requestAnimationFrame(tick);
      else done({ fps: Math.round(n / (now - start) * 1000), worstMs: Math.round(worst) });
    };
    requestAnimationFrame(tick);
  })`);
  const load = Math.round(((await metric("TaskDuration")) - busy) / 6 * 100);
  console.log(`${query}: page busy ${load}%, ${painted.fps} fps, longest stall ${painted.worstMs} ms`);
  await shot(`frames-${i}.png`);
  execFileSync("docker", ["exec", "ha-term-app", "pgrep", "-f", "frames.sh"]); // fails if nothing ran
  } catch (e) {
    console.log(`${query}: ${e.message}`);
    await send("Page.navigate", { url: "about:blank" }).catch(() => {});
    await sleep(5000);
  }
}
ws.close();
chromium.kill();
setTimeout(() => process.exit(), 3000);
await sleep(1000);
rmSync(profile, { recursive: true, force: true, maxRetries: 5 });
