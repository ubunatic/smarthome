import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import { Unicode11Addon } from "@xterm/addon-unicode11";
import { WebglAddon } from "@xterm/addon-webgl";

const CMD_OUTPUT = 0x30; // '0'
const CMD_TITLE = 0x31;  // '1'
const CMD_PREFS = 0x32;  // '2'

const CLIENT_INPUT = 0x30;  // '0'
const CLIENT_RESIZE = 0x31; // '1'
const CLIENT_PAUSE = 0x32;  // '2'
const CLIENT_RESUME = 0x33; // '3'

const FLOW_HIGH = 512 * 1024;
const FLOW_LOW = 64 * 1024;

const encoder = new TextEncoder();
const decoder = new TextDecoder();
const params = new URLSearchParams(location.search);

const term = new Terminal({
  allowProposedApi: true,
  cursorBlink: true,
  fontFamily: '"Workspace Mono", monospace',
  fontSize: 15,
  scrollback: 5000,
  screenReaderMode: params.get("screenReaderMode") === "true",
});

const fitAddon = new FitAddon();
term.loadAddon(fitAddon);

const unicodeAddon = new Unicode11Addon();
term.loadAddon(unicodeAddon);
term.unicode.activeVersion = "11";

let activeRenderer = "dom";
let webglAddon = null;

function enableRenderer(requested) {
  const mode = (params.get("rendererType") || requested || "webgl").toLowerCase();
  if (mode === "dom") {
    if (webglAddon) {
      webglAddon.dispose();
      webglAddon = null;
    }
    activeRenderer = "dom";
    return;
  }
  if (webglAddon) return;
  try {
    const addon = new WebglAddon();
    addon.onContextLoss(() => {
      addon.dispose();
      if (webglAddon === addon) webglAddon = null;
      activeRenderer = "dom";
    });
    term.loadAddon(addon);
    webglAddon = addon;
    activeRenderer = "webgl";
  } catch {
    activeRenderer = "dom";
  }
}

function encodePacket(cmd, payload) {
  const bytes = typeof payload === "string" ? encoder.encode(payload) : payload;
  const out = new Uint8Array(1 + bytes.length);
  out[0] = cmd;
  out.set(bytes, 1);
  return out;
}

let ws = null;
let paused = false;
let pendingBytes = 0;

function sendResize() {
  if (!ws || ws.readyState !== WebSocket.OPEN) return;
  const msg = JSON.stringify({ columns: term.cols, rows: term.rows });
  ws.send(encodePacket(CLIENT_RESIZE, msg));
}

function updateFlow(delta) {
  pendingBytes += delta;
  if (!ws || ws.readyState !== WebSocket.OPEN) return;
  if (!paused && pendingBytes >= FLOW_HIGH) {
    paused = true;
    ws.send(new Uint8Array([CLIENT_PAUSE]));
  } else if (paused && pendingBytes <= FLOW_LOW) {
    paused = false;
    ws.send(new Uint8Array([CLIENT_RESUME]));
  }
}

function applyPrefs(prefs) {
  if (!prefs || typeof prefs !== "object") return;
  if (prefs.fontFamily && !params.has("fontFamily")) {
    term.options.fontFamily = prefs.fontFamily;
  }
  if (typeof prefs.fontSize === "number" && !params.has("fontSize")) {
    term.options.fontSize = prefs.fontSize;
  }
  if (typeof prefs.screenReaderMode === "boolean" && !params.has("screenReaderMode")) {
    term.options.screenReaderMode = prefs.screenReaderMode;
  }
  if (prefs.rendererType || !webglAddon) {
    enableRenderer(prefs.rendererType);
  }
  fitAddon.fit();
  sendResize();
}

function wsUrl() {
  const proto = location.protocol === "https:" ? "wss://" : "ws://";
  const path = location.pathname.replace(/\/?$/, "/") + "ws";
  return proto + location.host + path;
}

function connect() {
  paused = false;
  pendingBytes = 0;
  const socket = new WebSocket(wsUrl(), ["tty"]);
  socket.binaryType = "arraybuffer";
  ws = socket;

  socket.onopen = () => {
    const auth = JSON.stringify({ AuthToken: "", columns: term.cols, rows: term.rows });
    socket.send(encoder.encode(auth));
    sendResize();
  };

  socket.onmessage = (ev) => {
    if (!(ev.data instanceof ArrayBuffer)) return;
    const raw = new Uint8Array(ev.data);
    if (raw.length === 0) return;
    const cmd = raw[0];
    const payload = raw.subarray(1);
    if (cmd === CMD_OUTPUT) {
      const n = payload.length;
      updateFlow(n);
      term.write(payload, () => updateFlow(-n));
    } else if (cmd === CMD_TITLE) {
      document.title = decoder.decode(payload);
    } else if (cmd === CMD_PREFS) {
      try {
        applyPrefs(JSON.parse(decoder.decode(payload)));
      } catch {
        // Ignore malformed preference payloads.
      }
    }
  };

  socket.onclose = () => {
    if (ws !== socket) return;
    term.write("\r\n\x1b[33m[connection closed — press Enter to reconnect]\x1b[0m\r\n");
  };
}

term.onData((data) => {
  if (!ws || ws.readyState === WebSocket.CLOSED) {
    if (data === "\r") connect();
    return;
  }
  if (ws.readyState === WebSocket.OPEN) {
    ws.send(encodePacket(CLIENT_INPUT, data));
  }
});

term.onBinary((data) => {
  if (!ws || ws.readyState !== WebSocket.OPEN) return;
  const bytes = new Uint8Array(data.length);
  for (let i = 0; i < data.length; i++) bytes[i] = data.charCodeAt(i) & 0xff;
  ws.send(encodePacket(CLIENT_INPUT, bytes));
});

term.onResize(() => sendResize());

async function start() {
  try {
    await document.fonts.load('15px "Workspace Mono"');
  } catch {
    // Proceed with fallback font if loading fails.
  }
  const container = document.getElementById("terminal");
  term.open(container);
  enableRenderer(params.get("rendererType") || "webgl");
  fitAddon.fit();
  term.focus();

  const observer = new ResizeObserver(() => {
    fitAddon.fit();
  });
  observer.observe(container);

  window.__haTerm = { term, get renderer() { return activeRenderer; } };
  connect();
}

start();
