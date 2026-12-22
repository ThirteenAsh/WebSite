<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref } from "vue";
const stage = ref<HTMLElement>();
const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
const mobile = window.matchMedia(
  "(max-width: 700px), (pointer: coarse) and (max-width: 960px)",
);
const looping = ref(mobile.matches && !reduced.matches);
function changeMode() {
  looping.value = mobile.matches && !reduced.matches;
  schedule();
}
let frame = 0;
function update() {
  frame = 0;
  const el = stage.value;
  if (!el) return;
  if (looping.value) {
    // 从页底反算位移，记录数量变化时两个图案依然能在末尾完整露出。
    const root = document.documentElement;
    const remaining = root.scrollHeight - root.clientHeight - window.scrollY;
    el.style.setProperty("--travel", -remaining * 0.65 + "px");
    return;
  }
  const { top, width, height } = el.getBoundingClientRect();
  const distance = top + height / 2 - window.innerHeight / 2;
  // 两条带子沿各自的斜轴移动，卷回页面时沿原路径返回。
  const offset = Math.max(-0.25 * width, Math.min(0.5 * width, distance * 0.9));
  el.style.setProperty("--travel", (reduced.matches ? 0 : offset) + "px");
}
function schedule() {
  if (!frame) frame = requestAnimationFrame(update);
}
const observer = new ResizeObserver(schedule);
onMounted(() => {
  update();
  if (stage.value) observer.observe(stage.value);
  window.addEventListener("scroll", schedule, { passive: true });
  window.addEventListener("resize", schedule);
  reduced.addEventListener("change", changeMode);
  mobile.addEventListener("change", changeMode);
});
onBeforeUnmount(() => {
  observer.disconnect();
  window.removeEventListener("scroll", schedule);
  window.removeEventListener("resize", schedule);
  reduced.removeEventListener("change", changeMode);
  mobile.removeEventListener("change", changeMode);
  cancelAnimationFrame(frame);
});
</script>
<template>
  <div class="outro" ref="stage" aria-hidden="true" :class="{ looping }">
    <div
      v-for="side in ['back', 'front']"
      :key="side"
      class="axis"
      :class="side"
    >
      <div class="tape">
        <div class="repeat" v-for="copy in looping ? 3 : 1" :key="copy">
          <span v-for="n in looping ? 1 : 3" :key="'left' + n">{{
            side === "back" ? "TIMELINE" : "MEMORIES"
          }}</span>
          <img
            :src="
              side === 'back'
                ? '/timeline/cat-sock.svg'
                : '/timeline/hello-kitty.png'
            "
            alt=""
          />
          <span v-for="n in looping ? 1 : 3" :key="'right' + n">{{
            side === "back" ? "MEMORIES" : "TIMELINE"
          }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
<style scoped>
.outro {
  --band: clamp(84px, 13vw, 30svh);
  --travel: 0px;
  position: relative;
  margin: clamp(32px, 7svh, 84px) calc(50% - 50vw) 9svh;
  height: calc(var(--band) * 1.72 + 11vw);
  overflow: clip;
  pointer-events: none;
}
.axis {
  position: absolute;
  left: 50%;
  top: 50%;
}
.back {
  transform: translateY(calc(var(--band) * -0.33)) rotate(-4deg);
}
.front {
  transform: translateY(calc(var(--band) * 0.33)) rotate(6deg);
}
.tape {
  position: absolute;
  display: flex;
  align-items: center;
  width: max-content;
  height: var(--band);
  color: var(--bg);
  background: var(--ink);
  font:
    400 calc(var(--band) * 0.88)/1 Anton,
    Impact,
    sans-serif;
  letter-spacing: -0.025em;
  will-change: transform;
}
.repeat {
  height: 100%;
  display: flex;
  align-items: center;
  gap: 0.14em;
}
.front img {
  width: 1.14em;
  height: 0.88em;
  object-fit: contain;
  /* 仅在脸部内部衬白，保留胡须周围的透明区域。 */
  background: radial-gradient(ellipse 30% 28% at 50% 55%, white 99%, transparent 100%);
}
.back img {
  height: 0.95em;
  width: 0.76em;
  transform: translateY(-9%) rotate(10deg);
}
.back .tape {
  transform: translate3d(calc(-50% + 5vw + var(--travel)), -50%, 0);
}
.front .tape {
  transform: translate3d(calc(-50% - 5vw - var(--travel)), -50%, 0);
}
/* 仅随滚动移动，每跨过一段就切回相同的图文位置。 */
.looping .repeat {
  min-width: 110vw;
  justify-content: space-around;
  padding-inline: 0.07em;
}
.looping .tape {
  --period: calc(100% / 3);
  --shift: mod(var(--travel), var(--period));
}
.looping .back .tape {
  transform: translate3d(calc(-50% + 18vw - var(--shift)), -50%, 0);
}
.looping .front .tape {
  transform: translate3d(calc(-50% - 18vw + var(--shift)), -50%, 0);
}
@media (prefers-reduced-motion: reduce) {
  .tape {
    will-change: auto;
  }
}
</style>
