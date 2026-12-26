import { GFM, parser } from "@lezer/markdown";

const markdown = parser.configure(GFM);
const imageTag = /<img\b(?:[^<>"']|"[^"]*"|'[^']*')*>/gi;

// Count real image nodes, skipping fenced code and inline examples. The same URL
// can occur several times, so never replace it by searching the whole document.
export function locateImage(
  source: string,
  images: HTMLImageElement[],
  image: HTMLImageElement,
) {
  const ranges: { from: number; to: number }[] = [];
  markdown.parse(source).iterate({
    enter({ name, from, to }) {
      if (name === "Image") {
        ranges.push({ from, to });
        return false;
      }
      if (name === "HTMLTag" || name === "HTMLBlock") {
        for (const match of source.slice(from, to).matchAll(imageTag)) {
          const start = from + match.index;
          ranges.push({ from: start, to: start + match[0].length });
        }
      }
    },
  });
  const index = images.indexOf(image);
  const range = ranges[index];
  if (!range || ranges.length !== images.length) return;
  const original = source.slice(range.from, range.to);
  const template = document.createElement("template");
  if (original.startsWith("<")) template.innerHTML = original;
  const tag =
    template.content.querySelector("img") ?? document.createElement("img");
  if (original.startsWith("!")) {
    tag.setAttribute("src", image.getAttribute("src") || "");
    tag.alt = image.alt;
    if (image.title) tag.title = image.title;
  }
  if (tag.getAttribute("src") !== image.getAttribute("src")) return;
  return { ...range, index, tag };
}
