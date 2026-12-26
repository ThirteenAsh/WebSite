<script setup lang="ts">
import {
  nextTick,
  ref,
  shallowRef,
  useId,
  onMounted,
  onBeforeUnmount,
} from "vue";
import Icon from "./Icon.vue";
import { MdPreview } from "md-editor-v3";
import {
  palettes,
  sanitizeArticle,
  sanitizeDiagram,
} from "../lib/articleMarkdown";
import ImageViewer from "./ImageViewer.vue";

const props = withDefaults(
  defineProps<{
    source: string;
    previewTheme?: string;
    codeTheme?: keyof typeof palettes;
  }>(),
  { previewTheme: "default", codeTheme: "github" },
);
const root = document.documentElement;
const theme = ref<"light" | "dark">(
  root.dataset.theme === "dark" ? "dark" : "light",
);
const observer = new MutationObserver(() => {
  theme.value = root.dataset.theme === "dark" ? "dark" : "light";
});
onMounted(() =>
  observer.observe(root, { attributes: true, attributeFilter: ["data-theme"] }),
);
onBeforeUnmount(() => observer.disconnect());
const body = ref<HTMLElement>();
const viewer = ref<InstanceType<typeof ImageViewer>>();
const images = ref<string[]>([]);
let targets: HTMLImageElement[] = [];
const catalogId = useId();
const catalog = ref<HTMLElement>();
const expanded = ref(false);
const headings = shallowRef<HTMLElement[]>([]);

function dismissCatalog(event: PointerEvent) {
  if (expanded.value && !catalog.value?.contains(event.target as Node))
    expanded.value = false;
}
onMounted(() => document.addEventListener("pointerdown", dismissCatalog));
onBeforeUnmount(() =>
  document.removeEventListener("pointerdown", dismissCatalog),
);

function jumpTo(heading: HTMLElement) {
  expanded.value = false;
  for (
    let parent = heading.parentElement;
    parent && parent !== body.value;
    parent = parent.parentElement
  ) {
    if (parent instanceof HTMLDetailsElement) parent.open = true;
  }
  heading.tabIndex = -1;
  heading.focus({ preventScroll: true });
  heading.scrollIntoView({ block: "start" });
}

async function indexContent() {
  await nextTick();
  headings.value = Array.from(
    body.value?.querySelectorAll<HTMLElement>("h1,h2,h3,h4,h5,h6") ?? [],
  ).filter((heading) => heading.textContent?.trim());
  images.value = [];
  targets = body.value
    ? Array.from(body.value.querySelectorAll("img")).filter(
        (img) =>
          (img.currentSrc || img.getAttribute("src")?.trim()) &&
          !img.closest("a"),
      )
    : [];
  for (const [index, img] of targets.entries()) {
    img.classList.add("markdown-image-preview");
    img.tabIndex = 0;
    img.setAttribute("role", "button");
    img.setAttribute(
      "aria-label",
      img.alt.trim() ? `查看图片：${img.alt}` : `查看第 ${index + 1} 张图片`,
    );
  }
}

async function openImage(event: MouseEvent | KeyboardEvent) {
  const img = event.target;
  if (!(img instanceof HTMLImageElement)) return;
  const index = targets.indexOf(img);
  if (index === -1) return;
  event.preventDefault();
  images.value = targets.map((target) => target.currentSrc || target.src);
  await nextTick();
  if (targets[index] === img) void viewer.value?.open(index, img);
}
</script>

<template>
  <Teleport v-if="headings.length" to="#article-navigation">
    <aside ref="catalog" class="catalog-column">
      <nav
        aria-label="文章目录"
        class="article-catalog"
        @keydown.esc="expanded = false"
      >
        <button
          type="button"
          class="catalog-trigger"
          :aria-expanded="expanded"
          :aria-controls="catalogId"
          @click="expanded = !expanded"
        >
          <Icon name="menu" :size="16" />目录
        </button>
        <div :id="catalogId" class="catalog-panel" :inert="!expanded">
          <div class="catalog-clip">
            <div class="catalog-list">
              <button
                v-for="(heading, index) in headings"
                :key="index"
                type="button"
                :style="{
                  paddingInlineStart:
                    (Number(heading.tagName[1]) - 1) * 12 + 10 + 'px',
                }"
                @click="jumpTo(heading)"
              >
                {{ heading.textContent }}
              </button>
            </div>
          </div>
        </div>
      </nav>
    </aside>
  </Teleport>
  <div
    ref="body"
    class="article-body"
    @click="openImage"
    @keydown.enter.space="openImage"
  >
    <component :is="'style'">{{ palettes[props.codeTheme][theme] }}</component>
    <MdPreview
      :model-value="props.source"
      :theme="theme"
      :preview-theme="props.previewTheme"
      :code-theme="props.codeTheme"
      no-img-zoom-in
      no-echarts
      :sanitize="sanitizeArticle"
      :sanitize-mermaid="sanitizeDiagram"
      @on-remount="indexContent"
    />
  </div>
  <ImageViewer ref="viewer" :images="images" />
</template>

<style scoped>
.article-body :deep(:is(h1, h2, h3, h4, h5, h6)) {
  scroll-margin-top: 104px;
}

@media (width < 1160px) {
  .catalog-column {
    position: relative;
    z-index: 2;
  }
  .catalog-panel {
    position: absolute;
    top: calc(100% + 6px);
    left: 0;
    width: min(320px, calc(100vw - 84px));
    background: var(--paper);
    border-radius: 10px;
    box-shadow: 0 4px 18px #291e1226;
    overflow: hidden;
  }
  .catalog-panel .catalog-list {
    border: 0;
    overscroll-behavior: contain;
  }
  .catalog-panel .catalog-list button {
    padding-block: 11px;
    padding-right: 12px;
  }
}
.article-catalog {
  font-size: 14px;
  color: var(--muted);
}
.article-catalog button {
  background: transparent;
  border: 0;
  color: inherit;
  text-align: left;
}
.article-catalog .catalog-trigger {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 6px 0;
  font-weight: 700;
  color: var(--ink);
}
.catalog-trigger::after {
  content: "";
  width: 6px;
  height: 6px;
  border-right: 1.5px solid;
  border-bottom: 1.5px solid;
  transform: rotate(-45deg);
}
.catalog-trigger[aria-expanded="true"]::after {
  transform: rotate(45deg) translateY(-2px);
}
.catalog-panel {
  display: grid;
  grid-template-rows: 0fr;
  opacity: 0;
  visibility: hidden;
}
.catalog-panel:not([inert]) {
  grid-template-rows: 1fr;
  opacity: 1;
  visibility: visible;
}
@media (prefers-reduced-motion: no-preference) {
  .catalog-trigger::after {
    transition: transform 200ms ease;
  }
  .catalog-panel {
    transition:
      grid-template-rows 220ms ease,
      opacity 160ms ease,
      visibility 220ms;
  }
}
.catalog-clip {
  min-height: 0;
  overflow: clip;
}
.catalog-list {
  border-left: 2px solid var(--line);
  max-height: 60dvh;
  overflow: auto;
}
.catalog-list button {
  width: 100%;
  padding: 6px 2px;
  overflow-wrap: anywhere;
  line-height: 1.5;
}
.article-catalog button:hover {
  color: var(--accent);
}
@media (min-width: 1160px) {
  .catalog-column {
    position: absolute;
    top: 32px;
    bottom: 0;
    left: calc(50% - 50vw + 32px);
    width: min(320px, 50vw - 468px);
  }
  .article-catalog {
    position: sticky;
    top: 28px;
  }
  .catalog-list {
    max-height: calc(100dvh - 105px);
  }
}
.article-body :deep(.md-editor) {
  background: transparent;
  color: inherit;
}
.article-body :deep(.md-editor-preview-wrapper) {
  padding: 0;
}
.article-body :deep(.md-editor-preview) {
  overflow-wrap: anywhere;
}
.article-body :deep(.markdown-image-preview) {
  cursor: zoom-in;
}
.article-body :deep(.markdown-image-preview:focus-visible) {
  outline: 2px solid var(--accent);
  outline-offset: 3px;
}
</style>
