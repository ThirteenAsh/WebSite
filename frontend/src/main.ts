import { createApp } from "vue";

import App from "./App.vue";
import router from "./router";
import "./style.css";

const app = createApp(App);

// 触摸打开弹窗时，浏览器也可能把自动聚焦的按钮标成 :focus-visible。
// 按实际输入方式切换提示，外接键盘仍可用 Tab 导航。
document.addEventListener(
  "pointerdown",
  (event) => {
    document.documentElement.toggleAttribute(
      "data-touch",
      event.pointerType === "touch",
    );
  },
  { capture: true, passive: true },
);
document.addEventListener(
  "keydown",
  (event) => {
    if (!event.metaKey && !event.ctrlKey && !event.altKey)
      document.documentElement.removeAttribute("data-touch");
  },
  true,
);

app.use(router);

app.mount("#app");
