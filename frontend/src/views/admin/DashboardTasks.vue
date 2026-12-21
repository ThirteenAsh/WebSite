<script setup lang="ts">
import { ref, onMounted, watchEffect } from "vue";
import { ApiError, api, notify, errorMessage } from "../../lib/api";
import { confirmAction } from "../../lib/dialogs";
import {
  adminContentPath,
  kindName,
  formatDate,
  type Upload,
  type Content,
  type SyncResult,
} from "../../lib/types";
type Item = Pick<Content, "kind" | "id" | "title">;
interface Tasks {
  drafts: Item[];
  unused: Upload[];
  sync: SyncResult | null;
  storage: boolean;
  latency: number;
}
interface Result {
  checked: number;
  total: number;
  issues: (Item & { url: string; reason: string })[];
}
const tasks = ref<Tasks>(),
  links = ref<Result>(),
  error = ref(""),
  busy = ref(""),
  selected = ref<number[]>([]);
const emit = defineEmits<{ alerts: [count: number] }>();
watchEffect(() => {
  const t = tasks.value;
  emit(
    "alerts",
    (error.value ? 1 : 0) +
      (t && !t.storage ? 1 : 0) +
      (t?.sync?.errors.length ?? 0) +
      (links.value?.issues.length ?? 0),
  );
});
async function load() {
  try {
    tasks.value = await api<Tasks>("/admin/tasks");
    selected.value = tasks.value.unused
      .filter((u) => Date.now() - Date.parse(u.created_at) > 86400000)
      .map((u) => u.id);
    error.value = "";
  } catch (e) {
    error.value = errorMessage(e);
  }
}
onMounted(load);
async function run(action: "links" | "sync" | "clean") {
  if (!tasks.value || busy.value) return;
  busy.value = action;
  try {
    if (action === "links") {
      links.value = await api<Result>("/admin/check-links", { method: "POST" });
    } else if (action === "sync") {
      tasks.value.sync = await api<SyncResult>("/admin/github/sync", {
        method: "POST",
      });
      notify("已完成同步，更新 " + tasks.value.sync.updated + " 个项目");
    } else {
      const ids = [...selected.value];
      if (
        !ids.length ||
        !(await confirmAction(
          "将永久删除选中的 " +
            ids.length +
            " 张图片。未保存的编辑和站外引用无法检测，请先确认。",
          {
            title: "删除未使用的图片？",
            tone: "danger",
            confirmText: "永久删除",
          },
        ))
      )
        return;
      let removed = 0;
      for (const id of ids) {
        try {
          await api("/admin/uploads/" + id, { method: "DELETE" });
          removed++;
        } catch (e) {
          if (!(e instanceof ApiError && e.status === 409)) throw e;
        }
      }
      notify(
        "已删除 " +
          removed +
          " 张，跳过 " +
          (ids.length - removed) +
          " 张已被引用的图片",
      );
    }
  } catch (e) {
    notify(errorMessage(e), "error");
  } finally {
    if (action === "clean") await load();
    busy.value = "";
  }
}
</script>
<template>
  <section class="panel tasks" id="tasks" tabindex="-1">
    <div class="row">
      <h2>网站健康与待办</h2>
      <button class="text-link" :disabled="!!busy" @click="load">
        刷新状态
      </button>
    </div>
    <p v-if="error" role="alert" class="warn">状态读取失败 · {{ error }}</p>
    <template v-else-if="tasks">
      <div class="health">
        <span>接口正常</span><span>数据库 {{ tasks.latency }} ms</span>
        <span :class="{ warn: !tasks.storage }"
          >图片目录{{ tasks.storage ? "正常" : "不可用" }}</span
        >
        <span :class="{ warn: !!tasks.sync?.errors.length }"
          >GitHub
          {{
            tasks.sync
              ? formatDate(tasks.sync.at) +
                " 同步，" +
                tasks.sync.errors.length +
                " 项失败"
              : "尚未同步"
          }}</span
        >
      </div>
      <div class="taskgrid">
        <div>
          <h3>未完成草稿 · {{ tasks.drafts.length }}</h3>
          <div class="scroll">
            <RouterLink
              v-for="d in tasks.drafts"
              :key="d.id"
              :to="adminContentPath(d)"
              >{{ kindName(d.kind) }} · {{ d.title || "未命名" }} ↗</RouterLink
            >
          </div>
          <p v-if="!tasks.drafts.length">没有待发布的草稿</p>
        </div>
        <div>
          <div class="row">
            <h3>GitHub 同步</h3>
            <button class="text-link" :disabled="!!busy" @click="run('sync')">
              {{ busy === "sync" ? "同步中…" : "重新同步" }}
            </button>
          </div>
          <div class="scroll">
            <RouterLink
              v-for="s in tasks.sync?.errors"
              :key="s"
              to="/admin/github"
              class="warn"
              >{{ s }} ↗</RouterLink
            >
          </div>
          <p v-if="!tasks.sync?.errors.length">
            {{
              tasks.sync
                ? "最近更新 " + tasks.sync.updated + " 个项目"
                : "尚无同步记录"
            }}
          </p>
        </div>
        <div>
          <div class="row">
            <h3>失效外链</h3>
            <button class="text-link" :disabled="!!busy" @click="run('links')">
              {{ busy === "links" ? "检查中…" : "检查外链" }}
            </button>
          </div>
          <p v-if="!links">按需检查已发布内容与个人简介中的公开链接</p>
          <template v-else
            ><p>
              已检查 {{ links.checked }} / {{ links.total }} 个链接 ·
              {{ links.issues.length }} 处需核实
            </p>
            <div class="scroll">
              <RouterLink
                v-for="i in links.issues"
                :key="i.id + i.url"
                :to="i.id ? adminContentPath(i) : '/admin/settings'"
                ><b class="warn">{{ i.reason }}</b> ·
                {{ i.title || kindName(i.kind) }} ↗<br />{{ i.url }}</RouterLink
              >
            </div></template
          >
        </div>
        <div>
          <div class="row">
            <h3>未使用图片 · {{ tasks.unused.length }}</h3>
            <RouterLink to="/admin/media">图片库 ↗</RouterLink>
          </div>
          <details v-if="tasks.unused.length">
            <summary>查看并清理图片</summary>
            <p>近 24 小时上传的图片默认不选。请先保存所有编辑。</p>
            <div class="scroll">
              <label v-for="u of tasks.unused" :key="u.id"
                ><input
                  type="checkbox"
                  v-model="selected"
                  :value="u.id"
                  :disabled="!!busy"
                /><img :src="u.url" loading="lazy" alt="" />{{
                  u.original_name
                }}
                · {{ Math.ceil(u.size_bytes / 1024) }} KB</label
              >
            </div>
            <div class="row">
              <button
                class="text-link"
                :disabled="!!busy"
                @click="
                  selected =
                    selected.length === tasks.unused.length
                      ? []
                      : tasks.unused.map((u) => u.id)
                "
              >
                {{
                  selected.length === tasks.unused.length ? "取消全选" : "全选"
                }}
              </button>
              <button
                class="text-link warn"
                :disabled="!!busy || !selected.length"
                @click="run('clean')"
              >
                {{
                  busy === "clean"
                    ? "清理中…"
                    : "一键删除选中图片 (" + selected.length + ")"
                }}
              </button>
            </div>
          </details>
          <p v-else>没有可清理的图片</p>
        </div>
      </div></template
    >
  </section>
</template>
<style scoped>
.tasks {
  font-size: 13px;
}
.health,
.taskgrid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px 34px;
  margin-top: 16px;
}
.health {
  display: flex;
  flex-wrap: wrap;
  background: var(--bg);
  border-radius: 8px;
  padding: 12px 16px;
  gap: 8px 25px;
}
.health span:before {
  content: "";
  display: inline-block;
  margin-right: 7px;
  background: #5c9c49;
  width: 8px;
  height: 8px;
  border-radius: 50%;
}
.health .warn:before {
  background: var(--accent);
}
.warn {
  color: var(--danger);
}
.taskgrid > div {
  border-top: 1px dashed var(--line);
  padding-top: 14px;
}
h3 {
  font-size: 14px;
}
p,
summary {
  margin-top: 6px;
  color: var(--muted);
}
summary {
  cursor: pointer;
}
.scroll {
  max-height: 200px;
  overflow: auto;
  overflow-wrap: anywhere;
}
.scroll a {
  display: block;
  margin: 7px 0;
}
a:hover,
summary:hover {
  text-decoration: underline;
}
label {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 0;
}
input {
  width: auto;
  accent-color: var(--accent);
}
img {
  width: 42px;
  height: 38px;
  object-fit: cover;
  border-radius: 4px;
}
@media (max-width: 700px) {
  .taskgrid {
    grid-template-columns: 1fr;
  }
}
</style>
