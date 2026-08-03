<script lang="ts">
  import { diagram, selectedBallId, canvasSize, tableOrigin, updateBall, addBallAtCenter } from "./diagram";

  let svgEl: SVGSVGElement;
  let dragging: { id: string; startX: number; startY: number; ballX: number; ballY: number } | null = null;

  // Convert a screen-space mouse event into table-cm coordinates.
  function toCm(evt: MouseEvent): { x: number; y: number } {
    const pt = svgEl.createSVGPoint();
    pt.x = evt.clientX;
    pt.y = evt.clientY;
    const ctm = svgEl.getScreenCTM();
    if (!ctm) return { x: 0, y: 0 };
    const local = pt.matrixTransform(ctm.inverse());
    return { x: local.x, y: local.y };
  }

  function onBallMouseDown(evt: MouseEvent, id: string, x: number, y: number) {
    evt.stopPropagation();
    selectedBallId.set(id);
    const c = toCm(evt);
    dragging = { id, startX: c.x, startY: c.y, ballX: x, ballY: y };
    window.addEventListener("mousemove", onWindowMove);
    window.addEventListener("mouseup", onWindowUp);
  }

  function onWindowMove(evt: MouseEvent) {
    if (!dragging) return;
    const c = toCm(evt);
    const dx = c.x - dragging.startX;
    const dy = c.y - dragging.startY;
    const offX = $tableOrigin.x;
    const offY = $tableOrigin.y;
    const tw = $diagram.table.width;
    const th = $diagram.table.height;
    // Clamp inside the felt (subtract a small margin for ball radius).
    const nx = Math.max(0, Math.min(tw, dragging.ballX + dx));
    const ny = Math.max(0, Math.min(th, dragging.ballY + dy));
    updateBall(dragging.id, { x: nx, y: ny });
    // Avoid unused-warning
    void offX; void offY;
  }

  function onWindowUp() {
    dragging = null;
    window.removeEventListener("mousemove", onWindowMove);
    window.removeEventListener("mouseup", onWindowUp);
  }

  function onBgDblClick() {
    addBallAtCenter();
  }
</script>

<div class="wrap">
  <div class="hint">드래그로 위치 조정 · 빈 곳 더블클릭으로 공 추가</div>
  <svg
    bind:this={svgEl}
    viewBox={`0 0 ${$canvasSize.w} ${$canvasSize.h}`}
    preserveAspectRatio="xMidYMid meet"
    on:dblclick={onBgDblClick}
  >
    <!-- Outer frame (white bg, black border) — inset by half the stroke
         so the whole stroke remains inside the viewBox. -->
    <rect
      x="0.6" y="0.6"
      width={$canvasSize.w - 1.2} height={$canvasSize.h - 1.2}
      fill="#ffffff" stroke="#000" stroke-width="1.2"
    />
    <!-- Inner playing-surface border -->
    <rect
      x={$tableOrigin.x}
      y={$tableOrigin.y}
      width={$diagram.table.width}
      height={$diagram.table.height}
      fill="#ffffff" stroke="#000" stroke-width="0.8"
    />
    <!-- Mitered corner lines (outer corner → inner corner) -->
    <g stroke="#000" stroke-width="0.8">
      <line x1="0" y1="0" x2={$tableOrigin.x} y2={$tableOrigin.y} />
      <line x1={$canvasSize.w} y1="0" x2={$canvasSize.w - $tableOrigin.x} y2={$tableOrigin.y} />
      <line x1="0" y1={$canvasSize.h} x2={$tableOrigin.x} y2={$canvasSize.h - $tableOrigin.y} />
      <line x1={$canvasSize.w} y1={$canvasSize.h} x2={$canvasSize.w - $tableOrigin.x} y2={$canvasSize.h - $tableOrigin.y} />
    </g>
    <!-- Minor grid (half-step between diamonds) -->
    <g stroke="#2a2a2a" stroke-width="0.18" stroke-dasharray="0.25 0.22">
      {#each Array.from({ length: 8 }, (_, i) => i) as i}
        <line
          x1={$tableOrigin.x + ($diagram.table.width / 16) * (2 * i + 1)}
          y1={$tableOrigin.y}
          x2={$tableOrigin.x + ($diagram.table.width / 16) * (2 * i + 1)}
          y2={$tableOrigin.y + $diagram.table.height}
        />
      {/each}
      {#each Array.from({ length: 4 }, (_, i) => i) as i}
        <line
          x1={$tableOrigin.x}
          y1={$tableOrigin.y + ($diagram.table.height / 8) * (2 * i + 1)}
          x2={$tableOrigin.x + $diagram.table.width}
          y2={$tableOrigin.y + ($diagram.table.height / 8) * (2 * i + 1)}
        />
      {/each}
    </g>
    <!-- Major grid (at diamond positions) -->
    <g stroke="#1f1f1f" stroke-width="0.38" stroke-dasharray="0.85 0.7">
      {#each Array.from({ length: 7 }, (_, i) => i + 1) as i}
        <line
          x1={$tableOrigin.x + ($diagram.table.width / 8) * i}
          y1={$tableOrigin.y}
          x2={$tableOrigin.x + ($diagram.table.width / 8) * i}
          y2={$tableOrigin.y + $diagram.table.height}
        />
      {/each}
      {#each Array.from({ length: 3 }, (_, i) => i + 1) as i}
        <line
          x1={$tableOrigin.x}
          y1={$tableOrigin.y + ($diagram.table.height / 4) * i}
          x2={$tableOrigin.x + $diagram.table.width}
          y2={$tableOrigin.y + ($diagram.table.height / 4) * i}
        />
      {/each}
    </g>
    <!-- Diamond markers -->
    {#each Array.from({ length: 7 }, (_, i) => i + 1) as i}
      <circle
        cx={$tableOrigin.x + ($diagram.table.width / 8) * i}
        cy={$tableOrigin.y / 2}
        r="0.5"
        fill="#111"
      />
      <circle
        cx={$tableOrigin.x + ($diagram.table.width / 8) * i}
        cy={$tableOrigin.y + $diagram.table.height + $tableOrigin.y / 2}
        r="0.5"
        fill="#111"
      />
    {/each}
    {#each Array.from({ length: 3 }, (_, i) => i + 1) as i}
      <circle
        cx={$tableOrigin.x / 2}
        cy={$tableOrigin.y + ($diagram.table.height / 4) * i}
        r="0.5"
        fill="#111"
      />
      <circle
        cx={$tableOrigin.x + $diagram.table.width + $tableOrigin.x / 2}
        cy={$tableOrigin.y + ($diagram.table.height / 4) * i}
        r="0.5"
        fill="#111"
      />
    {/each}

    <!-- Arrows -->
    {#each $diagram.arrows as a}
      <line
        x1={$tableOrigin.x + a.from[0]}
        y1={$tableOrigin.y + a.from[1]}
        x2={$tableOrigin.x + a.to[0]}
        y2={$tableOrigin.y + a.to[1]}
        stroke={a.color || "#ffeb3b"}
        stroke-width="0.9"
        stroke-dasharray={a.style === "dashed" ? "1.5 1" : "none"}
      />
    {/each}

    <!-- Balls -->
    {#each $diagram.balls as b (b.id)}
      <g
        class="ball"
        class:selected={$selectedBallId === b.id}
        on:mousedown={(e) => onBallMouseDown(e, b.id, b.x, b.y)}
      >
        <circle
          cx={$tableOrigin.x + b.x}
          cy={$tableOrigin.y + b.y}
          r={(b.radius ?? 4.0)}
          fill={b.color}
          stroke={b.stroke ?? "#000"}
          stroke-width="0.8"
        />
        {#if b.label}
          <text
            x={$tableOrigin.x + b.x}
            y={$tableOrigin.y + b.y + 1}
            text-anchor="middle"
            font-size="2.2"
            fill="#111"
            style="user-select:none;pointer-events:none;font-weight:600"
          >{b.label}</text>
        {/if}
        {#if $selectedBallId === b.id}
          <circle
            cx={$tableOrigin.x + b.x}
            cy={$tableOrigin.y + b.y}
            r={(b.radius ?? 4.0) + 0.8}
            fill="none"
            stroke="#4aa3ff"
            stroke-width="0.4"
            stroke-dasharray="1 0.6"
          />
        {/if}
      </g>
    {/each}
  </svg>
</div>

<style>
  .wrap {
    flex: 1;
    display: flex;
    flex-direction: column;
    padding: 12px;
    overflow: hidden;
  }
  .hint {
    font-size: 11px;
    color: var(--text-dim);
    margin-bottom: 6px;
    height: 30px;
    display: flex;
    align-items: center;
  }
  svg {
    flex: 1;
    width: 100%;
    height: 100%;
    background: #16161a;
    border: 1px solid var(--border);
    border-radius: 8px;
  }
  .ball { cursor: grab; }
  .ball:active { cursor: grabbing; }
</style>
