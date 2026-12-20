<script setup lang="ts">
import { computed, nextTick, ref } from "vue";
import type { SiteSettings } from "../lib/types";
import { renderMarkdown } from "../lib/markdown";

const props = defineProps<{ settings: SiteSettings }>();
const dialog = ref<HTMLDialogElement>();
const opened = ref(false);
const closing = ref(false);
const colors = [
  "#51dbff",
  "#6ecaff",
  "#99beff",
  "#fffc72",
  "#ee98ff",
  "#7ae7ff",
  "#ffadce",
];
function createSparks() {
  // 在左上、右下两角交替闪烁，每轮沿相邻两条边随机取点。
  const start = Math.floor(Math.random() * 4);
  const margin = window.innerWidth < 600 ? 6 : 14;
  return Array.from({ length: 14 }, (_, i) => {
    const corner = (start + i) % 4;
    const along = Math.random() * 26;
    const offset = Math.random() * margin - 2;
    const x = corner < 2 ? -offset : along;
    const y = corner < 2 ? along : -offset * 0.6;
    const delay = 130 + i * 150;
    return {
      left: (corner % 2 ? 100 - x : x) + "%",
      top: (corner % 2 ? 100 - y : y) + "%",
      width: 7 + Math.random() * 4 + "%",
      background: colors[Math.floor(Math.random() * colors.length)],
      animationDelay: delay + "ms",
      animationDuration:
        Math.min(920 + Math.random() * 400, 3000 - delay) + "ms",
    };
  });
}
const sparks = ref<ReturnType<typeof createSparks>>([]);
const body = computed(() => {
  const { profile_body, about, intro, name } = props.settings;
  return renderMarkdown(
    profile_body?.trim() ? profile_body : about || intro || name,
  );
});

async function open() {
  sparks.value = createSparks();
  closing.value = false;
  opened.value = true;
  await nextTick();
  dialog.value?.showModal();
}

async function close() {
  const modal = dialog.value;
  if (!modal?.open || closing.value) return;
  closing.value = true;
  await nextTick();
  // 只等弹窗自身退场，避免等待循环播放的彩带和星光。
  await Promise.allSettled(modal.getAnimations().map((a) => a.finished));
  modal.close();
}
</script>

<template>
  <button class="letter-trigger" aria-haspopup="dialog" @click="open">
    <span>单击打开简介</span>
    <svg aria-hidden="true" width="26" height="26" viewBox="0 0 32 32">
      <g transform="rotate(-13 16 16)" stroke-linejoin="round">
        <rect
          x="3"
          y="9"
          width="24"
          height="17"
          rx="3"
          fill="#62d9ef"
          stroke="#4164bc"
          stroke-width="1.8"
        />
        <path d="M4 23L15 15L26 24" fill="#ffa3ae" />
        <path
          d="M4 10L15 20L26 10Z"
          fill="#fff4cf"
          stroke="#4164bc"
          stroke-width="1.8"
        />
      </g>
      <path
        d="M24 1L26 7L32 9L26 11L24 17L22 11L16 9L22 7Z"
        fill="#ffce41"
        stroke="#f38444"
      />
    </svg>
  </button>
  <Teleport to="body">
    <dialog
      ref="dialog"
      class="letter-dialog"
      aria-labelledby="letter-title"
      :class="{ closing }"
      @cancel.prevent="close"
      @click.self="close"
      @close="opened = false"
    >
      <div class="sky" v-if="opened" aria-hidden="true">
        <i
          v-for="n in 54"
          :key="n"
          :style="{
            left: ((n * 37.73) % 100) + '%',
            top: ((n * n * 7.31) % 100) + '%',
            width: 3 + (n % 6) + 'px',
            animationDelay: -n * 0.94 + 's',
            animationDuration: 4.8 + (n % 5) * 0.96 + 's',
          }"
        ></i>
      </div>
      <div class="stage" v-if="opened">
        <svg class="streamers" aria-hidden="true" viewBox="0 0 1260 746">
          <defs>
            <linearGradient id="ribbon">
              <stop stop-color="#ff9888" />
              <stop offset=".46" stop-color="#f57267" />
              <stop offset="1" stop-color="#b94f4c" />
            </linearGradient>
            <!-- 沿彩带中心线揭开整个图层，折面与正面共用同一绘制进度。 -->
            <mask
              id="right-ribbon-reveal"
              maskUnits="userSpaceOnUse"
              x="920"
              y="240"
              width="370"
              height="260"
            >
              <path
                class="ribbon-trace"
                d="M938 479 Q1012 426 1096 413 L1143 404 L1147 389 L1112 365 L1112 338 L1148 282 L1220 304 L1272 326"
                pathLength="1"
                fill="none"
                stroke="white"
                stroke-width="54"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </mask>
          </defs>
          <path
            class="left"
            fill="url(#ribbon)"
            d="M0 700Q103 617 187 690L239 684Q187 611 179 507L192 500Q285 568 405 575L405 609Q267 590 204 545Q209 622 267 699L186 707Q96 641 7 715Z"
          />
          <g class="right" mask="url(#right-ribbon-reveal)">
            <path
              fill="#fa8071"
              d="M953 465Q1025 405 1097 403L1135 394L1137 382L1097 367L1094 337L1122 292Q1129 263 1145 270L1235 297L1260 325L1203 317L1200 307L1170 298L1134 338L1127 364L1157 392L1150 414Q1061 424 1024 458Z"
            />
            <path fill="#bd544e" d="M1200 307L1235 297L1260 325L1203 317Z" />
          </g>
        </svg>
        <svg class="postcard" aria-hidden="true" viewBox="0 0 440 470">
          <path
            fill="#ffe783"
            stroke="#66c9df"
            stroke-width="13"
            stroke-linejoin="round"
            d="M369 173L389 210L434 218L403 251L407 294L367 275L329 296L333 251L302 220L347 212Z"
          />
          <path
            fill="#d887c4"
            d="M370 194L383 220L412 225L391 245L395 274L368 261L342 276L347 243L327 225L357 220Z"
          />
          <rect
            x="7"
            y="7"
            width="350"
            height="450"
            fill="#fff"
            stroke="#85a2d8"
            stroke-width="9"
          />
          <rect
            x="25"
            y="25"
            width="306"
            height="411"
            fill="#8de4ef"
            stroke="#ff98b4"
            stroke-width="11"
            stroke-dasharray="98 12"
          />
          <path
            d="M134 101L319 28L219 140L320 100L228 218"
            fill="none"
            stroke="#ffe967"
            stroke-width="32"
            stroke-linejoin="round"
          />
          <path d="M154 174Q240 360 326 246V418L200 360Z" fill="#fface0" />
          <path
            d="M312 40L128 209L324 138"
            fill="none"
            stroke="white"
            opacity=".6"
            stroke-width="13"
          />
        </svg>
        <article class="letter">
          <button
            class="close"
            autofocus
            aria-label="关闭个人简介"
            @click="close"
          >
            <svg viewBox="0 0 68 66" aria-hidden="true">
              <path
                fill="#9bbaff"
                d="M1 40 4 21Q7 12 19 6L37 1Q47 0 55 10L66 24Q69 30 64 39L55 53Q51 59 40 61L24 65Q20 66 14 60L2 48Z"
              />
              <path
                fill="#ffce46"
                d="M8 42Q3 29 12 16Q21 3 39 4Q55 5 60 22Q65 37 52 50Q39 60 22 56Q12 53 8 42Z"
              />
              <path
                fill="#245ccc"
                d="M13 22 20 14 33 25 47 13 54 21 41 33 51 44 46 49 33 39 20 49 13 42 25 32Z"
              />
              <path stroke="#245ccc" stroke-width="2" d="M14 45l3 4" />
            </svg>
          </button>
          <h2 id="letter-title">
            {{ settings.profile_title?.trim() || "个人简介" }}
          </h2>
          <div class="copy" tabindex="0" v-html="body"></div>
        </article>
        <i
          v-for="(spark, i) in sparks"
          :key="i"
          class="spark"
          aria-hidden="true"
          :style="spark"
        ></i>
      </div>
    </dialog>
  </Teleport>
</template>

<style scoped>
.letter-trigger {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  background: none;
  border: 0;
  padding: 5px 0;
  translate: 0 1px;
  font-size: 14px;
  line-height: 1;
  font-weight: 800;
  white-space: nowrap;
}
.letter-trigger span {
  background: linear-gradient(
    100deg,
    #e44e32,
    #d54881 16%,
    #8754d3 30%,
    #2467ca 42%,
    #00877d 56%,
    #e44e32,
    #d54881,
    #8754d3
  );
  background-size: 175% 100%;
  background-clip: text;
  color: transparent;
  transition: background-position 0.36s ease-out;
}
.letter-trigger:is(:hover, :focus-visible) span {
  background-position: 100% 50%;
}
:global([data-theme="dark"]) .letter-trigger span {
  filter: brightness(1.65);
}
.letter-trigger svg {
  transition: transform 0.25s;
}
.letter-trigger:is(:hover, :focus-visible) svg {
  transform: translateY(-3px) rotate(12deg);
}
:global(html:has(.letter-dialog[open])) {
  overflow: hidden;
  background: #22232e;
}
.letter-dialog {
  --enter: cubic-bezier(0.18, 0.78, 0.26, 1);
  --exit: cubic-bezier(0.48, 0, 0.76, 0.35);
  position: fixed;
  inset: 0;
  margin: auto;
  padding: 0;
  width: 100%;
  height: 100%;
  max-width: none;
  max-height: none;
  overflow: hidden;
  overscroll-behavior: contain;
  border: 0;
  background: transparent;
  color: #315bc1;
  color-scheme: light;
}
.letter-dialog[open] {
  display: grid;
  place-items: center;
}
.letter-dialog::backdrop {
  background:
    radial-gradient(ellipse at 55% 92%, #343546cf, #151620ed 80%),
    radial-gradient(#15162440 1px, transparent 1.6px) 0 0/5px 5px;
  animation: appear 0.11s var(--enter) both;
}
.letter-dialog.closing,
.letter-dialog.closing::backdrop {
  animation: disappear 0.18s var(--exit) both;
}
.closing .stage {
  scale: 0.88;
  transition: scale 0.18s var(--exit);
}
.closing .postcard {
  translate: -26% 0;
  rotate: -10deg;
  transition:
    translate 0.16s ease-in,
    rotate 0.16s ease-in;
}
.closing .streamers {
  scale: 0.52 1;
  transition: scale 0.16s ease-in;
}
.stage {
  position: relative;
  width: min(550px, 51dvh, 92vw);
  aspect-ratio: 550/746;
  container-type: inline-size;
  animation: unfold 0.195s var(--enter) both;
}
.streamers,
.postcard,
.spark,
.sky,
.sky i {
  position: absolute;
  pointer-events: none;
}
.streamers {
  width: 229%;
  height: 100%;
  left: -70%;
  max-width: none;
  overflow: visible;
}
.left,
.right {
  transform-box: fill-box;
}
.left {
  transform-origin: right center;
  animation:
    draw 429ms var(--enter) both,
    flutter 3.6s 468ms ease-in-out infinite;
}
.right {
  transform-origin: left bottom;
  animation: flutter 4.3s 589ms ease-in-out infinite reverse;
}
.ribbon-trace {
  stroke-dasharray: 1 2;
  animation: unroll 290ms 299ms cubic-bezier(0.25, 0.48, 0.52, 1) backwards;
}
.postcard {
  width: 80%;
  top: 25%;
  left: 45%;
  transform: rotate(11deg);
  animation: fan 0.23s var(--enter) both;
  filter: drop-shadow(0.8cqw 1.4cqw 0 #11183057);
}
.letter {
  position: absolute;
  inset: 0;
  background: #fcfcf8 url(../assets/profile-paper.svg) center/cover;
  box-shadow: 3.4cqw 1.6cqw 0 #25345e40;
  overflow: hidden;
  border-radius: 2px;
}
.close {
  position: absolute;
  top: 2.4%;
  right: 4%;
  width: 12%;
  aspect-ratio: 1;
  border: 0;
  padding: 0;
  background: transparent;
  transition: transform 0.2s;
}
.close svg {
  display: block;
  width: 100%;
}
.close:hover {
  transform: scale(1.08) rotate(9deg);
}
.letter h2,
.copy {
  position: absolute;
  text-align: left;
  animation: appear 0.105s 0.045s ease-out both;
}
.letter h2 {
  inset: 11% 13% auto;
  height: 11%;
  display: grid;
  place-items: center;
  text-align: center;
  font-size: 6.4cqw;
  font-weight: 900;
  line-height: 1.1;
  letter-spacing: 0.03em;
  overflow-wrap: anywhere;
  text-wrap: balance;
}
.copy {
  inset: 27% 12% 8% 14%;
  padding-right: 2%;
  overflow: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
  scrollbar-color: #b4caf3 transparent;
  font-size: max(15px, 3.65cqw);
  line-height: 1.36;
  font-weight: 600;
  overflow-wrap: anywhere;
}
.copy :deep(p) {
  margin: 0 0 0.55em;
}
.copy :deep(a) {
  text-decoration: underline;
  text-underline-offset: 0.15em;
}
.copy :deep(img) {
  max-width: 100%;
  height: auto;
}
.copy :deep(pre) {
  overflow: auto;
  background: #eaf3ff;
  padding: 0.5em;
}
.copy :deep(blockquote) {
  border-left: 3px solid #ffc64d;
  padding-left: 0.7em;
}
.copy :deep(ul),
.copy :deep(ol) {
  padding-left: 1.4em;
}
.copy :deep(table) {
  border-collapse: collapse;
}
.copy :deep(:is(td, th)) {
  border: 1px solid #bdceee;
  padding: 0.25em;
}
.sky {
  inset: 0;
}
.sky i {
  aspect-ratio: 1;
  background:
    radial-gradient(ellipse 14% 50%, white, transparent),
    radial-gradient(ellipse 50% 14%, white, transparent);
  filter: drop-shadow(0 0 3px white);
  animation: glint ease-in-out infinite;
}
.spark {
  translate: -50% -50%;
  aspect-ratio: 1;
  clip-path: polygon(
    47% 3%,
    53% 3%,
    58% 11%,
    65% 35%,
    91% 43%,
    98% 48%,
    98% 52%,
    90% 57%,
    65% 64%,
    57% 90%,
    53% 97%,
    47% 97%,
    42% 89%,
    35% 65%,
    9% 58%,
    2% 53%,
    2% 47%,
    11% 42%,
    35% 35%,
    42% 11%
  );
  animation: twinkle cubic-bezier(0.33, 0, 0.24, 1) both;
}
.spark:nth-child(even) {
  rotate: -15deg;
}
@keyframes disappear {
  to {
    opacity: 0;
  }
}
@keyframes flutter {
  25% {
    transform: rotate(1.25deg) skewY(0.7deg);
  }
  75% {
    transform: rotate(-1.25deg) skewY(-0.7deg);
  }
}
@keyframes glint {
  0%,
  42%,
  100% {
    opacity: 0;
    transform: scale(0.4);
  }
  18% {
    opacity: 1;
    transform: scale(1.2);
  }
}
@keyframes appear {
  from {
    opacity: 0;
  }
}
@keyframes unfold {
  0% {
    opacity: 0;
    transform: scale(0.93);
  }
  20% {
    opacity: 1;
  }
  100% {
    transform: scale(1);
  }
}
@keyframes fan {
  from {
    transform: translateX(-23%) rotate(2deg);
  }
}
@keyframes draw {
  from {
    clip-path: inset(0 100% 0 0);
  }
  to {
    clip-path: inset(0);
  }
}
@keyframes unroll {
  from {
    stroke-dashoffset: 1.06;
  }
  to {
    stroke-dashoffset: 0;
  }
}
@keyframes twinkle {
  0%,
  100% {
    opacity: 0;
    transform: scale(0);
  }
  38% {
    opacity: 1;
    transform: scale(1);
  }
}
@media (max-aspect-ratio: 4/5), (max-height: 600px) {
  .stage {
    width: min(66dvh, 84vw, 550px);
  }
  .copy {
    left: 9%;
    right: 7%;
  }
}
@media (prefers-reduced-motion: reduce) {
  .letter-dialog,
  .letter-dialog::backdrop,
  .letter-dialog * {
    animation: none !important;
    transition: none !important;
  }
  .sky,
  .spark {
    display: none;
  }
}
</style>
