import { watch, type Ref } from "vue";
import { api, ensureVisitor } from "./api";
import type { Content } from "./types";

type Action = "github" | "demo" | "downloads" | "liked";
function sourceHost() {
  try {
    const host = new URL(document.referrer).hostname;
    return host === location.hostname ? "" : host;
  } catch {
    return "";
  }
}

function begin(page: string, id?: number) {
  const visit = Array.from(crypto.getRandomValues(new Uint8Array(16)), (n) =>
    n.toString(16).padStart(2, "0"),
  ).join("");
  function send(data: object) {
    return api("/traffic", {
      method: "POST",
      keepalive: true,
      body: JSON.stringify({ visit, ...data }),
    });
  }
  const ready = ensureVisitor()
    .then(() => send({ page, id, source: sourceHost() }))
    .then(
      () => true,
      () => false,
    );
  const state = {
    github: false,
    demo: false,
    downloads: 0,
    seconds: 0,
    depth: 0,
    liked: false,
  };
  function flush() {
    const snapshot = { ...state };
    void ready
      .then(async (ok) => {
        if (ok) await send(snapshot);
      })
      .catch(() => {});
  }
  function act(action: Action) {
    if (action === "downloads") state.downloads++;
    else state[action] = true;
    flush();
  }
  return { state, flush, act };
}

// The content block excludes the article title, cover and footer controls.
export function measurePage(page: string, id?: number, body?: HTMLElement) {
  const { state, flush, act } = begin(page, id);
  let last = performance.now(),
    activity = last,
    sent = last,
    elapsed = 0;
  function sample() {
    const now = performance.now();
    if (!document.hidden && now - activity < 60000) {
      if (page === "article" && body) {
        const rect = body.getBoundingClientRect();
        if (rect.height > 0 && rect.top < innerHeight) {
          if (rect.bottom > 0) elapsed += Math.min(1500, now - last);
          state.seconds = Math.floor(elapsed / 1000);
          state.depth = Math.max(
            state.depth,
            Math.min(
              100,
              Math.floor((100 * (innerHeight - rect.top + 1)) / rect.height),
            ),
          );
        }
      }
      if (now - sent >= 20000) {
        flush();
        sent = now;
      }
    }
    last = now;
  }
  function resume() {
    activity = performance.now();
  }
  function visibility() {
    last = performance.now();
    if (document.hidden) flush();
    else resume();
  }
  const events = ["scroll", "keydown", "pointerdown", "pointermove"];
  for (const name of events)
    window.addEventListener(name, resume, { passive: true });
  document.addEventListener("visibilitychange", visibility);
  window.addEventListener("pagehide", flush);
  const timer = window.setInterval(sample, 1000);
  return {
    act(action: Action) {
      sample();
      if (action !== "liked" || state.depth === 100) act(action);
    },
    stop() {
      clearInterval(timer);
      for (const name of events) window.removeEventListener(name, resume);
      document.removeEventListener("visibilitychange", visibility);
      window.removeEventListener("pagehide", flush);
      if (page === "article") {
        sample();
        flush();
      }
    },
  };
}

export function useProjectCard(
  element: Ref<HTMLElement | undefined>,
  content: () => Content,
) {
  let current: ReturnType<typeof begin> | undefined;
  function expose() {
    return (current ??= begin("card", content().id));
  }
  watch(
    [element, () => content().id],
    ([el], _, cleanup) => {
      current = undefined;
      if (!el || location.pathname.startsWith("/admin")) return;
      const observer = new IntersectionObserver((entries) => {
        if (entries.some((e) => e.isIntersecting)) {
          expose();
          observer.disconnect();
        }
      });
      observer.observe(el);
      cleanup(() => observer.disconnect());
    },
    { flush: "post" },
  );
  return (action: Action) => expose().act(action);
}
