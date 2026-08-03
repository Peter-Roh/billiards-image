import { writable, derived, get } from "svelte/store";
import { RenderPreview, DefaultDiagram } from "../../wailsjs/go/main/App";
import { project } from "../../wailsjs/go/models";

export type Ball = project.Ball;
export type Arrow = project.Arrow;
export type Table = project.Table;
export type Diagram = project.Diagram;

const PRESET_COLORS = [
  "#ffffff", // cue (white)
  "#e0a800", // yellow
  "#d83a3a", // red
  "#1d6fe0", // blue
  "#222222", // black
  "#2ea44f", // green
];

let nextId = 1;
export function newBallId(): string {
  return `b${Date.now().toString(36)}-${nextId++}`;
}

export function makeBall(x: number, y: number, color = "#ffffff", label = ""): Ball {
  return new project.Ball({ id: newBallId(), x, y, color, label, radius: 4.0, stroke: "#000000" });
}

// Canonical app state. Frontend only mutates this; preview re-renders react to it.
export const diagram = writable<Diagram>(new project.Diagram({
  title: "",
  table: { width: 254, height: 127, cushion: 8, show_diamonds: true, show_headstring: false },
  balls: [],
  arrows: [],
}));

export const selectedBallId = writable<string | null>(null);

export async function loadDefault() {
  const d = await DefaultDiagram();
  diagram.set(new project.Diagram(d));
}

// Total canvas dimensions (table + cushions, in cm) — used by the SVG canvas
// to set viewBox so 1 SVG unit == 1 cm.
export const canvasSize = derived(diagram, ($d) => ({
  w: $d.table.width + $d.table.cushion * 2,
  h: $d.table.height + $d.table.cushion * 2,
}));

// Origin offset: playing surface starts at (cushion, cushion).
export const tableOrigin = derived(diagram, ($d) => ({
  x: $d.table.cushion,
  y: $d.table.cushion,
}));

// ---------- ball mutations ----------

export function addBallAtCenter() {
  diagram.update((d) => {
    const usedColors = new Set(d.balls.map((b) => b.color));
    const color = PRESET_COLORS.find((c) => !usedColors.has(c)) ?? PRESET_COLORS[0];
    const ball = makeBall(d.table.width / 2, d.table.height / 2, color, "");
    d.balls = [...d.balls, ball];
    selectedBallId.set(ball.id);
    return d;
  });
}

export function removeBall(id: string) {
  diagram.update((d) => {
    d.balls = d.balls.filter((b) => b.id !== id);
    return d;
  });
  if (get(selectedBallId) === id) selectedBallId.set(null);
}

export function updateBall(id: string, patch: Partial<Ball>) {
  diagram.update((d) => {
    d.balls = d.balls.map((b) => (b.id === id ? Object.assign(new project.Ball(b), patch) : b));
    return d;
  });
}

// ---------- preset layouts ----------

export function applyThreeBallPreset() {
  diagram.update((d) => {
    const w = d.table.width;
    const h = d.table.height;
    d.balls = [
      new project.Ball({ id: newBallId(), x: w * 0.25, y: h / 2, color: "#ffffff", label: "", radius: 4.0, stroke: "#000000" }),
      new project.Ball({ id: newBallId(), x: w * 0.50, y: h / 2, color: "#e0a800", label: "", radius: 4.0, stroke: "#000000" }),
      new project.Ball({ id: newBallId(), x: w * 0.75, y: h / 2, color: "#d83a3a", label: "", radius: 4.0, stroke: "#000000" }),
    ];
    return d;
  });
  selectedBallId.set(null);
}

export function applyFourBallPreset() {
  diagram.update((d) => {
    const w = d.table.width;
    const h = d.table.height;
    d.balls = [
      new project.Ball({ id: newBallId(), x: w * 0.25, y: h / 2,         color: "#ffffff", label: "", radius: 4.0, stroke: "#000000" }),
      new project.Ball({ id: newBallId(), x: w * 0.25, y: h * 0.25,      color: "#e0a800", label: "", radius: 4.0, stroke: "#000000" }),
      new project.Ball({ id: newBallId(), x: w * 0.50, y: h / 2,         color: "#d83a3a", label: "", radius: 4.0, stroke: "#000000" }),
      new project.Ball({ id: newBallId(), x: w * 0.75, y: h / 2,         color: "#d83a3a", label: "", radius: 4.0, stroke: "#000000" }),
    ];
    return d;
  });
  selectedBallId.set(null);
}

// ---------- preview ----------

export const previewUri = writable<string>("");
export const rendering = writable<boolean>(false);
export const renderError = writable<string>("");

let renderToken = 0;
let renderTimer: number | null = null;

function scheduleRender(delayMs: number) {
  if (renderTimer !== null) clearTimeout(renderTimer);
  renderTimer = window.setTimeout(runRender, delayMs);
}

async function runRender() {
  const token = ++renderToken;
  rendering.set(true);
  renderError.set("");
  try {
    const uri = await RenderPreview(get(diagram), 120);
    if (token !== renderToken) return; // a newer render is in flight
    previewUri.set(uri);
  } catch (e: any) {
    if (token !== renderToken) return;
    renderError.set(String(e?.message ?? e));
  } finally {
    if (token === renderToken) rendering.set(false);
  }
}

// Auto-render on any diagram change, debounced.
diagram.subscribe(() => scheduleRender(180));

export function forceRender() {
  scheduleRender(0);
}
