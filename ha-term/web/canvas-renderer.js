// Atlas-free 2D <canvas> character-grid renderer for @xterm/xterm.
// Reads regular characters and ANSI colors directly from term.buffer.active.
// Keeps .xterm-rows laid out (visibility: hidden) for sizing, selection and a11y.

const ANSI16 = [
  "#000000", "#cd0000", "#00cd00", "#cdcd00",
  "#0000ee", "#cd00cd", "#00cdcd", "#e5e5e5",
  "#7f7f7f", "#ff0000", "#00ff00", "#ffff00",
  "#5c5cff", "#ff00ff", "#00ffff", "#ffffff",
];

const PALETTE256 = new Array(256);
for (let i = 0; i < 16; i++) PALETTE256[i] = ANSI16[i];
const CUBE = [0, 95, 135, 175, 215, 255];
for (let i = 0; i < 216; i++) {
  const r = CUBE[Math.floor(i / 36)];
  const g = CUBE[Math.floor(i / 6) % 6];
  const b = CUBE[i % 6];
  PALETTE256[16 + i] = `rgb(${r},${g},${b})`;
}
for (let i = 0; i < 24; i++) {
  const v = 8 + i * 10;
  PALETTE256[232 + i] = `rgb(${v},${v},${v})`;
}

const DEFAULT_FG = "#e5e5e5";
const DEFAULT_BG = "#000000";

function rgbHex(n) {
  return `rgb(${(n >> 16) & 255},${(n >> 8) & 255},${n & 255})`;
}

function resolveColor(isDefault, isRGB, value, fallback, boldBoost) {
  if (isDefault) return fallback;
  if (isRGB) return rgbHex(value);
  if (boldBoost && value >= 0 && value < 8) return PALETTE256[value + 8];
  return PALETTE256[value & 255] || fallback;
}

export class CanvasGridRenderer {
  constructor(term) {
    this.term = term;
    this.canvas = null;
    this.ctx = null;
    this.rafId = 0;
    this.dirty = false;
    this.disposed = false;
    this.subs = [];
    this.rowsEl = null;
    this.screenEl = null;
    this.mount();
  }

  mount() {
    const root = this.term.element;
    if (!root) return;
    this.screenEl = root.querySelector(".xterm-screen");
    this.rowsEl = root.querySelector(".xterm-rows");
    if (!this.screenEl) return;

    this.canvas = document.createElement("canvas");
    this.canvas.className = "ha-term-canvas";
    this.canvas.style.position = "absolute";
    this.canvas.style.left = "0";
    this.canvas.style.top = "0";
    this.canvas.style.width = "100%";
    this.canvas.style.height = "100%";
    this.canvas.style.pointerEvents = "none";
    this.canvas.style.zIndex = "5";

    if (getComputedStyle(this.screenEl).position === "static") {
      this.screenEl.style.position = "relative";
    }
    this.screenEl.appendChild(this.canvas);
    this.ctx = this.canvas.getContext("2d", { alpha: false });

    if (this.rowsEl) this.rowsEl.style.visibility = "hidden";

    this.subs.push(
      this.term.onRender(() => this.schedule()),
      this.term.onWriteParsed(() => this.schedule()),
      this.term.onScroll(() => this.schedule()),
      this.term.onResize(() => this.schedule()),
      this.term.onCursorMove(() => this.schedule()),
    );
    this.schedule();
  }

  schedule() {
    if (this.disposed || this.dirty) return;
    this.dirty = true;
    this.rafId = requestAnimationFrame(() => {
      this.dirty = false;
      this.draw();
    });
  }

  draw() {
    if (this.disposed || !this.ctx || !this.screenEl || !this.canvas) return;
    const rect = this.screenEl.getBoundingClientRect();
    const cssW = Math.max(1, Math.round(rect.width));
    const cssH = Math.max(1, Math.round(rect.height));
    const dpr = window.devicePixelRatio || 1;
    const pxW = Math.max(1, Math.round(cssW * dpr));
    const pxH = Math.max(1, Math.round(cssH * dpr));
    if (this.canvas.width !== pxW || this.canvas.height !== pxH) {
      this.canvas.width = pxW;
      this.canvas.height = pxH;
    }

    const ctx = this.ctx;
    const cols = this.term.cols;
    const rows = this.term.rows;
    if (cols <= 0 || rows <= 0) return;

    const cellW = pxW / cols;
    const cellH = pxH / rows;
    const buf = this.term.buffer.active;
    const baseY = buf.viewportY;
    const cell = buf.getNullCell();

    const fontSize = (this.term.options.fontSize || 15) * dpr;
    const fontFamily = this.term.options.fontFamily || '"Workspace Mono", monospace';
    const baseFont = `${fontSize}px ${fontFamily}`;
    const boldFont = `bold ${fontSize}px ${fontFamily}`;
    ctx.textBaseline = "middle";
    ctx.textAlign = "left";

    // Clear canvas with default background.
    ctx.fillStyle = DEFAULT_BG;
    ctx.fillRect(0, 0, pxW, pxH);

    let lastFont = "";
    let lastFill = "";
    const setFill = (c) => {
      if (lastFill !== c) {
        ctx.fillStyle = c;
        lastFill = c;
      }
    };
    const setFont = (f) => {
      if (lastFont !== f) {
        ctx.font = f;
        lastFont = f;
      }
    };

    // Pass 1: coalesced background runs per row.
    for (let r = 0; r < rows; r++) {
      const line = buf.getLine(baseY + r);
      if (!line) continue;
      const y0 = Math.floor(r * cellH);
      const y1 = Math.floor((r + 1) * cellH);
      const rh = Math.max(1, y1 - y0);

      let runColor = null;
      let runStart = 0;
      for (let c = 0; c < cols; c++) {
        line.getCell(c, cell);
        if (cell.getWidth() === 0) continue;
        const inv = cell.isInverse();
        let bg = inv
          ? resolveColor(cell.isFgDefault(), cell.isFgRGB(), cell.getFgColor(), DEFAULT_FG, cell.isBold())
          : resolveColor(cell.isBgDefault(), cell.isBgRGB(), cell.getBgColor(), DEFAULT_BG, false);
        if (bg === DEFAULT_BG) bg = null;
        if (bg !== runColor) {
          if (runColor !== null) {
            setFill(runColor);
            const x0 = Math.floor(runStart * cellW);
            const x1 = Math.floor(c * cellW);
            ctx.fillRect(x0, y0, Math.max(1, x1 - x0), rh);
          }
          runColor = bg;
          runStart = c;
        }
      }
      if (runColor !== null) {
        setFill(runColor);
        const x0 = Math.floor(runStart * cellW);
        ctx.fillRect(x0, y0, Math.max(1, pxW - x0), rh);
      }
    }

    // Pass 2: characters and crisp block-element rects.
    for (let r = 0; r < rows; r++) {
      const line = buf.getLine(baseY + r);
      if (!line) continue;
      const y0 = Math.floor(r * cellH);
      const y1 = Math.floor((r + 1) * cellH);
      const rh = Math.max(1, y1 - y0);
      const halfH = Math.floor(rh / 2);
      const midY = y0 + rh / 2;

      for (let c = 0; c < cols; c++) {
        line.getCell(c, cell);
        const w = cell.getWidth();
        if (w === 0) continue;
        const ch = cell.getChars();
        if (!ch || ch === " " || cell.isInvisible()) continue;

        const inv = cell.isInverse();
        const bold = cell.isBold();
        const fg = inv
          ? resolveColor(cell.isBgDefault(), cell.isBgRGB(), cell.getBgColor(), DEFAULT_BG, false)
          : resolveColor(cell.isFgDefault(), cell.isFgRGB(), cell.getFgColor(), DEFAULT_FG, bold);

        const x0 = Math.floor(c * cellW);
        const x1 = Math.floor((c + w) * cellW);
        const cw = Math.max(1, x1 - x0);

        setFill(fg);
        if (ch === "\u2588") {
          ctx.fillRect(x0, y0, cw, rh);
        } else if (ch === "\u2580") {
          ctx.fillRect(x0, y0, cw, halfH);
        } else if (ch === "\u2584") {
          ctx.fillRect(x0, y0 + halfH, cw, rh - halfH);
        } else {
          setFont(bold ? boldFont : baseFont);
          ctx.fillText(ch, x0, midY);
        }
      }
    }

    // Draw block cursor at active buffer position.
    const curY = buf.baseY + buf.cursorY - baseY;
    if (curY >= 0 && curY < rows && buf.cursorX >= 0 && buf.cursorX < cols) {
      const cx0 = Math.floor(buf.cursorX * cellW);
      const cy0 = Math.floor(curY * cellH);
      const cw = Math.max(1, Math.floor((buf.cursorX + 1) * cellW) - cx0);
      const ch = Math.max(1, Math.floor((curY + 1) * cellH) - cy0);
      setFill("rgba(229,229,229,0.5)");
      ctx.fillRect(cx0, cy0, cw, ch);
    }
  }

  dispose() {
    this.disposed = true;
    if (this.rafId) cancelAnimationFrame(this.rafId);
    for (const s of this.subs) s.dispose();
    this.subs = [];
    if (this.canvas && this.canvas.parentNode) {
      this.canvas.parentNode.removeChild(this.canvas);
    }
    this.canvas = null;
    this.ctx = null;
    if (this.rowsEl) this.rowsEl.style.visibility = "";
  }
}
