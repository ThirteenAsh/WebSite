<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import { MdEditor, config, type ExposeParam } from "md-editor-v3";
import "md-editor-v3/lib/style.css";
import screenfull from "screenfull";
import Cropper from "cropperjs";
import "cropperjs/dist/cropper.css";
import * as prettier from "prettier/standalone";
import * as markdown from "prettier/plugins/markdown";
import {
  sanitizeArticle,
  sanitizeDiagram,
  palettes,
} from "../lib/articleMarkdown";
import { errorMessage, upload } from "../lib/api";
import { showError } from "../lib/dialogs";
import type { Upload } from "../lib/types";
import Icon from "./Icon.vue";
import ArticleImageTools from "./ArticleImageTools.vue";

config({
  editorExtensions: {
    screenfull: { instance: screenfull },
    cropper: { instance: Cropper },
    prettier: { prettierInstance: prettier, parserMarkdownInstance: markdown },
  },
});
const body = defineModel<string>({ required: true });
const props = defineProps<{ contentId?: number; busy: boolean }>();
const emit = defineEmits<{
  pick: [];
  save: [];
  uploaded: [image: Upload];
  uploading: [value: boolean];
}>();
const editor = ref<ExposeParam>();
const imageTools = ref<InstanceType<typeof ArticleImageTools>>();
const theme = ref<"light" | "dark">("light");
const previews = [
  "default",
  "github",
  "vuepress",
  "mk-cute",
  "smart-blue",
  "cyanosis",
];
const preview = defineModel<string>("previewTheme", { default: "default" });
const palette = defineModel<keyof typeof palettes>("codeTheme", {
  default: "github",
});
const preferenceKey = "article-editor-themes";
try {
  const stored = JSON.parse(localStorage.getItem(preferenceKey) || "{}");
  if (stored.theme === "dark") theme.value = "dark";
} catch {
  // Storage may be unavailable in private browsing.
}
watch(theme, (theme) => {
  try {
    localStorage.setItem(preferenceKey, JSON.stringify({ theme }));
  } catch {
    // Keep the current session's choices.
  }
});
const controllers = new Set<AbortController>();
const wide = window.matchMedia("(min-width: 1000px)").matches;

function insertImage(url: string) {
  const view = editor.value?.getEditorView();
  if (!view) return;
  const from = view.state.selection.main.from;
  const insert = "\n![图片](" + url + ")\n";
  view.dispatch({
    changes: { from, insert },
    selection: { anchor: from + insert.length },
  });
  view.focus();
}
defineExpose({ insertImage });

async function uploadImages(files: File[], done: (urls: string[]) => void) {
  const controller = new AbortController();
  controllers.add(controller);
  emit("uploading", true);
  const urls: string[] = [];
  try {
    for (const file of files) {
      const key = Array.from(
        crypto.getRandomValues(new Uint8Array(16)),
        (byte) => byte.toString(16).padStart(2, "0"),
      ).join("");
      const image = await upload(file, {
        contentId: props.contentId,
        key,
        signal: controller.signal,
        progress: () => {},
      });
      emit("uploaded", image);
      urls.push(image.url);
    }
  } catch (error) {
    if (!controller.signal.aborted)
      void showError(errorMessage(error), "图片上传失败");
  } finally {
    controllers.delete(controller);
    if (!controller.signal.aborted) {
      done(urls);
      emit("uploading", controllers.size > 0);
    }
  }
}
onMounted(() => {
  editor.value
    ?.getEditorView()
    ?.contentDOM.setAttribute("aria-label", "Markdown 正文");
});
onBeforeUnmount(() => {
  for (const controller of controllers) controller.abort();
  emit("uploading", false);
});
</script>

<template>
  <section
    class="article-composer admin-panel"
    @click.capture="imageTools?.select($event)"
  >
    <component :is="'style'">{{ palettes[palette][theme] }}</component>
    <div class="article-tools">
      <button
        type="button"
        class="btn secondary"
        aria-label="插入图片"
        :disabled="busy"
        @click="emit('pick')"
      >
        <Icon name="image" :size="16" />图片库
      </button>
      <select v-model="theme" aria-label="编辑器明暗">
        <option value="light">浅色</option>
        <option value="dark">深色</option>
      </select>
      <select v-model="preview" aria-label="正文主题" :disabled="busy">
        <option v-for="name in previews" :key="name" :value="name">
          {{ name === "default" ? "正文 · 默认" : "正文 · " + name }}
        </option>
      </select>
      <select v-model="palette" aria-label="代码主题" :disabled="busy">
        <option v-for="(_, name) in palettes" :key="name" :value="name">
          代码 · {{ name }}
        </option>
      </select>
    </div>
    <MdEditor
      ref="editor"
      v-model="body"
      :theme="theme"
      :preview-theme="preview"
      :code-theme="palette"
      :preview="wide"
      :disabled="busy"
      :sanitize="sanitizeArticle"
      :sanitize-mermaid="sanitizeDiagram"
      :toolbars-exclude="['github']"
      no-echarts
      no-img-zoom-in
      placeholder="从这里开始写…"
      @on-save="emit('save')"
      @on-upload-img="uploadImages"
      @on-remount="imageTools?.position()"
    />
    <ArticleImageTools
      ref="imageTools"
      :editor="editor"
      :source="body"
      :busy="busy"
    />
  </section>
</template>
<style scoped>
.article-composer :deep(.md-editor-preview img) {
  cursor: pointer;
}
.article-composer {
  min-width: 0;
  padding: 0;
}
.article-tools {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding: 10px;
}
.article-tools select {
  width: auto;
  min-width: 0;
  font-size: 14px;
  padding: 6px 8px;
}
.article-composer :deep(.md-editor:not(.md-editor-fullscreen)) {
  height: clamp(440px, 68vh, 980px);
  resize: vertical;
  overflow: hidden;
}
.article-composer :deep(.md-editor-toolbar) {
  flex-wrap: wrap;
  justify-content: flex-start;
}
.article-composer :deep(.md-editor-toolbar-left),
.article-composer :deep(.md-editor-toolbar-right) {
  display: contents;
}
.article-composer :deep(.md-editor-toolbar-item) {
  min-height: 30px;
  justify-content: center;
}
.article-composer :deep(svg.md-editor-icon) {
  box-sizing: content-box;
}
</style>
