<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { api, site, session, notify, errorMessage } from "../../lib/api";
import { showError } from "../../lib/dialogs";
import type { SiteSettings } from "../../lib/types";
import Icon from "../../components/Icon.vue";
import ImageField from "../../components/ImageField.vue";
const settings = ref<SiteSettings>(),
  skills = ref(""),
  error = ref(""),
  busy = ref(false),
  changing = ref(false),
  currentPassword = ref(""),
  newPassword = ref(""),
  confirmPassword = ref(""),
  router = useRouter();
async function load() {
  error.value = "";
  try {
    const data = await api<SiteSettings>("/admin/settings");
    settings.value = {
      ...data,
      icp_visible: data.icp_visible ?? true,
      police_visible: data.police_visible ?? true,
    };
    skills.value = settings.value.skills.join("\n");
  } catch (e) {
    error.value = errorMessage(e);
    void showError(error.value, "设置读取失败");
  }
}
async function save() {
  if (!settings.value || busy.value) return;
  busy.value = true;
  try {
    settings.value.skills = skills.value
      .split("\n")
      .map((v) => v.trim())
      .filter(Boolean);
    await api("/admin/settings", {
      method: "PUT",
      body: JSON.stringify(settings.value),
    });
    await site.load();
    notify("站点设置已保存");
  } catch (e) {
    void showError(errorMessage(e), "设置未保存");
  } finally {
    busy.value = false;
  }
}
async function password() {
  if (newPassword.value !== confirmPassword.value) {
    void showError("两次输入的新密码不一致", "请检查新密码");
    return;
  }
  changing.value = true;
  try {
    await api("/admin/password", {
      method: "PUT",
      body: JSON.stringify({
        current_password: currentPassword.value,
        new_password: newPassword.value,
      }),
    });
    currentPassword.value = "";
    newPassword.value = "";
    confirmPassword.value = "";
    session.clear();
    notify("密码已修改，请用新密码重新登录");
    await router.replace("/admin/login");
  } catch (e) {
    void showError(errorMessage(e), "密码未修改");
  } finally {
    changing.value = false;
  }
}
onMounted(load);
</script>
<template>
  <div class="admin-page-heading">
    <div>
      <p class="eyebrow">MAKE THIS SPACE YOURS</p>
      <h1>站点设置<span class="heading-dot">.</span></h1>
      <p>让每个来到这里的人，多了解你一点。</p>
    </div>
    <button class="btn primary" :disabled="busy || !settings" @click="save">
      <Icon name="check" :size="17" />{{ busy ? "正在保存…" : "保存设置" }}
    </button>
  </div>
  <div v-if="error" class="error-panel" role="alert">
    {{ error }} <button class="text-link" @click="load">重试</button>
  </div>
  <div v-else-if="!settings" class="loading-panel">正在读取设置…</div>
  <div v-else class="settings-layout">
    <div>
      <section class="admin-panel settings-panel">
        <h2>个人信息与首页</h2>
        <div class="form-row">
          <label>站点名称<input v-model="settings.name" maxlength="80" /></label
          ><label
            >个人标语<input v-model="settings.tagline" maxlength="200"
          /></label>
        </div>
        <div class="form-row">
          <label
            >首页主标题<input
              v-model="settings.hero_title"
              maxlength="200" /></label
          ><label
            >首页强调文字<input
              v-model="settings.hero_highlight"
              maxlength="200"
          /></label>
        </div>
        <label
          >首页简介<textarea
            v-model="settings.intro"
            rows="3"
            maxlength="3000"
          /></label
        ><label
          >关于我<textarea
            v-model="settings.about"
            rows="4"
            maxlength="3000"
          /></label
        ><label
          >技术方向 <span class="optional">每行一项</span
          ><textarea
            v-model="skills"
            rows="4"
            placeholder="Vue / TypeScript&#10;Go / MySQL"
          />
        </label>
      </section>
      <section class="admin-panel settings-panel">
        <h2>个人简介卡片</h2>
        <label
          >卡片标题<input
            v-model="settings.profile_title"
            maxlength="16"
            placeholder="个人简介"
        /></label>
        <label
          >卡片正文
          <textarea
            v-model="settings.profile_body"
            rows="8"
            maxlength="3000"
            :placeholder="settings.about"
          />
        </label>
      </section>
      <section class="admin-panel settings-panel">
        <h2>页脚与备案信息</h2>
        <label
          >版权文字<input v-model="settings.copyright_text" maxlength="200"
        /></label>
        <div class="registration-controls">
          <label class="checkbox-label"
            ><input v-model="settings.icp_visible" type="checkbox" /><span
              >显示 ICP 备案</span
            ></label
          >
        </div>
        <div class="form-row">
          <label
            >ICP备案号<input v-model="settings.icp_number" maxlength="200"
          /></label>
          <label
            >ICP备案链接<input
              v-model="settings.icp_url"
              type="url"
              maxlength="1000"
          /></label>
        </div>
        <div class="registration-controls">
          <label class="checkbox-label"
            ><input v-model="settings.police_visible" type="checkbox" /><span
              >显示公安备案</span
            ></label
          >
        </div>
        <div class="form-row">
          <label
            >公安备案号<input v-model="settings.police_number" maxlength="200"
          /></label>
          <label
            >公安备案链接<input
              v-model="settings.police_url"
              type="url"
              maxlength="1000"
          /></label>
        </div>
        <p class="muted small-text">
          关闭显示会保留备案号和链接，再开启即可恢复；修改后请保存设置。
        </p>
      </section>
      <section class="admin-panel settings-panel">
        <h2>GitHub 关联</h2>
        <label
          >GitHub 用户名<input
            v-model="settings.github_username"
            maxlength="39"
            placeholder="ThirteenAsh" /></label
        ><label
          >GitHub 个人主页<input
            v-model="settings.github_url"
            type="url"
            placeholder="https://github.com/ThirteenAsh"
        /></label>
      </section>
    </div>
    <aside>
      <section class="admin-panel settings-panel">
        <h2>个人头像</h2>
        <ImageField v-model="settings.avatar_url" label="头像" />
      </section>
      <section class="admin-panel settings-panel">
        <h2>修改管理员密码</h2>
        <p class="muted small-text">密码修改后，所有登录会话都会失效。</p>
        <form @submit.prevent="password">
          <label
            >当前密码<input
              v-model="currentPassword"
              type="password"
              required
              autocomplete="current-password"
              maxlength="72" /></label
          ><label
            >新密码<input
              v-model="newPassword"
              type="password"
              required
              minlength="12"
              maxlength="72"
              autocomplete="new-password"
              placeholder="至少 12 字符" /></label
          ><label
            >确认新密码<input
              v-model="confirmPassword"
              type="password"
              required
              minlength="12"
              maxlength="72"
              autocomplete="new-password" /></label
          ><button
            class="btn secondary full-width"
            type="submit"
            :disabled="changing"
          >
            {{ changing ? "正在修改…" : "更新密码" }}
          </button>
        </form>
      </section>
    </aside>
  </div>
</template>

<style scoped>
.registration-controls {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}
.registration-controls .checkbox-label {
  margin: 0;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  line-height: 1.5;
}
.registration-controls input[type="checkbox"] {
  width: 17px;
  height: 17px;
  margin: 0;
  flex-shrink: 0;
}
</style>
