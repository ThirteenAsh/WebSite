import { config } from "md-editor-v3";
import DOMPurify from "dompurify";
import highlight from "highlight.js/lib/common";
import katex from "katex";
import "katex/dist/katex.min.css";
import "md-editor-v3/lib/preview.css";
import lightCode from "highlight.js/styles/github.css?inline";
import darkCode from "highlight.js/styles/github-dark.css?inline";
import type { MermaidConfig } from "mermaid";

import atomLight from "highlight.js/styles/atom-one-light.css?inline";
import atomDark from "highlight.js/styles/atom-one-dark.css?inline";
import a11yLight from "highlight.js/styles/a11y-light.css?inline";
import a11yDark from "highlight.js/styles/a11y-dark.css?inline";
import gradientLight from "highlight.js/styles/gradient-light.css?inline";
import gradientDark from "highlight.js/styles/gradient-dark.css?inline";
import kimbieLight from "highlight.js/styles/kimbie-light.css?inline";
import kimbieDark from "highlight.js/styles/kimbie-dark.css?inline";
import paraisoLight from "highlight.js/styles/paraiso-light.css?inline";
import paraisoDark from "highlight.js/styles/paraiso-dark.css?inline";
import qtcreatorLight from "highlight.js/styles/qtcreator-light.css?inline";
import qtcreatorDark from "highlight.js/styles/qtcreator-dark.css?inline";
import stackoverflowLight from "highlight.js/styles/stackoverflow-light.css?inline";
import stackoverflowDark from "highlight.js/styles/stackoverflow-dark.css?inline";
export const palettes = {
  github: { light: lightCode, dark: darkCode },
  atom: { light: atomLight, dark: atomDark },
  a11y: { light: a11yLight, dark: a11yDark },
  gradient: { light: gradientLight, dark: gradientDark },
  kimbie: { light: kimbieLight, dark: kimbieDark },
  paraiso: { light: paraisoLight, dark: paraisoDark },
  qtcreator: { light: qtcreatorLight, dark: qtcreatorDark },
  stackoverflow: { light: stackoverflowLight, dark: stackoverflowDark },
};

// The editor serializes initialize/render pairs. Load the diagram engine only on render.
let diagramConfig: MermaidConfig;
const diagrams = {
  initialize(options: MermaidConfig) {
    diagramConfig = options;
  },
  async render(id: string, source: string) {
    const { default: mermaid } = await import("mermaid");
    mermaid.initialize(diagramConfig);
    return mermaid.render(id, source);
  },
};

config({
  editorExtensions: {
    highlight: { instance: highlight },
    katex: { instance: katex },
    mermaid: { instance: diagrams },
  },
  markdownItPlugins(plugins) {
    // Keep cached SVG out of the HTML filter. The editor still reuses its
    // sanitized diagram cache when mounting the Mermaid placeholders.
    return plugins.map((plugin) =>
      plugin.type === "mermaid"
        ? { ...plugin, options: { ...plugin.options, getCached: undefined } }
        : plugin,
    );
  },
  markdownItConfig(md) {
    md.set({ html: true, breaks: true, linkify: true });
    // A standalone HTML block normally consumes Markdown until the next blank line.
    md.block.ruler.before(
      "html_block",
      "article-image",
      (state, line, _end, silent) => {
        const start = state.bMarks[line]! + state.tShift[line]!;
        const text = state.src.slice(start, state.eMarks[line]);
        if (
          !/^<img\s[^>]*\bdata-align="(?:left|center|right)"[^>]*>\s*$/i.test(
            text,
          )
        )
          return false;
        if (silent) return true;
        const token = state.push("html_block", "", 0);
        token.content = text + "\n";
        token.map = [line, line + 1];
        state.line = line + 1;
        return true;
      },
    );
    // Match the site's Chinese emphasis boundaries without rewriting code or source.
    md.inline.ruler.before("emphasis", "han-strong", (state, silent) => {
      const start = state.pos;
      if (
        silent ||
        !state.src.startsWith("**", start) ||
        !/\p{P}/u.test(state.src.charAt(start - 1)) ||
        !/\p{Script=Han}/u.test(state.src.charAt(start + 2))
      )
        return false;
      for (let i = 0; i < 2; i++) {
        const token = state.push("text", "", 0);
        token.content = "*";
        state.delimiters.push({
          marker: 42,
          length: 2,
          token: state.tokens.length - 1,
          end: -1,
          open: true,
          close: true,
        });
      }
      state.pos += 2;
      return true;
    });
  },
});

const articlePurifier = DOMPurify();
articlePurifier.addHook("afterSanitizeAttributes", (node) => {
  if (node instanceof HTMLInputElement) {
    if (node.type === "checkbox") node.disabled = true;
    else node.remove();
  }
});

export function sanitizeArticle(html: string) {
  return articlePurifier.sanitize(html, {
    USE_PROFILES: { html: true, mathMl: true, svg: true },
    FORBID_TAGS: [
      "style",
      "form",
      "button",
      "video",
      "audio",
      "iframe",
      "foreignobject",
      "textarea",
      "select",
    ],
    FORBID_ATTR: ["style", "autofocus"],
  });
}

export async function sanitizeDiagram(svg: string) {
  return DOMPurify.sanitize(svg, {
    USE_PROFILES: { svg: true, svgFilters: true },
  });
}
