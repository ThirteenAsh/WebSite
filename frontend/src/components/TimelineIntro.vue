<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref, watch } from "vue";
import "@fontsource/anton/latin-400.css";
const props = defineProps<{
  images: string[];
  heading?: string;
  description?: string;
  titleFirst?: string;
  titleSecond?: string;
  scrollHint?: string;
}>();
const lines = computed(() => [
  props.titleFirst || "PIECES OF",
  props.titleSecond || "MY TIMELINE",
]);
const characters = computed(() => lines.value.map((line) => Array.from(line)));
const headline = ref<HTMLElement>();
const sizeObserver = new ResizeObserver(() => {
  const title = headline.value;
  if (!title || !title.offsetWidth) return;
  const scale = Math.min(
    1,
    (document.documentElement.clientWidth * 0.94) / title.offsetWidth,
  );
  title.style.setProperty("--fit", String(scale));
});
const active = ref(false);
const bands = [
  ["CHAPTERS", 6, 29, -1, 0],
  ["ADVENTURES", 20, 24, 1, 16],
  ["MEMORIES", 20, 4, -1, -14],
  ["MOMENTS", 20, 24, 1, 24],
  ["STORIES", 27, 4, -1, -5],
] as const;
const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
let touchY = 0;
function scroll() {
  active.value = window.scrollY > 0;
}
function intercept(event: Event, down: boolean) {
  if (event.defaultPrevented || reduced.matches || window.scrollY > 0) return;
  if (!down) {
    active.value = false;
    return;
  }
  if (active.value || !event.cancelable) return;
  // 只消费触发开场的这一次输入，后续滚动直接交给浏览器。
  event.preventDefault();
  active.value = true;
}
function wheel(event: WheelEvent) {
  if (!event.ctrlKey && event.deltaY !== 0) intercept(event, event.deltaY > 0);
}
function startTouch(event: TouchEvent) {
  touchY = event.touches[0]?.clientY ?? 0;
}
function moveTouch(event: TouchEvent) {
  const finger = event.touches[0];
  if (finger && event.touches.length === 1)
    intercept(event, finger.clientY < touchY);
}
function keydown(event: KeyboardEvent) {
  if (event.ctrlKey || event.altKey || event.metaKey || event.shiftKey) return;
  if (
    event.target instanceof Element &&
    event.target.closest("button,input,textarea,select,[contenteditable]")
  )
    return;
  if (["ArrowDown", "PageDown", " "].includes(event.key))
    intercept(event, true);
}
// 只有开场尚未触发时才需要取消默认滚动。进场后让浏览器直接合成滚动。
function bindGestures() {
  window.removeEventListener("wheel", wheel);
  window.removeEventListener("touchmove", moveTouch);
  window.addEventListener("wheel", wheel, { passive: active.value });
  window.addEventListener("touchmove", moveTouch, { passive: active.value });
}
watch(active, bindGestures);
onMounted(() => {
  scroll();
  if (headline.value) sizeObserver.observe(headline.value);
  sizeObserver.observe(document.documentElement);
  window.addEventListener("scroll", scroll, { passive: true });
  bindGestures();
  window.addEventListener("touchstart", startTouch, { passive: true });
  window.addEventListener("keydown", keydown);
});
onBeforeUnmount(() => {
  sizeObserver.disconnect();
  window.removeEventListener("scroll", scroll);
  window.removeEventListener("wheel", wheel);
  window.removeEventListener("touchstart", startTouch);
  window.removeEventListener("touchmove", moveTouch);
  window.removeEventListener("keydown", keydown);
});
</script>
<template>
  <div class="intro" :class="{ active }">
    <section>
      <h1
        ref="headline"
        :aria-label="lines.join(' ')"
        :class="{ cjk: /[\u3400-\u9fff]/u.test(lines.join('')) }"
      >
        <span v-for="(line, row) in characters" :key="row" aria-hidden="true"
          ><i
            v-for="(letter, index) in line"
            :key="index"
            :style="{
              '--step':
                (row ? line.length - 1 - index : index) *
                Math.min(1, 10 / Math.max(1, line.length - 1)),
            }"
            >{{ letter }}</i
          ></span
        >
      </h1>
      <button
        type="button"
        class="switch"
        aria-label="切换时间线开场动画"
        :aria-pressed="active"
        @click="active = !active"
      ></button>
      <div class="strips" aria-hidden="true">
        <div
          class="strip"
          v-for="([word, angle, mobile, direction, offset], i) in bands"
          :key="word"
          :style="{
            '--angle': angle + 'deg',
            '--mobile': mobile + 'deg',
            '--dir': direction,
            '--offset': offset + 'vw',
            '--row': i - 2,
            '--wait': (i === 0 ? 210 : 95 + i * 20) + 'ms',
          }"
        >
          <div class="ribbon">
            <span v-for="n in 2" :key="'before' + n">{{ word }}</span>
            <img
              v-if="i === 1 || i === 2"
              :src="images[i - 1]"
              decoding="async"
              alt=""
            />
            <img v-else class="spark" src="/claude-color.svg" alt="" />
            <span v-for="n in 2" :key="n">{{ word }}</span>
          </div>
        </div>
      </div>
      <div class="caption">
        <strong v-if="heading">{{ heading }}</strong>
        <p v-if="description">{{ description }}</p>
      </div>
      <div class="hint">
        {{ scrollHint || "向下滚动" }}
        <svg width="16" height="20" viewBox="0 0 16 20">
          <path
            d="M8 1v17m-6-6 6 6 6-6"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          />
        </svg>
      </div>
    </section>
  </div>
</template>
<style scoped>
.intro {
  width: 100vw;
  margin-left: calc(50% - 50vw);
  --size: min(15.6vw, 19svh);
  --knob: min(10vw, 14svh);
  --ease: cubic-bezier(0.17, 0.82, 0.23, 1);
  --exit: 700ms;
  --reveal: calc(var(--exit) * 0.7);
}
section {
  position: relative;
  height: calc(100svh - 100px);
  min-height: 300px;
  overflow: hidden;
  isolation: isolate;
  color: var(--ink);
}
h1 {
  position: absolute;
  top: 46%;
  left: 50%;
  transform: translate(-50%, -86%) scale(var(--fit, 1));
  width: max-content;
  text-align: center;
  margin: 0;
  font:
    400 var(--size)/1.09 Anton,
    Impact,
    sans-serif;
  letter-spacing: -0.025em;
}
h1 span {
  display: block;
  overflow: hidden;
  white-space: pre;
}
h1.cjk {
  font-weight: 800;
}
i {
  display: inline-block;
  font-style: normal;
  transition: transform 640ms cubic-bezier(0.19, 0.87, 0.26, 1)
    calc(var(--reveal) + var(--step) * 28ms);
}
.active i {
  transform: translateY(110%);
  transition: transform 340ms cubic-bezier(0.55, 0, 0.9, 0.4)
    calc(var(--step) * 14ms);
}
.switch {
  position: absolute;
  left: 50%;
  top: 50%;
  transform: translate(-50%, -50%);
  width: calc(var(--knob) * 2.22);
  padding: calc(var(--knob) * 0.115);
  background: var(--bg);
  cursor: pointer;
  border: 0;
  appearance: none;
  border-radius: 99vw;
  box-shadow:
    0 4px 10px #351a0b18,
    0 calc(var(--knob) * 0.1) calc(var(--knob) * 0.26) #351a0b30,
    inset 0 2px 5px #50290916;
  z-index: 2;
  transition: box-shadow 0.3s;
}
.switch::before {
  content: "";
  display: block;
  width: var(--knob);
  aspect-ratio: 1;
  border-radius: 50%;
  background: #3475ff;
  box-shadow: 0 3px 9px #23140824;
  transition:
    transform 0.34s var(--ease),
    background 0.12s;
}
.active .switch::before {
  transform: translateX(99%);
  background: #0c0;
}
.switch:active {
  box-shadow:
    0 2px 8px #351a0b24,
    inset 0 2px 5px #50290916;
}
.caption,
.hint {
  position: absolute;
  left: 50%;
  transform: translateX(-50%);
  text-align: center;
  white-space: nowrap;
}
.caption {
  top: 76%;
  transform: translate(-50%, -50%);
  white-space: normal;
  width: min(92%, 680px);
  overflow-wrap: anywhere;
  line-height: 1.4;
  text-wrap: balance;
  font-size: 14px;
  transition:
    opacity 450ms ease-out var(--reveal),
    translate 620ms var(--ease) var(--reveal);
}
.caption strong {
  font-size: 20px;
  letter-spacing: 0.15em;
}
.caption p {
  margin: 8px 0;
}
.active .caption {
  opacity: 0;
  translate: 0 20px;
  transition:
    opacity 0.18s,
    translate 0.35s;
}
.hint {
  bottom: 6%;
  display: flex;
  align-items: center;
  gap: 10px;
  font-weight: 700;
  font-size: 13px;
  padding: 8px 16px;
  background: var(--bg);
  border-radius: 40px;
  z-index: 2;
}
.strips {
  position: absolute;
  inset: 0;
  --height: max(12vw, 16svh);
  pointer-events: none;
}
.strip {
  position: absolute;
  left: 50%;
  top: calc(50% + var(--row) * var(--height) * 1.02);
  transform: rotate(var(--angle));
}
.ribbon {
  position: absolute;
  will-change: transform;
  display: flex;
  align-items: center;
  gap: 0.19em;
  height: var(--height);
  background: var(--ink);
  color: var(--bg);
  font:
    400 calc(var(--height) * 0.95)/1 Anton,
    Impact,
    sans-serif;
  transform: translate(
    calc(-50% + var(--offset) + var(--dir) * (50% + 60vmax)),
    -50%
  );
  transition: transform var(--exit) cubic-bezier(0.45, 0, 0.7, 1);
}
.active .ribbon {
  transform: translate(calc(-50% + var(--offset)), -50%);
  transition: transform 1.22s cubic-bezier(0.12, 0.74, 0.17, 1) var(--wait);
}
.ribbon img {
  width: 0.92em;
  height: 0.92em;
  object-fit: cover;
}
.ribbon .spark {
  width: 0.8em;
  height: 0.8em;
}
@media (max-width: 700px) {
  .intro {
    --size: min(18vw, 17svh);
    --knob: min(18vw, 14svh);
  }
  section {
    height: calc(100svh - 82px);
  }
  h1 {
    top: 45%;
    transform: translate(-50%, -92%) scale(var(--fit, 1));
  }
  .caption {
    top: 72%;
    font-size: 13px;
  }
  .strips {
    --height: max(14svh, 15vw);
  }
  .strip {
    transform: rotate(var(--mobile));
  }
  .strip:nth-child(3) .ribbon {
    --offset: -30vw;
  }
}
@media (prefers-reduced-motion: reduce) {
  .intro {
    height: auto;
  }
  .strips {
    display: none;
  }
  .active i,
  .active .caption {
    transform: none;
    opacity: 1;
    translate: none;
  }
  .active .caption {
    transform: translate(-50%, -50%);
  }
}
</style>
