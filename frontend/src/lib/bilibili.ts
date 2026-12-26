export interface Video {
  video_id: string;
  page: number;
  duration: number;
  autoplay: boolean;
  danmaku: boolean;
}

export function parseBilibili(input: string) {
  const raw = input.trim();
  if (/^BV[A-Za-z0-9]{10}$/.test(raw)) return { id: raw, page: 1 };
  try {
    const url = new URL(raw);
    if (
      !["https:", "http:"].includes(url.protocol) ||
      !["www.bilibili.com", "bilibili.com", "m.bilibili.com"].includes(
        url.host,
      ) ||
      url.username ||
      url.password
    )
      return;
    const match = url.pathname.match(/^\/video\/(BV[A-Za-z0-9]{10})\/?$/);
    const page = url.searchParams.get("p") ?? "1";
    if (
      !match ||
      !/^\d+$/.test(page) ||
      Number(page) < 1 ||
      Number(page) > 10000
    )
      return;
    return { id: match[1]!, page: Number(page) };
  } catch {
    return;
  }
}

export function validVideo(v: Video) {
  return (
    parseBilibili(v.video_id)?.id === v.video_id &&
    Number.isInteger(v.page) &&
    v.page >= 1 &&
    v.page <= 10000 &&
    Number.isInteger(v.duration) &&
    v.duration >= 0 &&
    v.duration <= 2147483647
  );
}

export function watchUrl(v: Video) {
  return `https://www.bilibili.com/video/${encodeURIComponent(v.video_id)}/?p=${v.page}`;
}

export function durationText(seconds: number) {
  const pad = (n: number) => String(n).padStart(2, "0");
  const hours = Math.floor(seconds / 3600);
  return (
    (hours ? hours + ":" : "") +
    pad(Math.floor(seconds / 60) % 60) +
    ":" +
    pad(seconds % 60)
  );
}
