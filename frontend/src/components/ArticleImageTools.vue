<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, shallowRef, watch } from "vue";
import type { ExposeParam } from "md-editor-v3";
import { notify } from "../lib/api";
import { locateImage } from "../lib/articleImages";

const props = defineProps<{
  editor?: ExposeParam;
  busy: boolean;
  source: string;
}>();
const widths = [25, 50, 75, 100];
const alignments = { left: "左对齐", center: "居中", right: "右对齐" };
const tools = ref<HTMLElement>();
let image: HTMLImageElement | undefined;
const fullscreen = shallowRef<Element | null>(null);
const width = ref("");
const align = ref("center");
const rect = shallowRef<DOMRect>();
let selection: ReturnType<typeof locateImage>;
let expected = "";
let drag: { x: number; width: number; scale: number } | undefined;
const observer = new ResizeObserver(position);

function close() {
  observer.disconnect();
  drag = undefined;
  image = undefined;
  rect.value = undefined;
  selection = undefined;
}
watch(
  () => props.source,
  (source) => {
    if (source !== expected) close();
  },
);
function images() {
  const root = props.editor?.getEditorView()?.dom.closest(".md-editor");
  return Array.from(
    root?.querySelectorAll<HTMLImageElement>(".md-editor-preview img[src]") ??
      [],
  );
}
function position() {
  if (!selection || !image) return;
  if (!image.isConnected) {
    const replacement = images()[selection.index];
    if (
      !replacement ||
      replacement.getAttribute("src") !== selection.tag.getAttribute("src")
    ) {
      close();
      return;
    }
    observer.unobserve(image);
    image = replacement;
    observer.observe(image);
  }
  const box = image.getBoundingClientRect();
  const pane = image
    .closest(".md-editor-preview-wrapper")
    ?.getBoundingClientRect();
  if (
    !box.width ||
    (pane && (box.bottom < pane.top || box.top > pane.bottom))
  ) {
    close();
    return;
  }
  rect.value = box;
}
function select(event: MouseEvent) {
  const target = event.target;
  if (!(target instanceof HTMLImageElement) || props.busy) return;
  const list = images();
  if (!list.includes(target)) return;
  event.preventDefault();
  close();
  expected =
    props.editor?.getEditorView()?.state.doc.toString() ?? props.source;
  selection = locateImage(expected, list, target);
  if (!selection) {
    notify("无法定位这张图片，请在源码中调整", "error");
    return;
  }
  fullscreen.value = document.fullscreenElement;
  image = target;
  observer.observe(image);
  observer.observe(image.closest(".md-editor-preview")!);
  width.value = target.getAttribute("width") ?? "";
  align.value = target.dataset.align || "center";
  position();
}
defineExpose({ select, position });

function apply(size: string, alignment: string) {
  const view = props.editor?.getEditorView();
  if (
    !selection ||
    !view ||
    props.busy ||
    view.state.doc.toString() !== expected
  )
    return close();
  const { tag, from, to } = selection;
  if (size) {
    tag.setAttribute("width", size);
    tag.removeAttribute("height");
  }
  tag.removeAttribute("align");
  tag.dataset.align = alignment;
  const insert = tag.outerHTML;
  width.value = size;
  align.value = alignment;
  if (expected.slice(from, to) === insert) return;
  expected = expected.slice(0, from) + insert + expected.slice(to);
  selection.to = from + insert.length;
  view.dispatch({ changes: { from, to, insert }, userEvent: "input" });
}
function start(event: PointerEvent, side: number) {
  const img = image;
  const parent = img?.closest<HTMLElement>("figure,p,li,td,div,blockquote");
  if (!img || !parent || props.busy) return;
  const style = getComputedStyle(parent);
  const total =
    parent.clientWidth -
    parseFloat(style.paddingLeft) -
    parseFloat(style.paddingRight);
  if (!total) return;
  (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
  drag = {
    x: event.clientX,
    width: (img.getBoundingClientRect().width * 100) / total,
    scale: (side * (align.value === "center" ? 200 : 100)) / total,
  };
}
function move(event: PointerEvent) {
  if (!drag || !image) return;
  const percent = Math.round(
    drag.width + (event.clientX - drag.x) * drag.scale,
  );
  width.value = Math.max(5, Math.min(100, percent)) + "%";
  image.setAttribute("width", width.value);
  image.removeAttribute("height");
  image.dataset.align = align.value;
}
function finish() {
  if (!drag) return;
  drag = undefined;
  apply(width.value, align.value);
}
function outside(event: PointerEvent) {
  if (!tools.value?.contains(event.target as Node)) close();
}
function escape(event: KeyboardEvent) {
  if (event.key === "Escape") {
    finish();
    close();
  }
}
onMounted(() => {
  document.addEventListener("fullscreenchange", close);
  window.addEventListener("scroll", position, true);
  window.addEventListener("resize", position);
  document.addEventListener("pointerdown", outside, true);
  document.addEventListener("keydown", escape);
});
onBeforeUnmount(() => {
  close();
  document.removeEventListener("fullscreenchange", close);
  window.removeEventListener("scroll", position, true);
  window.removeEventListener("resize", position);
  document.removeEventListener("pointerdown", outside, true);
  document.removeEventListener("keydown", escape);
});
</script>

<template>
  <Teleport :to="fullscreen ?? 'body'">
    <div ref="tools" class="image-tools">
      <template v-if="rect">
        <div
          class="image-outline"
          :style="{
            left: rect.left + 'px',
            top: rect.top + 'px',
            width: rect.width + 'px',
            height: rect.height + 'px',
          }"
        >
          <button
            v-for="side in [-1, 1]"
            :key="side"
            type="button"
            class="resize-grip"
            :class="{ left: side < 0 }"
            :aria-label="side < 0 ? '拖动左下角缩放' : '拖动右下角缩放'"
            @pointerdown.prevent="start($event, side)"
            @pointermove="move"
            @pointerup="finish"
            @pointercancel="finish"
            @lostpointercapture="finish"
          />
        </div>
        <div
          class="image-bar"
          role="group"
          aria-label="图片布局"
          :style="{
            left:
              'clamp(124px, ' +
              (rect.left + rect.width / 2) +
              'px, 100vw - 124px)',
            top: Math.max(6, rect.top - 82) + 'px',
          }"
        >
          <div>
            <button
              v-for="size in widths"
              :key="size"
              type="button"
              :aria-pressed="width === size + '%'"
              @click="apply(size + '%', align)"
            >
              {{ size }}%
            </button>
          </div>
          <div>
            <button
              v-for="(label, value) in alignments"
              :key="value"
              type="button"
              :aria-pressed="align === value"
              @click="apply(width, value)"
            >
              {{ label }}
            </button>
            <output>{{ width || "原宽" }}</output>
          </div>
        </div>
      </template>
    </div>
  </Teleport>
</template>

<style scoped>
.image-outline,
.image-bar {
  position: fixed;
  z-index: 10010;
}
.image-outline {
  outline: 2px solid var(--accent);
  pointer-events: none;
}
.resize-grip {
  position: absolute;
  bottom: -9px;
  right: -9px;
  width: 18px;
  height: 18px;
  border: 2px solid white;
  border-radius: 50%;
  background: var(--accent);
  pointer-events: auto;
  touch-action: none;
  cursor: nwse-resize;
  padding: 0;
}
.resize-grip.left {
  left: -9px;
  right: auto;
  cursor: nesw-resize;
}
.image-bar {
  transform: translateX(-50%);
  width: 238px;
  max-width: 96vw;
  background: var(--paper);
  color: var(--ink);
  border: 1px solid var(--line-dark);
  border-radius: 10px;
  box-shadow: 0 4px 16px #0002;
  padding: 4px;
  font-size: 13px;
}
.image-bar div {
  display: flex;
  align-items: center;
}
.image-bar button,
.image-bar output {
  flex: 1;
  padding: 5px 0;
  text-align: center;
  line-height: 20px;
  white-space: nowrap;
}
.image-bar button {
  color: inherit;
  background: none;
  border: 0;
  border-radius: 6px;
}
.image-bar button:hover {
  background: var(--chip);
}
.image-bar button[aria-pressed="true"] {
  background: var(--yellow);
  color: #29221d;
}
</style>
