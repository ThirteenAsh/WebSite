export interface RepoOverrides {
  name?: string | null;
  description?: string | null;
  language?: string | null;
  url?: string | null;
  updated_at?: string | null;
}
export const projectFilters = [
  ["", "全部作品"],
  ["software", "软件作品"],
  ["video", "视频作品"],
] as const;
export function projectFilter(value: unknown) {
  return projectFilters.find(([type]) => type === value)?.[0] ?? "";
}

export interface Content {
  project_type?: "software" | "video";
  video?: import("./bilibili").Video;
  article_code?: string;
  preview_theme?: string;
  code_theme?: keyof typeof import("./articleMarkdown").palettes;
  id: number;
  kind: "project" | "article" | "moment";
  label: string;
  title: string;
  summary: string;
  body: string;
  body_preview?: string;
  cover_url: string;
  images: string[];
  tech_stack: string[];
  status: "draft" | "published";
  hidden: boolean;
  featured: boolean;
  sort_order: number;
  repo_sync_paused?: boolean;
  repo_id: number | null;
  repo_full_name: string;
  repo_name: string;
  repo_description: string;
  repo_language: string;
  repo_url: string;
  repo_updated_at: string | null;
  repo_overrides: RepoOverrides;
  demo_url: string;
  docs_url: string;
  release_url: string;
  view_count: number;
  like_count: number;
  liked: boolean;
  published_at: string | null;
  created_at: string;
  updated_at: string;
}
export interface SiteSettings {
  name: string;
  tagline: string;
  hero_title: string;
  hero_highlight: string;
  intro: string;
  about: string;
  profile_title?: string;
  profile_body?: string;
  avatar_url: string;
  github_username: string;
  github_url: string;
  skills: string[];
  copyright_text: string;
  icp_number: string;
  icp_visible: boolean;
  icp_url: string;
  police_number: string;
  police_visible: boolean;
  police_url: string;
}
export interface SiteCounts {
  projects: number;
  writings: number;
  articles?: number;
  moments?: number;
}
export interface Page<T> {
  items: T[];
  total: number;
  page: number;
  pages: number;
  limit?: number;
}
export interface Upload {
  timeline?: boolean;
  mime_type?: string;
  id: number;
  url: string;
  filename: string;
  original_name: string;
  size_bytes: number;
  width: number;
  height: number;
  created_at: string;
  content_id: number | null;
}
export interface UploadGroup {
  id: number;
  kind: Content["kind"];
  title: string;
  created_at: string;
  body_preview?: string;
  image_count?: number;
}
export interface Repo {
  id: number;
  name: string;
  full_name: string;
  description: string;
  language: string;
  html_url: string;
  pushed_at: string;
  archived: boolean;
  selected: boolean;
  content_id: number;
}
export interface SyncResult {
  at: string;
  updated: number;
  errors: string[];
  trigger: string;
}
type ContentLink = Pick<Content, "kind" | "id" | "article_code">;
export const publicKey = (c: ContentLink) =>
  c.kind === "article" ? c.article_code : c.id;
export const contentPath = (c: ContentLink) =>
  `/${c.kind === "project" ? "projects" : c.kind === "moment" ? "moments" : "articles"}/${publicKey(c)}`;
export const adminContentPath = (
  c: Pick<Content, "kind" | "id" | "project_type">,
) =>
  `/admin/${c.project_type === "video" ? "videos" : c.kind === "project" ? "projects" : c.kind === "moment" ? "moments" : "contents"}/${c.id}`;
export function repoDisplay(c: Content) {
  const v = c.repo_overrides || {};
  return {
    name: v.name ?? c.repo_name,
    description: v.description ?? c.repo_description,
    language: v.language ?? c.repo_language,
    url: v.url ?? c.repo_url,
    updated_at: v.updated_at ?? c.repo_updated_at,
  };
}
export function splitLineTags(value?: string | null): string[] {
  return [
    ...new Set(
      (value || "")
        .split(/\r\n?|\n/)
        .map((item) => item.trim())
        .filter(Boolean),
    ),
  ];
}
export const kindName = (kind: string) =>
  ({ project: "项目", article: "文章", moment: "日常" })[kind] || kind;
export function formatDate(value?: string | null) {
  return value
    ? new Intl.DateTimeFormat("zh-CN", {
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
        timeZone: "Asia/Shanghai",
      })
        .format(new Date(value))
        .replaceAll("/", ".")
    : "尚未发布";
}
export function blankContent(kind: Content["kind"] = "article"): Content {
  return {
    id: 0,
    kind,
    label: "",
    title: "",
    summary: "",
    body: "",
    ...(kind === "article"
      ? { preview_theme: "default", code_theme: "github" as const }
      : {}),
    cover_url: "",
    images: [],
    tech_stack: [],
    status: "draft",
    hidden: false,
    featured: false,
    sort_order: 0,
    repo_id: null,
    repo_full_name: "",
    repo_name: "",
    repo_description: "",
    repo_language: "",
    repo_url: "",
    repo_updated_at: null,
    repo_overrides: {},
    demo_url: "",
    docs_url: "",
    release_url: "",
    view_count: 0,
    like_count: 0,
    liked: false,
    published_at: null,
    created_at: "",
    updated_at: "",
  };
}
export interface TimelineEntry {
  period: string;
  title: string;
  body: string;
  first: string;
  second: string;
}
export interface TimelinePage {
  titleFirst: string;
  titleSecond: string;
  scrollHint: string;
  filmEnabled: boolean;
  heading: string;
  description: string;
  entries: TimelineEntry[];
}
