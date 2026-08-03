<script lang="ts">
  import { diagram } from "./diagram";
  import { project } from "../../wailsjs/go/models";
  import {
    ExportPNG, ExportPDF, ExportSVG,
    SaveProject, LoadProject,
  } from "../../wailsjs/go/main/App";

  let busy = "";

  async function run(label: string, fn: () => Promise<any>) {
    busy = label;
    try { await fn(); } catch (e) { console.error(e); }
    finally { busy = ""; }
  }

  function setTitle(e: Event) {
    diagram.update((d) => {
      d.title = (e.currentTarget as HTMLInputElement).value;
      return d;
    });
  }
</script>

<header>
  <div class="title-group">
    <strong>Billiards Diagram</strong>
    <input
      type="text"
      placeholder="(diagram title — optional)"
      value={$diagram.title}
      on:input={setTitle}
    />
  </div>

  <div class="spacer" />

  <button on:click={() => run("Loading…", async () => {
    const d = await LoadProject();
    if (d && d.table) diagram.set(new project.Diagram(d));
  })}>Open</button>
  <button on:click={() => run("Saving…", () => SaveProject($diagram))}>Save</button>

  <span class="divider"></span>

  <button on:click={() => run("Exporting…", () => ExportPNG($diagram, 150))}>PNG</button>
  <button on:click={() => run("Exporting…", () => ExportPDF($diagram))}>PDF</button>
  <button on:click={() => run("Exporting…", () => ExportSVG($diagram))}>SVG</button>

  <span class="status">{busy}</span>
</header>

<style>
  header {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 8px 14px;
    border-bottom: 1px solid var(--border);
    background: var(--panel);
  }
  .title-group { display: flex; align-items: center; gap: 10px; }
  .title-group input { width: 280px; }
  .spacer { flex: 1; }
  .divider {
    width: 1px; height: 22px; background: var(--border); margin: 0 6px;
  }
  .status {
    margin-left: 8px;
    font-size: 11px;
    color: var(--text-dim);
    min-width: 80px;
  }
</style>
