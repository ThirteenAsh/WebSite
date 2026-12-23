<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref, watch } from "vue";
import "@fontsource/anton/latin-400.css";
const props = defineProps<{
  images: string[];
  filmEnabled?: boolean;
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
const words = ["CHAPTERS", "ADVENTURES", "MEMORIES", "MOMENTS", "STORIES"];
const bands = [
  [6, 29, -1, 0],
  [20, 24, 1, 16],
  [20, 4, -1, -14],
  [20, 24, 1, 24],
  [27, 4, -1, -5],
] as const;
// 每次进入页面洗牌一次。优先填充中间可见的画格，滚动和回退不换图。
const frames = computed(() => {
  const pool: string[] = [];
  const rows = bands.map(() => Array<string>(13).fill(""));
  for (const col of [6, 5, 7, 4, 8, 3, 9, 2, 10, 1, 11, 0, 12]) {
    rows.forEach((row, i) => {
      if (props.images.length && (col + i * 2) % 7 !== 0) {
        const neighbor = row[col < 6 ? col + 1 : col - 1];
        if (!pool.length) pool.push(...props.images);
        let pick = Math.floor(Math.random() * pool.length);
        if (pool[pick] === neighbor) pick = (pick + 1) % pool.length;
        const [url] = pool.splice(pick, 1);
        if (url && url !== neighbor) row[col] = url;
      }
    });
  }
  return rows;
});
// 优先解码首屏中央的照片，复用胶卷已有的 img 元素，不重复发起请求。
const film = ref<HTMLElement>();
onMounted(() => {
  if (!props.filmEnabled || !film.value) return;
  const seen = new Set<string>();
  const photos = Array.from(film.value.querySelectorAll("img"));
  for (const photo of photos) {
    if (seen.has(photo.src)) continue;
    seen.add(photo.src);
    void photo.decode().catch(() => {});
  }
});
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
      <div class="strips" ref="film" aria-hidden="true">
        <div
          class="strip"
          v-for="([angle, mobile, direction, offset], i) in bands"
          :key="i"
          :style="{
            '--angle': angle + 'deg',
            '--mobile': mobile + 'deg',
            '--dir': direction,
            '--offset': offset + 'vw',
            '--row': i - 2,
            '--wait': (i === 0 ? 210 : 95 + i * 20) + 'ms',
          }"
        >
          <div class="ribbon" :class="filmEnabled ? 'film' : 'words'">
            <template v-if="!filmEnabled">
              <span v-for="n in 2" :key="'before' + n">{{ words[i] }}</span>
              <img
                v-if="i === 1 || i === 2"
                :src="
                  images[i - 1] ||
                  (i === 1 ? '/avatar.jpg' : '/timeline/kite.svg')
                "
                decoding="async"
                alt=""
              />
              <img v-else class="spark" src="/claude-color.svg" alt="" />
              <span v-for="n in 2" :key="n">{{ words[i] }}</span>
            </template>
            <template v-else>
              <div class="film-frame" v-for="(url, n) in frames[i]" :key="n">
                <img
                  v-if="url"
                  :key="url"
                  :src="url"
                  loading="eager"
                  :fetchpriority="Math.abs(n - 6) <= 3 ? 'high' : 'auto'"
                  decoding="async"
                  alt=""
                  @error="($event.target as HTMLImageElement).hidden = true"
                />
                <span v-else class="leader">{{ 9 - ((i * 13 + n) % 9) }}</span>
                <small>{{ String(i * 13 + n + 1).padStart(2, "0") }} ▸</small>
              </div>
            </template>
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
  width: max-content;
  height: var(--height);
  background: #211d19;
  box-shadow: 0 2px 8px #180e0944;
  font-size: var(--height);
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
.words {
  gap: 0.19em;
  background: var(--ink);
  color: var(--bg);
  box-shadow: none;
  font:
    400 calc(var(--height) * 0.95)/1 Anton,
    Impact,
    sans-serif;
}
.words img {
  width: 0.92em;
  height: 0.92em;
  object-fit: cover;
}
.words .spark {
  width: 0.8em;
  height: 0.8em;
}
.film::before,
.film::after {
  content: "";
  position: absolute;
  inset-inline: 0;
  height: 0.065em;
  background: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 30 13'%3E%3Crect x='7' width='16' height='13' rx='2.5' fill='%23fff1d6'/%3E%3C/svg%3E")
    repeat-x center / 0.15em 0.065em;
}
.film::before {
  top: 0.028em;
}
.film::after {
  bottom: 0.028em;
}
.film-frame {
  position: relative;
  width: 1.15em;
  height: 0.72em;
  margin-inline: 0.025em;
  background: #473629;
  border-radius: 0.018em;
}
.film-frame img {
  display: block;
  width: 100%;
  height: 100%;
  border-radius: inherit;
  object-fit: cover;
  filter: sepia(0.14) contrast(1.04);
}
.film-frame small {
  position: absolute;
  left: 3%;
  top: 100%;
  color: #ffc077;
  font: 700 0.044em/1.1 monospace;
  letter-spacing: 0.08em;
}
.leader {
  display: grid;
  place-items: center;
  height: 100%;
  border-radius: inherit;
  color: #302921;
  font:
    400 0.39em/1 Anton,
    sans-serif;
  background:
    radial-gradient(
      circle,
      transparent 40%,
      #fff6 40% 41%,
      transparent 41% 45%,
      #fff7 45% 46%,
      transparent 46%
    ),
    linear-gradient(90deg, transparent 49.7%, #30292155 50%, transparent 50.3%),
    linear-gradient(transparent 49.6%, #30292155 50%, transparent 50.4%),
    conic-gradient(from 0deg, #ad9274 65deg, #e5d1ae 66deg);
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
