<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref } from "vue";
import { api, errorMessage } from "../../lib/api";
import { showError } from "../../lib/dialogs";
import { contentPath, kindName, type Content } from "../../lib/types";
import Icon from "../../components/Icon.vue";
import TrafficChart from "./TrafficChart.vue";
import DashboardTasks from "./DashboardTasks.vue";

type Rank = Pick<Content, "id" | "kind" | "title" | "article_code"> & {
  views: number;
  exposures: number;
  github: number;
  demo: number;
  downloads: number;
  seconds: number;
  depth: number[];
  liked: number;
};
interface Traffic {
  pv: number;
  uv: number;
  active: number;
  likes: number;
  time: string;
  trend: { label: string; pv: number; uv: number }[];
  recent: {
    at: string;
    page: string;
    title: string;
    source: string;
    browser: string;
    os: string;
  }[];
  ranks: Rank[];
  groups: Record<string, Record<string, number>>;
}
const data = ref<Traffic>(),
  error = ref(""),
  days = ref(7),
  pending = ref(false);
const periods = [1, 7, 30, 90];
const alerts = ref(0);
const period = computed(() =>
  days.value === 1 ? "今日" : "近 " + days.value + " 天",
);
const names: Record<string, string> = {
  home: "首页",
  projects: "作品集",
  articles: "文章列表",
  moments: "日常列表",
  search: "站内搜索",
};
const stats = computed(
  () =>
    [
      ["今日浏览 PV", data.value?.pv, "eye", "orange"],
      ["今日访客 UV", data.value?.uv, "visitors", "yellow"],
      ["近 5 分钟活跃访客", data.value?.active, "pulse", "green"],
      ["今日新增点赞", data.value?.likes, "heart", "pink"],
    ] as const,
);
const popular = computed(
  () => data.value?.ranks.filter((r) => r.views > 0).slice(0, 10) ?? [],
);
const projects = computed(
  () => data.value?.ranks.filter((r) => r.kind === "project") ?? [],
);
const articles = computed(
  () => data.value?.ranks.filter((r) => r.kind === "article") ?? [],
);
const percent = (n: number, total: number) =>
  total ? ((n / total) * 100).toFixed(1).replace(/\.0$/, "") + "%" : "—";
const breakdowns = computed(() =>
  Object.entries({
    source: "访问来源",
    device: "设备",
    os: "操作系统",
    browser: "浏览器",
  }).map(([key, name]) => {
    const values = Object.entries(data.value?.groups[key] ?? {}).sort(
      (a, b) => b[1] - a[1],
    );
    return {
      key,
      name,
      values,
      total: values.reduce((sum, [, n]) => sum + n, 0),
    };
  }),
);
let timer = 0,
  request = 0;
function showTasks() {
  document.getElementById("tasks")?.focus();
}
async function load(period = days.value, silent = false) {
  const seq = ++request;
  pending.value = true;
  try {
    const next = await api<Traffic>("/admin/traffic?days=" + period);
    if (seq !== request) return;
    data.value = next;
    days.value = period;
    error.value = "";
  } catch (e) {
    if (seq !== request) return;
    error.value = errorMessage(e);
    if (!silent) void showError(error.value, "工作台读取失败");
  } finally {
    if (seq === request) pending.value = false;
  }
}
onMounted(() => {
  void load();
  timer = window.setInterval(() => {
    if (!document.hidden && !pending.value) void load(days.value, true);
  }, 30000);
});
onBeforeUnmount(() => {
  request++;
  clearInterval(timer);
});
</script>
<template>
  <div class="overview">
    <div class="admin-page-heading">
      <div>
        <p class="eyebrow">THIRTEENASH / OVERVIEW</p>
        <h1>站点工作台</h1>
        <p>
          北京时间 · {{ data ? data.time + " 更新" : "正在同步" }} 
          <button
            class="refresh"
            aria-label="刷新流量"
            :disabled="pending"
            @click="load()"
          >
            <Icon name="refresh" :size="14" />
          </button>
        </p>
      </div>
      <div class="editor-save-actions">
        <a
          href="#tasks"
          class="text-link"
          :class="{ alerts }"
          @click.prevent="showTasks"
          >{{ alerts ? alerts + " 项异常" : "查看待办" }} ↓</a
        >
        <RouterLink to="/admin/contents/new" class="btn secondary"
          ><Icon name="edit" :size="17" />写文章</RouterLink
        >
        <RouterLink to="/admin/moments/new" class="btn primary"
          ><Icon name="plus" :size="17" />记录日常</RouterLink
        >
      </div>
    </div>
    <div v-if="error" class="error-panel" role="alert">
      {{ error }} {{ data ? " · 当前显示上次数据" : "" }}
      <button class="text-link" @click="load()">重试</button>
    </div>
    <div v-if="!data && !error" class="loading-panel">正在读取流量…</div>
    <template v-if="data">
      <section class="dashboard-stats">
        <div
          v-for="[label, value, icon, color] in stats"
          :key="label"
          class="stat-card paper-card"
        >
          <span class="stat-icon" :class="color"
            ><Icon :name="icon" :size="21"
          /></span>
          <span>{{ label }}</span
          ><strong>{{ value?.toLocaleString() }}</strong>
        </div>
      </section>
      <div class="analytics-grid">
        <section class="panel">
          <div class="row">
            <h2>访问趋势</h2>
            <div class="switch" aria-label="分析时间范围">
              <button
                v-for="n of periods"
                :key="n"
                :aria-pressed="days === n"
                @click="load(n)"
              >
                {{ n === 1 ? "今日" : n + " 天" }}
              </button>
            </div>
          </div>
          <TrafficChart :points="data.trend" />
        </section>
        <section class="panel">
          <div class="row">
            <h2>实时访问动态</h2>
            <small><i class="status-dot" /> 最近 8 次</small>
          </div>
          <div class="list live">
            <div v-for="(r, i) in data.recent" :key="i" class="event">
              <div class="row">
                <strong>{{
                  r.title || names[r.page] || kindName(r.page)
                }}</strong
                ><time>{{ r.at }}</time>
              </div>
              <p>{{ r.source }} · {{ r.os }} / {{ r.browser }}</p>
            </div>
            <p class="empty" v-if="!data.recent.length">还没有访问记录</p>
          </div>
        </section>
        <section class="panel">
          <div class="row">
            <h2>热门内容</h2>
            <small>{{ period }} · 详情页浏览量</small>
          </div>
          <div class="list">
            <RouterLink
              class="rank"
              v-for="(r, i) in popular"
              :key="r.id"
              :to="contentPath(r)"
              target="_blank"
            >
              <b>{{ String(i + 1).padStart(2, "0") }}</b
              ><small>{{ kindName(r.kind) }}</small
              ><strong>{{ r.title || "未命名" }}</strong>
              <span class="bar"
                ><i
                  :style="{
                    width: percent(r.views, popular[0]!.views),
                  }" /></span
              ><b>{{ r.views }}</b>
            </RouterLink>
            <p class="empty" v-if="!popular.length">这段时间还没有详情页访问</p>
          </div>
        </section>
        <section
          v-for="b in breakdowns"
          :key="b.key"
          class="panel"
          :class="{ third: b.key !== 'source' }"
        >
          <div class="row">
            <h2>{{ b.name }}</h2>
            <small>{{ period }} · PV</small>
          </div>
          <div class="list">
            <div v-for="[name, n] in b.values" :key="name" class="segment">
              <div class="row">
                <strong>{{ name }}</strong
                ><span>{{ n }}　{{ percent(n, b.total) }}</span>
              </div>
              <div class="bar">
                <i :style="{ width: percent(n, b.total) }" />
              </div>
            </div>
            <p class="empty" v-if="!b.total">暂无访问数据</p>
          </div>
        </section>
        <section class="panel wide">
          <div class="row">
            <h2>作品关注度</h2>
            <small>{{ period }}</small>
          </div>
          <div class="table-wrap" v-if="projects.length">
            <table>
              <thead>
                <tr>
                  <th>作品</th>
                  <th>曝光</th>
                  <th>GitHub 跳转率</th>
                  <th>在线体验点击率</th>
                  <th>下载链接点击</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="r in projects" :key="r.id">
                  <td>
                    <RouterLink :to="contentPath(r)" target="_blank">{{
                      r.title
                    }}</RouterLink>
                  </td>
                  <td data-label="曝光">{{ r.exposures }}</td>
                  <td data-label="GitHub 跳转率">
                    {{ percent(r.github, r.exposures) }}
                  </td>
                  <td data-label="在线体验点击率">
                    {{ percent(r.demo, r.exposures) }}
                  </td>
                  <td data-label="下载链接点击">{{ r.downloads }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p class="empty" v-else>这段时间还没有作品曝光</p>
        </section>
        <section class="panel wide">
          <div class="row">
            <h2>阅读质量</h2>
            <small>{{ period }}</small>
          </div>
          <div class="table-wrap" v-if="articles.length">
            <table>
              <thead>
                <tr>
                  <th>文章</th>
                  <th>阅读次数</th>
                  <th>平均有效时长</th>
                  <th v-for="n of [25, 50, 75, 100]" :key="n">
                    {{ n === 100 ? "读完率（到达 100%）" : "到达 " + n + "%" }}
                  </th>
                  <th>读后点赞率</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="r in articles" :key="r.id">
                  <td>
                    <RouterLink :to="contentPath(r)" target="_blank">{{
                      r.title
                    }}</RouterLink>
                  </td>
                  <td data-label="阅读次数">{{ r.views }}</td>
                  <td data-label="平均有效时长">
                    {{ Math.round(r.seconds / r.views) }} 秒
                  </td>
                  <td
                    v-for="(n, i) in r.depth"
                    :key="i"
                    :data-label="
                      i === 3 ? '读完率（100%）' : '到达 ' + (i + 1) * 25 + '%'
                    "
                  >
                    {{ percent(n, r.views) }}
                  </td>
                  <td data-label="读后点赞率">
                    {{ percent(r.liked, r.depth[3]!) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <p class="empty" v-else>这段时间还没有文章阅读记录</p>
        </section>
      </div>
    </template>
    <DashboardTasks @alerts="alerts = $event" />
  </div>
</template>
<style scoped>
.overview {
  font-variant-numeric: tabular-nums;
  --gap: 20px;
}
.overview :deep(.row) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.overview :deep(h2) {
  font-size: 17px;
  letter-spacing: -0.3px;
  font-weight: 800;
}
.alerts {
  color: var(--danger);
}
.refresh {
  display: inline-flex;
  vertical-align: middle;
  padding: 4px;
  border: 0;
  color: inherit;
}
.dashboard-stats {
  margin-bottom: 24px;
}
.analytics-grid {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: var(--gap);
}
.panel {
  grid-column: span 4;
  background: var(--paper);
  padding: 21px 23px;
  border: 1px solid var(--line-dark);
  border-radius: 12px;
  min-width: 0;
}
.panel:first-child,
.panel:nth-child(3) {
  grid-column: span 8;
}
.panel.wide {
  grid-column: 1/-1;
}
.tasks {
  margin-top: var(--gap);
}
small,
.panel > p,
.event p,
time {
  font-size: 12px;
  color: var(--muted);
}
.panel > p {
  margin-top: 8px;
}
.switch {
  display: flex;
  gap: 3px;
  background: var(--bg);
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 3px;
}
.switch button {
  background: none;
  padding: 4px 10px;
  font-size: 12px;
  border: 1px solid transparent;
  border-radius: 5px;
}
.switch button[aria-pressed="true"] {
  background: var(--yellow);
  border-color: var(--ink);
  font-weight: 700;
}
.switch button:hover {
  border-color: var(--line-dark);
}
.list,
.table-wrap {
  overflow: auto;
  max-height: 260px;
  scrollbar-width: thin;
  margin-top: 14px;
}
.live {
  max-height: 280px;
}
.event,
.segment,
.rank {
  font-size: 13px;
  padding: 11px 0;
  border-top: 1px dashed var(--line);
}
.event p,
.list strong,
td:first-child {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.event time,
.segment span {
  flex-shrink: 0;
  font-size: 11px;
}
.event p {
  margin-top: 3px;
}
.rank {
  display: grid;
  grid-template-columns: 28px 34px 1fr 22% 45px;
  align-items: center;
  gap: 8px;
}
.rank b:first-child {
  font: 700 13px monospace;
  color: var(--muted);
}
.rank:nth-child(-n + 3) b:first-child,
.rank:hover,
td a:hover {
  color: #be421c;
}
.rank b:last-child {
  text-align: right;
}
.bar {
  display: block;
  height: 7px;
  background: #f3ebdd;
  border-radius: 6px;
}
.bar i {
  display: block;
  height: 100%;
  border-radius: 6px;
  background: #ff936d;
}
.segment .bar {
  margin-top: 8px;
}
.segment .bar i {
  background: #79a9cb;
}
.third .bar i {
  background: #84ba71;
}
.third:nth-child(6) .bar i {
  background: #ebb847;
}
.third:nth-child(7) .bar i {
  background: #dc939b;
}
.empty {
  text-align: center;
  padding: 28px 0;
  color: var(--muted);
  font-size: 13px;
}
table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
  text-align: right;
  white-space: nowrap;
}
th {
  color: var(--muted);
  font-size: 12px;
  background: var(--bg);
  position: sticky;
  top: 0;
}
td,
th {
  padding: 10px 12px;
  border-bottom: 1px solid var(--line);
}
td:first-child,
th:first-child {
  text-align: left;
  max-width: 24vw;
  font-weight: 700;
}
@media (max-width: 1260px) {
  .panel {
    padding: 16px;
  }
  .panel:first-child,
  .panel:nth-child(3) {
    grid-column: span 7;
  }
  .panel:nth-child(2),
  .panel:nth-child(4) {
    grid-column: span 5;
  }
  .stat-card {
    padding: 14px;
  }
  .dashboard-stats {
    gap: 12px;
  }
  .stat-icon {
    width: 34px;
    height: 34px;
  }
}
@media (min-width: 901px) and (max-width: 1100px) {
  .analytics-grid .panel:not(.third) {
    grid-column: 1/-1;
  }
  .dashboard-stats {
    grid-template-columns: 1fr 1fr;
  }
  .admin-page-heading {
    flex-wrap: wrap;
  }
}
@media (max-width: 760px) {
  .overview {
    --gap: 14px;
  }
  .analytics-grid {
    display: block;
  }
  .panel {
    margin-bottom: 14px;
  }
  .dashboard-stats {
    grid-template-columns: 1fr 1fr;
  }
  .stat-card {
    grid-template-columns: 1fr;
    padding: 12px;
    position: relative;
  }
  .stat-icon {
    position: absolute;
    right: 10px;
    bottom: 12px;
    width: 28px;
    height: 28px;
  }
  .stat-card strong {
    font-size: 24px;
  }
  .row {
    flex-wrap: wrap;
  }
  .event .row,
  .segment .row {
    flex-wrap: nowrap;
  }
  .editor-save-actions {
    flex-wrap: wrap;
  }
  .rank {
    grid-template-columns: 20px 28px 1fr 38px;
  }
  .rank .bar {
    display: none;
  }
  .switch button {
    padding: 4px 7px;
  }
  .table-wrap {
    max-height: 440px;
  }
  table,
  tbody {
    display: block;
  }
  thead {
    display: none;
  }
  tr {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 6px 12px;
    padding: 10px 0;
    border-top: 1px dashed var(--line);
  }
  td {
    text-align: left;
    padding: 2px;
    border: 0;
    white-space: normal;
  }
  td:first-child {
    max-width: none;
    grid-column: 1/-1;
    overflow-wrap: anywhere;
  }
  td[data-label]::before {
    content: attr(data-label);
    display: block;
    color: var(--muted);
    font-size: 11px;
  }
}
</style>
