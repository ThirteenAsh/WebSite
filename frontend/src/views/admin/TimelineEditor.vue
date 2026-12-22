<script setup lang="ts">
import { computed, onMounted, ref, nextTick } from "vue";
import { onBeforeRouteLeave } from "vue-router";
import { api, errorMessage, notify } from "../../lib/api";
import { confirmAction } from "../../lib/dialogs";
import type { TimelineEntry, TimelinePage } from "../../lib/types";
import ImageField from "../../components/ImageField.vue";
import Icon from "../../components/Icon.vue";

const page = ref<TimelinePage>({
  titleFirst: "",
  titleSecond: "",
  scrollHint: "",
  filmEnabled: false,
  heading: "",
  description: "",
  entries: [],
});
const entries = computed(() => page.value.entries);
const selected = ref<TimelineEntry>();
const index = computed(() =>
  entries.value.findIndex((item) => item === selected.value),
);
const original = ref("");
const busy = ref(true);
const error = ref("");
const list = ref<HTMLOListElement>();
const periodField = ref<HTMLInputElement>();
const dragged = ref(-1);
const target = ref(-1);

async function load() {
  busy.value = true;
  error.value = "";
  try {
    page.value = await api<TimelinePage>("/timeline");
    selected.value = entries.value[0];
    original.value = JSON.stringify(page.value);
  } catch (e) {
    error.value = errorMessage(e);
  } finally {
    busy.value = false;
  }
}
onMounted(load);

async function add() {
  entries.value.push({
    period: "",
    title: "",
    body: "",
    first: "",
    second: "",
  });
  selected.value = entries.value.at(-1);
  await nextTick();
  if (list.value) list.value.scrollTop = list.value.scrollHeight;
  periodField.value?.focus();
}
function move(from: number, to: number) {
  if (from < 0 || to < 0 || to >= entries.value.length || from === to) return;
  const [item] = entries.value.splice(from, 1);
  if (item) entries.value.splice(to, 0, item);
}
function startDrag(event: PointerEvent, i: number) {
  if (!event.isPrimary || event.button !== 0 || busy.value) return;
  const handle = event.currentTarget as HTMLElement;
  handle.setPointerCapture(event.pointerId);
  dragged.value = target.value = i;
}
function drag(event: PointerEvent) {
  const rows = list.value;
  if (dragged.value < 0 || !rows || !event.isPrimary) return;
  const { top, bottom } = rows.getBoundingClientRect();
  if (event.clientY < top + 22) rows.scrollTop -= 14;
  if (event.clientY > bottom - 22) rows.scrollTop += 14;
  const row = Array.from(rows.children).findIndex(
    (child) => child.getBoundingClientRect().bottom > event.clientY,
  );
  target.value = row === -1 ? entries.value.length - 1 : row;
}
function endDrag(commit: boolean) {
  if (commit) move(dragged.value, target.value);
  dragged.value = target.value = -1;
}
async function remove() {
  if (
    await confirmAction("保存后，这条记录将从公开时间线移除。", {
      title: "删除记录？",
      confirmText: "删除",
      tone: "danger",
    })
  ) {
    const i = index.value;
    entries.value.splice(i, 1);
    selected.value = entries.value[i] ?? entries.value[i - 1];
  }
}
async function save() {
  const invalid = entries.value.find(
    (item) => !item.period.trim() || !item.title.trim(),
  );
  if (invalid) {
    selected.value = invalid;
    await nextTick();
    periodField.value?.form?.reportValidity();
    return;
  }
  busy.value = true;
  const body = JSON.stringify(page.value);
  try {
    await api("/admin/timeline", { method: "PUT", body });
    original.value = body;
    notify("时间线已保存");
  } catch (e) {
    notify(errorMessage(e), "error");
  } finally {
    busy.value = false;
  }
}
onBeforeRouteLeave(
  () =>
    !original.value ||
    JSON.stringify(page.value) === original.value ||
    confirmAction("未保存的时间线修改将丢失。", {
      title: "离开编辑页？",
      confirmText: "离开",
    }),
);
</script>
<template>
  <form @submit.prevent="save">
    <div class="admin-page-heading">
      <div>
        <p class="eyebrow">TIMELINE</p>
        <h1>时间线管理</h1>
        <p>拖动左侧记录调整顺序，保存后公开生效。</p>
      </div>
      <button class="btn primary" :disabled="busy || !!error">
        保存时间线
      </button>
    </div>
    <div v-if="error" class="error-panel">
      {{ error }}
      <button class="text-link" type="button" @click="load">重试</button>
    </div>
    <fieldset v-else :disabled="busy">
      <aside class="admin-panel">
        <button
          type="button"
          class="intro-link"
          :class="{ chosen: !selected }"
          @click="selected = undefined"
        >
          <Icon name="settings" :size="17" />开场文案与效果<Icon
            name="right"
            :size="16"
          />
        </button>
        <header>
          <strong>记录顺序</strong><small>{{ entries.length }} 条</small>
        </header>
        <ol ref="list" aria-label="记录顺序">
          <li
            v-for="(item, i) in entries"
            :key="i"
            :class="{
              chosen: item === selected,
              dragging: dragged === i,
              before: i === target && dragged > i,
              after: i === target && dragged < i,
            }"
          >
            <span
              class="handle"
              title="拖动排序"
              @pointerdown="startDrag($event, i)"
              @pointermove="drag"
              @pointerup="endDrag(true)"
              @lostpointercapture="endDrag(false)"
              @pointercancel="endDrag(false)"
              ><Icon name="grip"
            /></span>
            <button
              type="button"
              class="record"
              :aria-pressed="selected === item"
              @click="selected = item"
            >
              <small>{{ String(i + 1).padStart(2, "0") }}</small>
              <span
                ><b>{{ item.period || "未填写时间" }}</b
                ><span>{{ item.title || "未命名记录" }}</span></span
              >
            </button>
          </li>
        </ol>
        <button class="btn secondary" type="button" @click="add">
          <Icon name="plus" />新增记录
        </button>
      </aside>
      <section v-if="selected" class="admin-panel">
        <header>
          <strong>记录 {{ index + 1 }}</strong>
          <button
            type="button"
            class="icon-btn"
            aria-label="上移"
            :disabled="index === 0"
            @click="move(index, index - 1)"
          >
            <Icon name="up" />
          </button>
          <button
            type="button"
            class="icon-btn"
            aria-label="下移"
            :disabled="index === entries.length - 1"
            @click="move(index, index + 1)"
          >
            <Icon name="down" />
          </button>
          <button type="button" class="text-link" @click="remove">删除</button>
        </header>
        <label
          >时间<input
            ref="periodField"
            required
            maxlength="60"
            v-model.trim="selected.period"
            placeholder="2006 – 2008"
        /></label>
        <label
          >标题<input required maxlength="100" v-model.trim="selected.title"
        /></label>
        <label
          >内容<textarea
            rows="5"
            maxlength="3000"
            v-model="selected.body"
          ></textarea>
        </label>
        <div class="pictures" :key="index">
          <ImageField label="图片一" v-model="selected.first" />
          <ImageField label="图片二" v-model="selected.second" />
        </div>
      </section>
      <section v-else class="admin-panel">
        <header><strong>开场文案与效果</strong></header>
        <div class="pictures">
          <label
            >大标题第一行<input
              maxlength="24"
              v-model.trim="page.titleFirst"
              placeholder="PIECES OF"
          /></label>
          <label
            >大标题第二行<input
              maxlength="24"
              v-model.trim="page.titleSecond"
              placeholder="MY TIMELINE"
          /></label>
        </div>
        <label
          >开场标题<input
            maxlength="20"
            v-model.trim="page.heading"
            placeholder="时间线"
        /></label>
        <label
          >开场说明<input
            maxlength="60"
            v-model.trim="page.description"
            placeholder="把那些值得记住的瞬间，按时光串起来。"
        /></label>
        <label
          >滚动提示<input
            maxlength="16"
            v-model.trim="page.scrollHint"
            placeholder="向下滚动"
        /></label>
        <div class="preview">
          <b
            >{{ page.titleFirst || "PIECES OF" }}<br />{{
              page.titleSecond || "MY TIMELINE"
            }}</b
          >
          <strong>{{ page.heading }}</strong>
          <p>{{ page.description }}</p>
          <small>{{ page.scrollHint || "向下滚动" }} ↓</small>
        </div>
        <div>
          <label class="film-toggle">
            <input type="checkbox" role="switch" v-model="page.filmEnabled" />
            电影胶卷效果
          </label>
          <p class="muted">
            开启后，胶卷会随机展示时间线照片。关闭后显示原来的英文字带。
          </p>
        </div>
      </section>
    </fieldset>
  </form>
</template>
<style scoped>
fieldset {
  display: grid;
  grid-template-columns: minmax(235px, 30%) minmax(0, 1fr);
  gap: 22px;
  align-items: start;
  border: 0;
  min-width: 0;
  margin: 0;
  padding: 0;
}
aside,
section {
  display: grid;
  gap: 18px;
  min-width: 0;
  padding: clamp(16px, 2vw, 28px);
}
aside {
  gap: 12px;
  padding: 16px;
  grid-template-columns: minmax(0, 1fr);
}
header,
.intro-link,
li,
.record {
  display: flex;
  align-items: center;
  gap: 10px;
}
header strong {
  margin-right: auto;
}
header .text-link {
  color: var(--danger);
}
small {
  color: var(--muted);
  font-size: 12px;
}
.intro-link,
li {
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  position: relative;
}
.intro-link {
  font-weight: 700;
  padding: 12px;
  margin-bottom: 8px;
}
.intro-link :last-child {
  margin-left: auto;
  margin-right: 0;
}
ol {
  list-style: none;
  padding: 2px;
  margin: 0;
  overflow: auto;
  max-height: 55svh;
  overscroll-behavior: contain;
}
li {
  gap: 0;
}
li + li {
  margin-top: 8px;
}
.chosen {
  border-color: var(--ink);
  background: color-mix(in srgb, var(--yellow) 34%, var(--paper));
}
li:hover,
.intro-link:hover {
  border-color: var(--ink);
}
.handle {
  cursor: grab;
  touch-action: none;
  user-select: none;
  display: grid;
  place-items: center;
  align-self: stretch;
  padding: 6px;
  color: var(--muted);
}
.dragging {
  opacity: 0.5;
}
.dragging .handle {
  cursor: grabbing;
}
.before {
  box-shadow: 0 -3px var(--accent);
}
.after {
  box-shadow: 0 3px var(--accent);
}
.record {
  flex: 1;
  border: 0;
  background: transparent;
  color: inherit;
  cursor: pointer;
  text-align: left;
  min-width: 0;
  padding: 12px 8px 12px 0;
}
.record > span {
  min-width: 0;
  display: grid;
  font-size: 13px;
  gap: 3px;
}
.record b,
.record span span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.record b {
  font-size: 15px;
}
label {
  display: grid;
  gap: 6px;
  font-weight: 600;
  min-width: 0;
}
.film-toggle {
  display: flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
  margin-bottom: 8px;
}
.film-toggle input[type="checkbox"] {
  appearance: none;
  width: 42px;
  height: 24px;
  border: 1.5px solid var(--ink);
  border-radius: 20px;
  background: var(--chip);
  display: flex;
  align-items: center;
  justify-content: flex-start;
  padding: 2px;
  margin: 0;
}
.film-toggle input[type="checkbox"]:checked {
  background: var(--yellow);
}
.film-toggle input[type="checkbox"]::before {
  content: "";
  width: 16px;
  height: 16px;
  background: var(--ink);
  border-radius: 50%;
  transform: none;
  border: 0;
  transition: transform 0.2s;
}
.film-toggle input[type="checkbox"]:checked::before {
  transform: translateX(19px);
}
.pictures {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(190px, 100%), 1fr));
  gap: 16px;
}
.preview {
  text-align: center;
  background: var(--bg);
  padding: 36px 12px;
  border-radius: 12px;
  overflow-wrap: anywhere;
}
.preview b {
  display: block;
  font-size: clamp(24px, 3vw, 40px);
  line-height: 1.1;
  margin-bottom: 20px;
}
.preview small {
  display: block;
  margin-top: 16px;
}
.preview strong {
  font-size: 20px;
  letter-spacing: 0.15em;
}
.preview p {
  margin: 8px 0 0;
  font-size: 14px;
}
@media (max-width: 760px) {
  fieldset {
    grid-template-columns: minmax(0, 1fr);
    gap: 14px;
  }
  ol {
    max-height: 24svh;
  }
}
</style>
