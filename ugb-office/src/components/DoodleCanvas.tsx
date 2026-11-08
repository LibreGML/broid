import { useEffect, useRef, useState } from "react";
import "./DoodleCanvas.css";

type Tool = "select" | "draw" | "eraser" | "shape" | "text" | "fill";

type Stroke =
  | { kind: "path"; color: string; width: number; points: { x: number; y: number }[]; erase?: boolean }
  | { kind: "rect"; color: string; x: number; y: number; w: number; h: number }
  | { kind: "text"; color: string; x: number; y: number; value: string };

export function DoodleCanvas() {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [tool, setTool] = useState<Tool>("draw");
  const [color, setColor] = useState("#111111");
  const strokes = useRef<Stroke[]>([]);
  const redoStack = useRef<Stroke[]>([]);
  const drawing = useRef(false);
  const current = useRef<Stroke | null>(null);
  const shapeStart = useRef<{ x: number; y: number } | null>(null);

  const sizeCanvas = () => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const parent = canvas.parentElement;
    if (!parent) return;
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    const w = parent.clientWidth;
    const h = Math.max(280, Math.min(440, w * 0.36));
    canvas.width = Math.floor(w * dpr);
    canvas.height = Math.floor(h * dpr);
    canvas.style.width = `${w}px`;
    canvas.style.height = `${h}px`;
    redraw();
  };

  const redraw = () => {
    const canvas = canvasRef.current;
    const ctx = canvas?.getContext("2d");
    if (!canvas || !ctx) return;
    const dpr = canvas.width / canvas.clientWidth;
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    const w = canvas.clientWidth;
    const h = canvas.clientHeight;
    ctx.fillStyle = "#ffffff";
    ctx.fillRect(0, 0, w, h);
    drawDots(ctx, w, h);
    for (const s of strokes.current) paintStroke(ctx, s);
    if (current.current) paintStroke(ctx, current.current);
  };

  useEffect(() => {
    sizeCanvas();
    window.addEventListener("resize", sizeCanvas);
    return () => window.removeEventListener("resize", sizeCanvas);
  }, []);

  const pos = (e: React.PointerEvent<HTMLCanvasElement>) => {
    const r = e.currentTarget.getBoundingClientRect();
    return { x: e.clientX - r.left, y: e.clientY - r.top };
  };

  const commit = (s: Stroke) => {
    strokes.current.push(s);
    redoStack.current = [];
    current.current = null;
    redraw();
  };

  const onDown = (e: React.PointerEvent<HTMLCanvasElement>) => {
    if (tool === "select") return;
    const canvas = canvasRef.current;
    if (!canvas) return;
    canvas.setPointerCapture(e.pointerId);
    const p = pos(e);
    drawing.current = true;
    shapeStart.current = p;

    if (tool === "text") {
      const value = window.prompt("输入文字", "UGB") || "";
      if (value) commit({ kind: "text", color, x: p.x, y: p.y, value });
      drawing.current = false;
      return;
    }
    if (tool === "fill") {
      const ctx = canvas.getContext("2d");
      if (ctx) floodFill(ctx, Math.floor(p.x), Math.floor(p.y), color);
      drawing.current = false;
      return;
    }
    if (tool === "draw" || tool === "eraser") {
      current.current = {
        kind: "path",
        color: tool === "eraser" ? "#ffffff" : color,
        width: tool === "eraser" ? 22 : 3.2,
        points: [p],
        erase: tool === "eraser",
      };
    }
  };

  const onMove = (e: React.PointerEvent<HTMLCanvasElement>) => {
    if (!drawing.current || !current.current || current.current.kind !== "path") return;
    current.current.points.push(pos(e));
    redraw();
  };

  const onUp = (e: React.PointerEvent<HTMLCanvasElement>) => {
    if (!drawing.current) return;
    drawing.current = false;
    if (tool === "shape" && shapeStart.current) {
      const p = pos(e);
      const s = shapeStart.current;
      commit({
        kind: "rect",
        color,
        x: Math.min(s.x, p.x),
        y: Math.min(s.y, p.y),
        w: Math.abs(p.x - s.x),
        h: Math.abs(p.y - s.y),
      });
      return;
    }
    if (current.current) commit(current.current);
  };

  const undo = () => {
    const s = strokes.current.pop();
    if (s) redoStack.current.push(s);
    redraw();
  };
  const redo = () => {
    const s = redoStack.current.pop();
    if (s) strokes.current.push(s);
    redraw();
  };
  const clear = () => {
    strokes.current = [];
    redoStack.current = [];
    redraw();
  };

  const tools: { id: Tool; label: string; path: string }[] = [
    { id: "select", label: "选择", path: "M4 4l7 16 2-6 6-2L4 4z" },
    { id: "draw", label: "画笔", path: "M4 20l4.5-1.2L19 8.3a2 2 0 0 0 0-2.8L17.5 4a2 2 0 0 0-2.8 0L4 14.7V20z" },
    { id: "eraser", label: "橡皮", path: "M16.2 3.8l4 4a2 2 0 0 1 0 2.8l-8.6 8.6H7.2L3.5 15.5a2 2 0 0 1 0-2.8l10-10a2 2 0 0 1 2.7.1z" },
    { id: "shape", label: "形状", path: "M5 5h14v14H5z" },
    { id: "text", label: "文字", path: "M5 6h14M12 6v12M8 18h8" },
    { id: "fill", label: "填充", path: "M12 3l7 8H5l7-8zm-7 10h14v7H5v-7z" },
  ];

  return (
    <div className="doodle">
      <div className="doodle-hint" aria-hidden>
        <span>在这里涂鸦</span>
        <svg width="46" height="58" viewBox="0 0 46 58" fill="none">
          <path d="M10 6c18 8 24 20 22 36" stroke="#111" strokeWidth="1.6" strokeDasharray="3 3" />
          <path d="M26 36l7 5-9 1" stroke="#111" strokeWidth="1.6" />
        </svg>
      </div>
      <div className="doodle-stage">
        <div className="doodle-toolbar" role="toolbar" aria-label="涂鸦工具">
          {tools.map((t) => (
            <button
              key={t.id}
              type="button"
              className={tool === t.id ? "is-active" : ""}
              aria-label={t.label}
              title={t.label}
              onClick={() => setTool(t.id)}
            >
              <svg viewBox="0 0 24 24" width="15" height="15" fill="none">
                <path d={t.path} stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
              </svg>
            </button>
          ))}
          <label className="doodle-color" title="颜色">
            <input type="color" value={color} onChange={(e) => setColor(e.target.value)} />
          </label>
          <button type="button" aria-label="撤销" title="撤销" onClick={undo}>
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none">
              <path d="M9 14l-4-4 4-4M5 10h9a5 5 0 110 10h-2" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
            </svg>
          </button>
          <button type="button" aria-label="重做" title="重做" onClick={redo}>
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none">
              <path d="M15 14l4-4-4-4M19 10H10a5 5 0 100 10h2" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
            </svg>
          </button>
          <button type="button" aria-label="清空" title="清空" onClick={clear}>
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none">
              <path d="M4 7h16M9 7V5a1 1 0 011-1h4a1 1 0 011 1v2m1 0v12a2 2 0 01-2 2H8a2 2 0 01-2-2V7h12z" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
            </svg>
          </button>
        </div>
        <canvas
          ref={canvasRef}
          onPointerDown={onDown}
          onPointerMove={onMove}
          onPointerUp={onUp}
          onPointerCancel={onUp}
        />
      </div>
    </div>
  );
}

function paintStroke(ctx: CanvasRenderingContext2D, s: Stroke) {
  if (s.kind === "path") {
    if (s.points.length < 2) return;
    ctx.lineCap = "round";
    ctx.lineJoin = "round";
    ctx.strokeStyle = s.color;
    ctx.lineWidth = s.width;
    ctx.beginPath();
    ctx.moveTo(s.points[0].x, s.points[0].y);
    for (let i = 1; i < s.points.length; i++) ctx.lineTo(s.points[i].x, s.points[i].y);
    ctx.stroke();
  } else if (s.kind === "rect") {
    ctx.strokeStyle = s.color;
    ctx.lineWidth = 3;
    ctx.strokeRect(s.x, s.y, s.w, s.h);
  } else {
    ctx.fillStyle = s.color;
    ctx.font = "600 22px 'Playfair Display', serif";
    ctx.fillText(s.value, s.x, s.y);
  }
}

function drawDots(ctx: CanvasRenderingContext2D, w: number, h: number) {
  ctx.fillStyle = "rgba(0,0,0,0.08)";
  for (let x = 14; x < w; x += 18) {
    for (let y = 14; y < h; y += 18) {
      ctx.beginPath();
      ctx.arc(x, y, 1.05, 0, Math.PI * 2);
      ctx.fill();
    }
  }
}

function floodFill(ctx: CanvasRenderingContext2D, x: number, y: number, fillStyle: string) {
  const { width, height } = ctx.canvas;
  const img = ctx.getImageData(0, 0, width, height);
  const data = img.data;
  const dpr = width / ctx.canvas.clientWidth;
  x = Math.floor(x * dpr);
  y = Math.floor(y * dpr);
  if (x < 0 || y < 0 || x >= width || y >= height) return;
  const idx = (y * width + x) * 4;
  const target = [data[idx], data[idx + 1], data[idx + 2], data[idx + 3]];
  const fill = hexToRgba(fillStyle);
  if (same(target, fill)) return;
  const stack = [x, y];
  while (stack.length) {
    const cy = stack.pop()!;
    const cx = stack.pop()!;
    const i = (cy * width + cx) * 4;
    if (!same([data[i], data[i + 1], data[i + 2], data[i + 3]], target)) continue;
    data[i] = fill[0];
    data[i + 1] = fill[1];
    data[i + 2] = fill[2];
    data[i + 3] = 255;
    if (cx > 0) stack.push(cx - 1, cy);
    if (cx + 1 < width) stack.push(cx + 1, cy);
    if (cy > 0) stack.push(cx, cy - 1);
    if (cy + 1 < height) stack.push(cx, cy + 1);
  }
  ctx.putImageData(img, 0, 0);
}

function hexToRgba(hex: string): number[] {
  const h = hex.replace("#", "");
  const full = h.length === 3 ? h.split("").map((c) => c + c).join("") : h;
  return [parseInt(full.slice(0, 2), 16), parseInt(full.slice(2, 4), 16), parseInt(full.slice(4, 6), 16), 255];
}

function same(a: number[], b: number[]) {
  return a[0] === b[0] && a[1] === b[1] && a[2] === b[2];
}
