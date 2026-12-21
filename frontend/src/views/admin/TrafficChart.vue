<script setup lang="ts">
import { computed, ref, watch } from "vue";
const props = defineProps<{
  points: { label: string; pv: number; uv: number }[];
}>();
const selected = ref<number>();
watch(
  () => props.points.length,
  () => (selected.value = undefined),
);
const peak = computed(() => Math.max(1, ...props.points.map((p) => p.pv)));
const ceiling = computed(() => {
  const unit = 10 ** Math.max(0, Math.floor(Math.log10(peak.value / 4)));
  return Math.ceil(peak.value / 4 / unit) * unit * 4;
});
const lines = [
  { key: "pv", name: "浏览量 PV", color: "#e95732" },
  { key: "uv", name: "访客 UV", color: "#326ca6" },
] as const;
function x(i: number) {
  return props.points.length === 1 ? 50 : (i * 100) / (props.points.length - 1);
}
function y(n: number) {
  return 100 - (100 * n) / ceiling.value;
}
function path(key: "pv" | "uv") {
  return props.points.map((p, i) => x(i) + "," + y(p[key])).join(" ");
}
function move(e: PointerEvent) {
  const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
  selected.value = Math.max(
    0,
    Math.min(
      props.points.length - 1,
      Math.round(
        ((e.clientX - rect.left) / rect.width) * (props.points.length - 1),
      ),
    ),
  );
}
const tip = computed(() =>
  selected.value === undefined ? undefined : props.points[selected.value],
);
const labels = computed(() =>
  Array.from({ length: Math.min(props.points.length, 7) }, (_, i) =>
    Math.round(
      (i * (props.points.length - 1)) /
        Math.min(6, Math.max(props.points.length - 1, 1)),
    ),
  ),
);
</script>
<template>
  <div class="legend">
    <span v-for="l of lines" :key="l.key"
      ><i :style="{ background: l.color }" />{{ l.name }}</span
    >
  </div>
  <div
    class="plot"
    @pointermove="move"
    @pointerdown="move"
    @pointerleave="selected = undefined"
  >
    <div
      v-for="n in 5"
      :key="n"
      class="gridline"
      :style="{ top: (n - 1) * 25 + '%' }"
    >
      <span>{{ (ceiling * (5 - n)) / 4 }}</span>
    </div>
    <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
      <defs>
        <linearGradient id="pv-fill" x2="0" y2="1">
          <stop stop-color="#ff9c63" stop-opacity=".38" />
          <stop offset="1" stop-color="#ff9c63" stop-opacity=".02" />
        </linearGradient>
      </defs>
      <polygon
        v-if="points.length > 1"
        :points="'0,100 ' + path('pv') + ' 100,100'"
        fill="url(#pv-fill)"
      />
      <polyline
        v-for="l of lines"
        :key="l.key"
        :points="path(l.key)"
        :stroke="l.color"
        :stroke-width="l.key === 'pv' ? 3 : 2"
        fill="none"
        vector-effect="non-scaling-stroke"
        stroke-linejoin="round"
      />
    </svg>
    <template v-for="(p, i) in points" :key="i">
      <template v-if="points.length <= 12 || i === selected">
        <i
          v-for="l of lines"
          :key="l.key"
          class="dot"
          :style="{
            left: x(i) + '%',
            top: y(p[l.key]) + '%',
            borderColor: l.color,
          }"
        />
      </template>
      <span
        v-if="labels.includes(i)"
        class="label"
        :style="{ left: x(i) + '%' }"
        >{{ p.label }}</span
      >
    </template>
    <div
      v-if="tip && selected !== undefined"
      class="cursor"
      :style="{ left: x(selected) + '%' }"
    >
      <div class="tip" :class="{ reverse: x(selected) > 52 }">
        {{ tip.label }}<br />PV　{{ tip.pv }}<br />UV　{{ tip.uv }}
      </div>
    </div>
    <div class="sr-only">
      <p v-for="p in points" :key="p.label">
        {{ p.label }} 浏览 {{ p.pv }} 次，访客 {{ p.uv }} 位
      </p>
    </div>
  </div>
</template>
<style scoped>
.legend {
  display: flex;
  gap: 18px;
  margin: 14px 0 26px;
  font-size: 12px;
  color: var(--muted);
}
.legend i {
  display: inline-block;
  width: 14px;
  height: 4px;
  border-radius: 3px;
  margin: 0 6px 3px 0;
}
.plot {
  height: 202px;
  position: relative;
  margin: 0 20px 34px 45px;
  cursor: crosshair;
  color: var(--muted);
  font: 11px monospace;
}
svg,
.gridline,
.dot,
.label,
.cursor,
.tip {
  position: absolute;
}
svg {
  inset: 0;
  width: 100%;
  height: 100%;
  overflow: visible;
}
.gridline {
  width: 100%;
  border-top: 1px dashed var(--line);
}
.gridline span {
  position: absolute;
  right: calc(100% + 10px);
  transform: translateY(-50%);
}
.dot {
  width: 8px;
  height: 8px;
  background: var(--paper);
  border: 2px solid;
  border-radius: 50%;
  transform: translate(-50%, -50%);
}
.label {
  top: calc(100% + 13px);
  transform: translateX(-50%);
  white-space: nowrap;
}
.cursor {
  top: 0;
  height: 100%;
  border-left: 1px dashed var(--ink);
  pointer-events: none;
}
.tip {
  top: 16px;
  left: 8px;
  white-space: nowrap;
  background: var(--ink);
  color: var(--paper);
  border-radius: 7px;
  padding: 9px 13px;
  line-height: 1.7;
}
.reverse {
  left: auto;
  right: 8px;
}
</style>
