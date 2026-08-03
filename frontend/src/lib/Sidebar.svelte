<script lang="ts">
  import { diagram, selectedBallId, addBallAtCenter, removeBall, updateBall, applyThreeBallPreset, applyFourBallPreset } from "./diagram";

  $: balls = $diagram.balls;
  $: selected = balls.find((b) => b.id === $selectedBallId);

  const num = (e: Event) => +(e.currentTarget as HTMLInputElement).value;
  const str = (e: Event) => (e.currentTarget as HTMLInputElement).value;

  function setSelected(field: string, value: any) {
    if (!selected) return;
    updateBall(selected.id, { [field]: value } as any);
  }

  function setTable(field: "width" | "height" | "cushion", v: number) {
    diagram.update((d) => {
      (d.table as any)[field] = v;
      return d;
    });
  }

  function pickBall(id: string) { selectedBallId.set(id); }
  function deleteSelected() { if (selected) removeBall(selected.id); }

  // Diamond coordinate system for humans:
  //   origin = bottom-left of the table
  //   1 unit = 1 diamond (table is 8 wide × 4 tall)
  // Internal storage stays in cm with top-left origin.
  $: dxStep = $diagram.table.width / 8;    // cm per diamond, x axis
  $: dyStep = $diagram.table.height / 4;   // cm per diamond, y axis

  const toDX = (cmX: number) => cmX / dxStep;
  const toDY = (cmY: number) => ($diagram.table.height - cmY) / dyStep;
  const fromDX = (d: number) => d * dxStep;
  const fromDY = (d: number) => $diagram.table.height - d * dyStep;
  const fmt = (n: number) => (Math.round(n * 100) / 100).toString();
</script>

<aside>
  <section>
    <h3>Preset</h3>
    <div class="preset-row">
      <button on:click={applyThreeBallPreset}>3구</button>
      <button on:click={applyFourBallPreset}>4구</button>
    </div>
  </section>

  <hr />

  <section>
    <h3>Table</h3>
    <div class="row">
      <label>Width</label>
      <input type="number" value={$diagram.table.width} on:input={(e) => setTable("width", num(e))} />
      <span class="unit">cm</span>
    </div>
    <div class="row">
      <label>Height</label>
      <input type="number" value={$diagram.table.height} on:input={(e) => setTable("height", num(e))} />
      <span class="unit">cm</span>
    </div>
    <div class="row">
      <label>Cushion</label>
      <input type="number" value={$diagram.table.cushion} on:input={(e) => setTable("cushion", num(e))} />
      <span class="unit">cm</span>
    </div>
  </section>

  <hr />

  <section>
    <div class="section-head">
      <h3>Balls ({balls.length})</h3>
      <button on:click={addBallAtCenter}>+ Add</button>
    </div>
    <ul class="ball-list">
      {#each balls as b (b.id)}
        <li class:active={$selectedBallId === b.id} on:click={() => pickBall(b.id)}>
          <span class="swatch" style="background:{b.color}"></span>
          <span class="coords">{fmt(toDX(b.x))}, {fmt(toDY(b.y))}</span>
          <span class="lbl">{b.label || ""}</span>
        </li>
      {/each}
    </ul>
  </section>

  {#if selected}
    <hr />
    <section>
      <h3>Selected ball</h3>
      <div class="row">
        <label>X</label>
        <input type="number" step="0.1" min="0" max="8"
          value={fmt(toDX(selected.x))}
          on:input={(e) => setSelected("x", fromDX(num(e)))} />
        <label>Y</label>
        <input type="number" step="0.1" min="0" max="4"
          value={fmt(toDY(selected.y))}
          on:input={(e) => setSelected("y", fromDY(num(e)))} />
      </div>
      <div class="row hint">좌하단=(0,0), 다이아몬드 1칸=1</div>
      <div class="row">
        <label>Color</label>
        <input type="color" value={selected.color} on:input={(e) => setSelected("color", str(e))} />
        <input type="text" value={selected.color} on:input={(e) => setSelected("color", str(e))} />
      </div>
      <div class="row">
        <label>Label</label>
        <input type="text" value={selected.label} on:input={(e) => setSelected("label", str(e))} />
      </div>
      <div class="row">
        <label>Radius</label>
        <input type="number" step="0.1" value={selected.radius ?? 4.0}
          on:input={(e) => setSelected("radius", num(e))} />
        <span class="unit">cm</span>
      </div>
      <div class="row">
        <button class="danger" on:click={deleteSelected}>Delete ball</button>
      </div>
    </section>
  {/if}
</aside>

<style>
  aside {
    width: 280px;
    background: var(--panel);
    border-right: 1px solid var(--border);
    padding: 14px;
    overflow-y: auto;
  }
  h3 { font-size: 12px; text-transform: uppercase; letter-spacing: 0.05em; color: var(--text-dim); margin: 0 0 8px; }
  .section-head { display: flex; align-items: center; justify-content: space-between; }
  .preset-row { display: flex; gap: 8px; }
  .preset-row button { flex: 1; padding: 6px 0; }
  .row { display: flex; align-items: center; gap: 6px; margin: 6px 0; }
  .row label { min-width: 56px; }
  .unit { color: var(--text-dim); font-size: 11px; }

  .ball-list { list-style: none; padding: 0; margin: 0; }
  .ball-list li {
    display: grid;
    grid-template-columns: 14px 1fr auto;
    align-items: center;
    gap: 8px;
    padding: 6px 8px;
    border-radius: 4px;
    cursor: pointer;
    font-size: 12px;
  }
  .ball-list li:hover { background: var(--panel-2); }
  .ball-list li.active { background: rgba(74, 163, 255, 0.18); outline: 1px solid var(--accent); }
  .row.hint { font-size: 10px; color: var(--text-dim); margin-top: -2px; padding-left: 2px; }
  .swatch { width: 14px; height: 14px; border-radius: 50%; border: 1px solid #222; }
  .coords { color: var(--text-dim); font-family: ui-monospace, monospace; }
  .lbl { color: var(--text); }
</style>
