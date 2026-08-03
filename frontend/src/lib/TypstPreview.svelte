<script lang="ts">
  import { previewUri, rendering, renderError, forceRender } from "./diagram";
</script>

<div class="wrap">
  <div class="bar">
    <span>미리보기</span>
    <span class="status">
      {#if $rendering}렌더링 중…{:else if $renderError}<span class="err">오류</span>{:else}완료{/if}
    </span>
    <button on:click={forceRender}>새로고침</button>
  </div>
  <div class="frame">
    {#if $renderError}
      <pre class="err">{$renderError}</pre>
    {:else if $previewUri}
      <img src={$previewUri} alt="diagram" />
    {:else}
      <div class="placeholder">— 미리보기 없음 —</div>
    {/if}
  </div>
</div>

<style>
  .wrap {
    flex: 1;
    display: flex;
    flex-direction: column;
    padding: 12px;
    overflow: hidden;
    border-left: 1px solid var(--border);
  }
  .bar {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 6px;
    font-size: 12px;
    color: var(--text-dim);
    height: 30px;
  }
  .bar .status { margin-left: auto; }
  .bar .err { color: var(--danger); }
  .frame {
    flex: 1;
    background: #16161a;
    border: 1px solid var(--border);
    border-radius: 8px;
    overflow: auto;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 12px;
  }
  .frame img {
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.4);
  }
  .placeholder { color: var(--text-dim); font-size: 12px; }
  pre.err {
    color: var(--danger);
    font-size: 11px;
    white-space: pre-wrap;
    text-align: left;
    width: 100%;
  }
</style>
