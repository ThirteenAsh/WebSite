<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { api, notify, errorMessage } from "../../lib/api";
import { confirmAction, showError } from "../../lib/dialogs";
import type { Upload } from "../../lib/types";
import { uploadGroupName } from "../../lib/markdown";
import Icon from "../../components/Icon.vue";
import MediaGroupSelect from "../../components/MediaGroupSelect.vue";
import MediaLibrary from "../../components/MediaLibrary.vue";
import MediaPicker from "../../components/MediaPicker.vue";

const scope = ref("");
const library = ref<InstanceType<typeof MediaLibrary>>();
const picker = ref<InstanceType<typeof MediaPicker>>();
const groupDialog = ref<HTMLDialogElement>();
const editing = ref<Upload[]>([]);
const selected = ref(new Map<number, Upload>());
const newGroup = ref("0");
const busy = ref(false);
const rotatingId = ref(0);
const compressing = ref(false);
const unused = computed(() => scope.value === "kind:unused");
watch(unused, () => selected.value.clear());
const groups = computed(() => library.value?.groups || []);

function groupName(id: number) {
  const group = groups.value.find((item) => item.id === id);
  if (!group) return id ? "所属内容" : "未归类";
  return uploadGroupName(group);
}
function toggleSelection(images: Upload[], checked: boolean) {
  for (const image of images) {
    if (checked) selected.value.set(image.id, image);
    else selected.value.delete(image.id);
  }
}
function editGroup(images: Upload[]) {
  editing.value = images;
  newGroup.value =
    images.length === 1 ? String(images[0]?.content_id || 0) : "";
  groupDialog.value?.showModal();
}
function closeGroup() {
  if (!busy.value) groupDialog.value?.close();
}
async function applyChanges(images: Upload[], action: "group" | "delete") {
  if (!images.length || busy.value) return;
  const grouping = action === "group";
  const verb = grouping ? "归类" : "删除";
  const groupId = Number(newGroup.value) || null;
  busy.value = true;
  const errors: string[] = [];
  try {
    for (const image of images) {
      try {
        const path = `/admin/uploads/${image.id}`;
        if (grouping) {
          await api(`${path}/group`, {
            method: "PUT",
            body: JSON.stringify({ content_id: groupId }),
          });
        } else {
          await api(path, { method: "DELETE" });
        }
        selected.value.delete(image.id);
      } catch (e) {
        errors.push(`${image.original_name}：${errorMessage(e)}`);
      }
    }
    const succeeded = images.length - errors.length;
    if (succeeded) {
      if (grouping) groupDialog.value?.close();
      notify(`已${verb} ${succeeded} 张图片`);
      const result = library.value?.result;
      const page =
        !grouping && images.length === 1 && result
          ? Math.max(1, result.page - Number(result.items.length === 1))
          : 1;
      await library.value?.load(page);
    }
    if (errors.length) {
      const detail = errors.slice(0, 4).join("\n");
      void showError(
        `${errors.length} 张图片未能${verb}。\n${detail}${errors.length > 4 ? "\n…" : ""}`,
        `图片${verb}未完成`,
      );
    }
  } finally {
    busy.value = false;
  }
}
async function remove(images: Upload[]) {
  if (!images.length || busy.value) return;
  const target =
    images.length === 1
      ? `图片“${images[0]?.original_name}”`
      : `选中的 ${images.length} 张图片`;
  if (
    !(await confirmAction(`确定删除${target}吗？删除后无法恢复。`, {
      title: "删除图片",
      tone: "danger",
      confirmText: "确认删除",
    }))
  )
    return;
  await applyChanges(images, "delete");
}
async function copy(url: string) {
  try {
    await navigator.clipboard.writeText(url);
    notify("图片地址已复制");
  } catch {
    void showError("复制失败，请打开大图后复制地址");
  }
}
async function transform(
  image: Upload,
  direction: "left" | "right" | "compress",
) {
  if (busy.value) return;
  busy.value = true;
  compressing.value = direction === "compress";
  rotatingId.value = image.id;
  const action = compressing.value ? "compress" : "rotate";
  try {
    const updated = await api<Upload>(`/admin/uploads/${image.id}/${action}`, {
      method: "PUT",
      body: compressing.value ? undefined : JSON.stringify({ direction }),
    });
    const result = library.value?.result;
    if (result)
      result.items = result.items.map((item) =>
        item.id === image.id ? updated : item,
      );
    if (selected.value.has(image.id)) selected.value.set(image.id, updated);
    if (compressing.value) {
      const saved = image.size_bytes - updated.size_bytes;
      notify(
        saved > 0
          ? "压缩完成，节省 " + (saved / 1024).toFixed(1) + " KB"
          : "没有更小的版本，已保留原图",
      );
    } else notify(`图片已向${direction === "left" ? "左" : "右"}旋转 90°`);
  } catch (e) {
    void showError(
      errorMessage(e),
      compressing.value ? "压缩失败" : "图片旋转未保存",
    );
  } finally {
    rotatingId.value = 0;
    busy.value = false;
  }
}
async function compress(image: Upload) {
  if (busy.value) return;
  if (
    await confirmAction(
      "压缩将替换原文件，并更新已保存的图片引用。尺寸不变，JPEG 和 WebP 可能损失画质，文件没有变小时保留原图。",
      { title: "压缩图片？", confirmText: "确认压缩" },
    )
  )
    await transform(image, "compress");
}
</script>

<template>
  <div class="admin-page-heading">
    <div>
      <p class="eyebrow">PICTURES WORTH KEEPING</p>
      <h1>图片库<span class="heading-dot">.</span></h1>
      <p>按文章、作品、日常和时间线查看图片，或按文件名查找。</p>
    </div>
    <button type="button" class="btn primary" @click="picker?.open()">
      <Icon name="plus" :size="18" />批量上传
    </button>
  </div>
  <MediaLibrary ref="library" v-model="scope">
    <template #toolbar="{ items }">
      <div class="media-selection">
        <button
          type="button"
          class="btn secondary small"
          :disabled="busy || !items.length"
          @click="
            toggleSelection(
              items,
              !items.every((image) => selected.has(image.id)),
            )
          "
        >
          {{
            items.length && items.every((image) => selected.has(image.id))
              ? "取消本页全选"
              : "全选本页"
          }}
        </button>
        <button
          type="button"
          class="btn secondary small"
          :disabled="busy"
          :aria-pressed="unused"
          @click="scope = unused ? '' : 'kind:unused'"
        >
          {{ unused ? "返回全部图片" : "查找未引用图片" }}
        </button>
        <span role="status">已选 {{ selected.size }} 张</span>
        <template v-if="selected.size">
          <button
            type="button"
            class="btn secondary small"
            :disabled="busy"
            @click="editGroup([...selected.values()])"
          >
            批量归类
          </button>
          <button
            type="button"
            class="btn secondary small danger-text"
            :disabled="busy"
            @click="remove([...selected.values()])"
          >
            批量删除
          </button>
          <button
            type="button"
            class="text-link"
            :disabled="busy"
            @click="selected.clear()"
          >
            清空选择
          </button>
        </template>
      </div>
      <p v-if="unused" class="muted small-text">
        仅检查已保存的站内引用。删除前请确认没有未保存的编辑或站外引用。
      </p>
    </template>
    <template #actions="{ image }">
      <span
        v-if="rotatingId === image.id"
        role="status"
        class="muted small-text"
        >{{ compressing ? "正在压缩…" : "正在旋转并保存…" }}</span
      >
      <span
        v-if="image.content_id"
        class="media-card-group"
        :title="groupName(image.content_id)"
        >{{ groupName(image.content_id) }}</span
      >
      <span v-if="image.timeline" class="media-card-group">时间线</span>
      <div class="media-actions">
        <input
          type="checkbox"
          :aria-label="`选择 ${image.original_name}`"
          :checked="selected.has(image.id)"
          :disabled="busy"
          @change="
            toggleSelection(
              [image],
              ($event.target as HTMLInputElement).checked,
            )
          "
        />
        <button
          type="button"
          class="text-link"
          :disabled="busy"
          @click="editGroup([image])"
        >
          <Icon name="edit" :size="15" />归类
        </button>
        <button
          type="button"
          class="text-link rotate-action"
          :disabled="busy"
          :aria-label="`向左旋转 ${image.original_name}`"
          title="向左旋转 90°"
          @click="transform(image, 'left')"
        >
          <Icon name="rotate-left" :size="16" />
        </button>
        <button
          type="button"
          class="text-link rotate-action"
          :disabled="busy"
          :aria-label="`向右旋转 ${image.original_name}`"
          title="向右旋转 90°"
          @click="transform(image, 'right')"
        >
          <Icon name="rotate-right" :size="16" />
        </button>
        <button
          type="button"
          class="text-link"
          :disabled="busy || image.mime_type === 'image/gif'"
          :aria-label="'压缩 ' + image.original_name"
          @click="compress(image)"
        >
          压缩
        </button>
        <button type="button" class="text-link" @click="copy(image.url)">复制地址
        </button>
        <button
          type="button"
          class="text-link danger-text"
          :disabled="busy"
          @click="remove([image])"
        >
          <Icon name="trash" :size="15" />
        </button>
      </div>
    </template>
  </MediaLibrary>
  <MediaPicker
    ref="picker"
    upload-only
    :content-id="Number(scope) || 0"
    :upload-groups="groups"
    @finished="library?.load()"
  />
  <dialog
    ref="groupDialog"
    class="media-group-dialog"
    aria-labelledby="media-group-heading"
    @cancel.prevent="closeGroup"
  >
    <form @submit.prevent="newGroup && applyChanges(editing, 'group')">
      <div class="panel-heading">
        <div>
          <h2 id="media-group-heading">图片归类</h2>
          <p class="muted small-text">
            {{
              editing.length === 1
                ? editing[0]?.original_name
                : `已选 ${editing.length} 张图片`
            }}
          </p>
        </div>
        <button
          type="button"
          class="icon-btn"
          aria-label="关闭图片归类"
          :disabled="busy"
          @click="closeGroup"
        >
          <Icon name="close" />
        </button>
      </div>
      <fieldset :disabled="busy">
        <MediaGroupSelect
          v-model="newGroup"
          :groups="groups"
          label="归入分类"
        />
        <button type="submit" class="btn primary" :disabled="!newGroup">
          保存分类
        </button>
      </fieldset>
    </form>
  </dialog>
</template>

<style scoped>
.media-selection {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 12px;
  margin-bottom: 14px;
}
.media-selection > span {
  font-size: 13px;
  color: var(--muted);
}
.media-actions {
  align-items: center;
}
.media-actions .rotate-action {
  width: 30px;
  min-height: 30px;
  justify-content: center;
  border: 1px solid var(--line-dark);
  border-radius: 5px;
}
.media-actions .rotate-action:not(:disabled):hover {
  background: var(--yellow);
}
</style>
