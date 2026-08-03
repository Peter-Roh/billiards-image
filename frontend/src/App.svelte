<script lang="ts">
  import { onMount } from "svelte";
  import Toolbar from "./lib/Toolbar.svelte";
  import Sidebar from "./lib/Sidebar.svelte";
  import EditCanvas from "./lib/EditCanvas.svelte";
  import TypstPreview from "./lib/TypstPreview.svelte";
  import { loadDefault, forceRender } from "./lib/diagram";

  onMount(async () => {
    await loadDefault();
    forceRender();
  });
</script>

<main>
  <Toolbar />
  <div class="body">
    <Sidebar />
    <div class="panes">
      <EditCanvas />
      <TypstPreview />
    </div>
  </div>
</main>

<style>
  main {
    display: flex;
    flex-direction: column;
    height: 100vh;
  }
  .body {
    flex: 1;
    display: flex;
    min-height: 0;
  }
  .panes {
    flex: 1;
    display: flex;
    min-width: 0;
  }
</style>
