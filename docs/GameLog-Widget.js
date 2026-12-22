// Variables used by Scriptable.
// icon-color: red; icon-glyph: gamepad;
//
// GameLog widget for iPhone and iPad (Scriptable). Needs GameLog 2.0 on the PC and Tailscale Serve.
// Put your own address here, without a slash at the end:
const BASE = "https://YOUR-PC.YOUR-TAILNET.ts.net";
//
// Sizes: small (2×2), medium, large, extra large (iPhone 4×6 from iOS 27 with Scriptable 1.8, iPad wide)
// and the three Lock Screen sizes.
// Widget parameter (long-press the widget › Edit Widget › Parameter), all optional, separated by spaces:
//   1 / 2 / 3   which version, for the small and the extra large size
//               1 = figures and picture, 2 = rings, 3 = charts (small: 7 days, extra large: month calendar)
//   small / medium / large / xl / tall   use this layout whatever the size (tall = 4×6)
//   dark / light / xmas / tet / rdr2 / ff7 / acod / e33 / sblade   use this theme instead of the PC's
//   noart   no pictures

const TX = {
  vi: { today: "Hôm nay", min: "p", avg: "TB", before: "trước đó", games: "game", sess: "phiên", played: "ngày có chơi", topm: "Nhiều nhất tháng này", mon: (m) => `Tháng ${m}`, usual: "so với ngày thường", upd: "Cập nhật GameLog trên PC lên bản 2.0 mới nhất để xem mẫu này.", live: "đang chơi", old: "cũ", none: "Chưa chơi hôm nay", last: "Gần nhất", week: "7 ngày", month: "tháng", year: "năm", streak: "ngày liên tiếp", more: "phiên nữa", off: "Chưa kết nối được GameLog. Bật PC và Tailscale rồi mở lại.", win: "thắng", afk: "AFK", days: ["CN", "T2", "T3", "T4", "T5", "T6", "T7"], wd: ["Chủ Nhật", "Thứ Hai", "Thứ Ba", "Thứ Tư", "Thứ Năm", "Thứ Sáu", "Thứ Bảy"] },
  en: { today: "Today", min: "m", avg: "avg", before: "before", games: "games", sess: "sessions", played: "days with play", topm: "Most played this month", mon: (m) => ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"][m - 1], usual: "vs a usual day", upd: "Update GameLog on the PC to the newest 2.0 to see this version.", live: "playing", old: "from", none: "No play today", last: "Last", week: "7 days", month: "month", year: "year", streak: "day streak", more: "more", off: "GameLog is out of reach. Turn on the PC and Tailscale, then open this again.", win: "won", afk: "AFK", days: ["S", "M", "T", "W", "T", "F", "S"], wd: ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"] },
  de: { today: "Heute", min: "m", avg: "Ø", before: "davor", games: "Spiele", sess: "Sitzungen", played: "Spieltage", topm: "Diesen Monat am meisten", mon: (m) => ["Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"][m - 1], usual: "zum üblichen Tag", upd: "GameLog auf dem PC auf die neueste 2.0 aktualisieren, um diese Ansicht zu sehen.", live: "läuft", old: "Stand", none: "Heute nicht gespielt", last: "Zuletzt", week: "7 Tage", month: "Monat", year: "Jahr", streak: "Tage in Folge", more: "weitere", off: "GameLog ist nicht erreichbar. PC und Tailscale einschalten, dann erneut öffnen.", win: "gewonnen", afk: "AFK", days: ["So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"], wd: ["Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"] },
};
// top, bottom, text, quiet text, accent, tile; app = the game whose picture stands behind the widget
const TH = {
  dark: ["#15365f", "#0a101a", "#e8eef7", "#93a3b8", "#7fbcff", "#18243a"],
  light: ["#ffe28a", "#fffefa", "#241c0c", "#74684c", "#946500", "#f7efd9"],
  xmas: ["#0a2b3f", "#0d211a", "#f6f1e7", "#a9bfb2", "#ff6672", "#1a3529"],
  tet: ["#b3131f", "#7d0c15", "#fff6e0", "#f3cfa0", "#ffc845", "#94121c"],
  rdr2: ["#4a100c", "#140d0a", "#f1e3c6", "#b39f80", "#e2392f", "#2a1d15"],
  ff7: ["#2450a3", "#0d1d40", "#f3f7ff", "#a9bfe2", "#58e0e8", "#1c3568"],
  acod: ["#0f3342", "#06131d", "#eef4f6", "#8fb1bf", "#ecc65a", "#0f2a39"],
  e33: ["#2b2320", "#0c0b0d", "#ece6da", "#a59c8c", "#dcc08a", "#201c1e"],
  sblade: ["#23282d", "#0d0f11", "#eceef0", "#949ba3", "#ff9a4d", "#1f2327"],
};

const PARAMS = String(args.widgetParameter || "").toLowerCase().split(/[\s,]+/);
let VER = Number(PARAMS.find((p) => /^[123]$/.test(p)) || 1), MIN = "m";
const fm = FileManager.local();
const DIR = fm.joinPath(fm.documentsDirectory(), "gamelog-widget");
if (!fm.fileExists(DIR)) fm.createDirectory(DIR, true);

async function loadData() {
  const file = fm.joinPath(DIR, "data.json");
  try {
    const r = new Request(BASE + "/api/widget");
    r.timeoutInterval = 8;
    const d = await r.loadJSON();
    if (!d || !Array.isArray(d.sessions)) throw new Error("not GameLog");
    fm.writeString(file, JSON.stringify(d));
    return { d, stale: false };
  } catch (e) {
    if (!fm.fileExists(file)) return { d: null, stale: true };
    return { d: JSON.parse(fm.readString(file)), stale: true };
  }
}

// pictures are kept on the phone, so they are there when the PC is off
async function picture(app, kind, w) {
  if (!app || PARAMS.includes("noart")) return null;
  const file = fm.joinPath(DIR, `${app}_${kind}_${w}.img`);
  try {
    if (fm.fileExists(file) && Date.now() - fm.modificationDate(file).getTime() < 30 * 864e5) return fm.readImage(file);
    const r = new Request(`${BASE}/api/art?app=${app}&kind=${kind}&w=${w}`);
    r.timeoutInterval = 8;
    const b = await r.load();
    if (r.response && r.response.statusCode !== 200) throw new Error("no picture");
    const img = Image.fromData(b);
    if (!img) throw new Error("no picture");
    fm.write(file, b);
    return img;
  } catch (e) {
    return fm.fileExists(file) ? fm.readImage(file) : null;
  }
}

const pad = (n) => String(n).padStart(2, "0");
const dur = (s) => {
  const m = Math.round(s / 60);
  return m < 60 ? `${m}${MIN}` : `${Math.floor(m / 60)}h${pad(m % 60)}`;
};
const hours = (s) => (s >= 36000 ? `${Math.round(s / 3600)}h` : dur(s)); // for totals of a week or more
const NUM = (n) => new Font("AvenirNextCondensed-Bold", n);
const clock = (t) => {
  const d = new Date(t * 1000);
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
};
const dayKey = (d) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;

function text(to, s, size, color, weight = "regular", o = {}) {
  const t = to.addText(String(s));
  const F = { regular: Font.systemFont, medium: Font.mediumSystemFont, semibold: Font.semiboldSystemFont, bold: Font.boldSystemFont, round: NUM }[weight];
  t.font = F(size);
  t.textColor = typeof color === "string" ? new Color(color) : color;
  t.lineLimit = o.lines || 1;
  t.minimumScaleFactor = o.min || 0.7;
  if (o.shadow) {
    t.shadowColor = new Color("#000000", 0.8);
    t.shadowRadius = 4;
  }
  return t;
}
function row(to, gap = 0) {
  const s = to.addStack();
  s.layoutHorizontally();
  s.centerAlignContent();
  if (gap) s.spacing = gap;
  return s;
}
function col(to, gap = 0) {
  const s = to.addStack();
  s.layoutVertically();
  if (gap) s.spacing = gap;
  return s;
}

// how big the widget is, in points: Scriptable does not say, so it follows from the screen (Apple's sizes)
function sizeOf(family) {
  const z = Device.screenSize(), a = Math.min(z.width, z.height), b = Math.max(z.width, z.height);
  const T = Device.isPad()
    ? [[1024, 170, 378, 795], [834, 155, 342, 715], [820, 155, 342, 715], [810, 146, 320, 669], [744, 141, 305, 634]]
    : [[926, 170, 364], [896, 169, 360], [844, 158, 338], [812, 155, 329], [736, 157, 348], [667, 148, 321], [0, 141, 292]];
  const t = T.find((x) => (Device.isPad() ? a : b) >= x[0]) || T[T.length - 1], sm = t[1], lg = Device.isPad() ? t[2] : { 170: 382, 169: 379, 158: 354, 155: 345, 157: 357, 148: 324, 141: 311 }[sm];
  if (family === "small") return [sm, sm];
  if (family === "tall") return [t[2], 3 * sm + 2 * (lg - 2 * sm)];
  return [t[3] || 2 * t[2] + 20, lg];
}

/* ---------- drawing ---------- */
function canvas(w, h) {
  const c = new DrawContext();
  c.size = new Size(w, h);
  c.opaque = false;
  c.respectScreenScale = true;
  return c;
}
// part of a circle, from f0 to f1 of a full turn, 0 = top, clockwise
function arc(c, x, y, r, f0, f1, lw, color, round) {
  if (f1 <= f0) return;
  const n = Math.max(1, Math.ceil((f1 - f0) * 12)), st = ((f1 - f0) * 2 * Math.PI) / n, k = (4 / 3) * Math.tan(st / 4), p = new Path();
  const at = (t) => [x + r * Math.sin(t), y - r * Math.cos(t)];
  let t = f0 * 2 * Math.PI, [ax, ay] = at(t);
  const cap = (px, py) => {
    c.setFillColor(color);
    c.fillEllipse(new Rect(px - lw / 2, py - lw / 2, lw, lw));
  };
  if (round) cap(ax, ay);
  p.move(new Point(ax, ay));
  for (let i = 0; i < n; i++, t += st) {
    const [x0, y0] = at(t), [x1, y1] = at(t + st), d = k * r;
    p.addCurve(new Point(x1, y1), new Point(x0 + d * Math.cos(t), y0 + d * Math.sin(t)), new Point(x1 - d * Math.cos(t + st), y1 - d * Math.sin(t + st)));
    [ax, ay] = [x1, y1];
  }
  c.addPath(p);
  c.setStrokeColor(color);
  c.setLineWidth(lw);
  c.strokePath();
  if (round) cap(ax, ay);
}
// a line of text with its middle at (x, y); num = the narrow figures
function label(c, s, x, y, size, color, num, font) {
  c.setFont(num ? NUM(size) : (font || Font.systemFont)(size));
  c.setTextColor(typeof color === "string" ? new Color(color) : color);
  c.setTextAlignedCenter();
  c.drawTextInRect(String(s), new Rect(x - 120, y - size * (num ? 0.646 : 0.6), 240, size * 1.45));
}
function bar(c, x, y, w, h, r, color) {
  const p = new Path();
  r = Math.min(r, w / 2, h / 2);
  p.addRoundedRect(new Rect(x, y, w, h), r, r);
  c.addPath(p);
  c.setFillColor(color);
  c.fillPath();
}
function put(to, img, w, h) {
  const r = row(to);
  r.addSpacer();
  const i = r.addImage(img);
  i.imageSize = new Size(w, h);
  r.addSpacer();
  return i;
}

// the last 7 days as columns; avg draws the line of a usual day
function weekBars(d, L, C, w, h, avg) {
  const c = canvas(w, h), n = d.week.length, step = w / n, bw = Math.min(26, step * 0.62), foot = 15, head = 14, max = Math.max(...d.week.map((x) => x.total), avg || 0, 3600);
  if (avg) {
    const y = h - foot - (avg / max) * (h - foot - head);
    for (let x = 0; x < w; x += 6) bar(c, x, y - 0.5, 3, 1, 0, new Color(C[2], 0.55));
  }
  const most = Math.max(...d.week.map((x) => x.total)); // a small chart names only today and the longest day
  d.week.forEach((x, i) => {
    const on = i === n - 1, bh = x.total ? Math.max(4, (x.total / max) * (h - foot - head)) : 2;
    bar(c, i * step + (step - bw) / 2, h - foot - bh, bw, bh, 4, on ? new Color(C[4]) : new Color(C[4], x.total ? 0.45 : 0.2));
    const [y, m, dd] = x.day.split("-").map(Number), mid = i * step + step / 2;
    label(c, L.days[new Date(y, m - 1, dd).getDay()], mid, h - 6, 9.5, on ? C[2] : C[3]);
    if (x.total >= 1800 && (h > 86 || on || x.total === most)) label(c, (x.total / 3600).toFixed(x.total >= 36000 ? 0 : 1), mid, h - foot - bh - 7, 11, on ? C[2] : C[3], true);
  });
  return c.getImage();
}

const part = (t) => {
  const d = new Date(t * 1000);
  return (d.getHours() * 60 + d.getMinutes()) / 1440;
};
// the day as a ring of 24 hours: midnight at the top, each session where it was played
function dayRing(x, C, S, lw, L, big) {
  const { d, today } = x, c = canvas(S, S), m = S / 2, r = m - lw / 2 - 3, now = today ? part(d.generated) : 1;
  arc(c, m, m, r, 0, 1, lw, new Color(C[5]));
  if (today) arc(c, m, m, r, 0, now, lw, new Color(C[3], 0.22));
  for (const s of d.sessions) {
    const a = part(s.start), b = Math.max(a + (big ? 0.004 : 0.008), a + (s.end - s.start) / 86400);
    arc(c, m, m, r, a, Math.min(b, 1), lw, new Color(s.color || C[4]));
  }
  if (big) for (let i = 0; i < 24; i++) if (i % 6) arc(c, m, m, r - lw / 2 - 7, i / 24 - 0.0012, i / 24 + 0.0012, 5, new Color(C[3], 0.5));
  [0, 6, 12, 18].forEach((h) => {
    const t = (h / 24) * 2 * Math.PI, q = r - lw / 2 - (big ? 11 : 8);
    label(c, h, m + q * Math.sin(t), m - q * Math.cos(t), big ? 12 : 9.5, C[3], true);
  });
  if (today) arc(c, m, m, r, now - 0.004, now + 0.004, lw + 6, new Color(C[2]));
  const n = d.sessions.length;
  if (big) {
    label(c, today ? L.today : dayName(d, L), m, m - S * 0.17, 13, C[3], false, Font.semiboldSystemFont);
    label(c, dur(d.total), m, m, S * 0.25, C[2], true);
    label(c, n ? `${n} ${L.sess} · ${perGame(d).length} ${L.games}` : L.none, m, m + S * 0.17, 12, C[3]);
  } else {
    label(c, dur(d.total), m, m - 4, S * 0.225, C[2], true);
    label(c, today ? L.today : dayName(d, L).split(", ")[1], m, m + S * 0.125, 9.5, C[3], false, Font.semiboldSystemFont);
  }
  return c.getImage();
}
// how much of the figure compared with is reached; above 100 % a second, lighter lap begins
function progressRing(p, C, S, lw) {
  const c = canvas(S, S), m = S / 2, r = m - lw / 2 - 1;
  arc(c, m, m, r, 0, 1, lw, new Color(C[5]));
  if (p > 0) arc(c, m, m, r, 0, Math.min(p, 1), lw, new Color(C[4]), p < 1);
  if (p > 1) arc(c, m, m, r, 0, Math.min(p - 1, 1), lw, new Color("#ffffff", 0.45));
  label(c, p === null ? "–" : `${Math.round(p * 100)}%`, m, m, S * 0.27, C[2], true);
  return c.getImage();
}
const dayName = (d, L) => {
  const [y, m, dd] = d.day.split("-").map(Number);
  return `${L.wd[new Date(y, m - 1, dd).getDay()]}, ${dd}/${m}`;
};
// today's time per game, most first
function perGame(d) {
  const o = {};
  for (const s of d.sessions) {
    const g = (o[s.app] = o[s.app] || { app: s.app, name: s.name, color: s.color, total: 0 });
    g.total += s.end - s.start;
    g.live = g.live || s.live;
  }
  return Object.values(o).sort((a, b) => b.total - a.total);
}

async function sessionRow(to, s, L, C, big) {
  const r = row(to, big ? 10 : 8), img = await picture(s.app, "cover", 120), th = big ? [30, 45] : [22, 33];
  if (img) {
    const i = r.addImage(img);
    i.imageSize = new Size(th[0], th[1]);
    i.cornerRadius = 4;
    i.applyFillingContentMode();
  } else {
    const b = r.addStack();
    b.size = new Size(th[0], th[1]);
    b.cornerRadius = 4;
    b.backgroundColor = new Color(s.color || C[4]);
  }
  const c = col(r, 1);
  text(c, s.name, big ? 14 : 12, C[2], "semibold");
  const when = `${clock(s.start)}–${s.live ? "…" : clock(s.end)}`;
  text(c, s.live && big ? `${when} · ${s.paused ? L.afk : L.live}` : when, big ? 12 : 10.5, s.live ? "#6be3b5" : C[3]);
  r.addSpacer();
  const e = row(r); // its own width, so a long name never squeezes the time
  e.size = new Size(big ? 52 : 44, 0);
  e.addSpacer();
  text(e, dur(s.end - s.start), big ? 16 : 14, C[2], "round");
}

function headline(to, x, size, C, L, shadow) {
  const { d, stale, today } = x, r = row(to, 5);
  if (d.sessions.some((s) => s.live) && !stale) {
    const dot = r.addStack();
    dot.size = new Size(8, 8);
    dot.cornerRadius = 4;
    dot.backgroundColor = new Color("#43e08b");
  }
  text(r, today ? L.today : dayName(d, L), size, C[3], "semibold", { shadow });
  if (stale) text(r, `· ${L.old} ${clock(d.generated)}`, size - 2, C[3], "regular", { shadow });
}

async function small(w, x, L, C) {
  if (VER === 2) return smallRing(w, x, L, C);
  if (VER === 3) return smallBars(w, x, L, C);
  const { d } = x, s = [...d.sessions].sort((a, b) => !!b.live - !!a.live || b.end - b.start - (a.end - a.start))[0] || d.last;
  const img = s && ((await picture(s.app, "hero", 600)) || (await picture(s.app, "cover", 300)));
  if (img) {
    w.backgroundImage = shade(img);
    C = ["", "", "#ffffff", "#e6dfe6", C[4], ""];
  }
  w.setPadding(13, 14, 13, 14);
  headline(w, x, 12, C, L, !!img);
  w.addSpacer();
  if (d.sessions.length) {
    text(w, dur(d.total), 38, C[2], "round", { shadow: !!img, min: 0.6 });
    text(w, s.name, 12, C[2], "semibold", { shadow: !!img, lines: 2 });
    if (d.sessions.length > 1) text(w, `+${d.sessions.length - 1} ${L.more}`, 10.5, C[3], "regular", { shadow: !!img });
  } else {
    text(w, L.none, 15, C[2], "bold", { shadow: !!img, lines: 2 });
    if (d.last) text(w, `${L.last}: ${d.last.name}`, 11, C[3], "regular", { shadow: !!img, lines: 2 });
  }
}
function smallRing(w, x, L, C) {
  const S = sizeOf("small")[0] - 18;
  w.setPadding(9, 9, 9, 9);
  put(w, dayRing(x, C, S, 14, L), S, S);
}
function smallBars(w, x, L, C) {
  const { d } = x, W = sizeOf("small")[0] - 26, H = W - 66;
  w.setPadding(13, 13, 11, 13);
  const r = row(w), a = col(r);
  headline(a, x, 12, C, L);
  text(a, dur(d.total), 34, C[2], "round", { min: 0.6 });
  r.addSpacer();
  if (d.avg && x.today) {
    const b = col(r), v = row(b), n = row(b);
    v.addSpacer();
    text(v, dur(d.avg), 15, C[3], "round");
    n.addSpacer();
    text(n, L.avg, 10, C[3]);
  }
  w.addSpacer();
  put(w, weekBars(d, L, C, W, H, d.avg), W, H);
}
// a picture with a dark veil, so white text stays readable on it
function shade(img) {
  const c = new DrawContext(), W = 340, H = 340, k = Math.max(W / img.size.width, H / img.size.height), iw = img.size.width * k, ih = img.size.height * k;
  c.size = new Size(W, H);
  c.opaque = true;
  c.respectScreenScale = false;
  c.drawImageInRect(img, new Rect((W - iw) / 2, (H - ih) / 2, iw, ih));
  for (let i = 0; i < 170; i++) {
    c.setFillColor(new Color("#08060a", 0.16 + 0.62 * Math.pow(i / 169, 1.3)));
    c.fillRect(new Rect(0, i * 2, W, 2));
  }
  return c.getImage();
}

async function medium(w, x, L, C) {
  const { d } = x;
  w.setPadding(13, 15, 12, 15);
  const r = w.addStack();
  r.layoutHorizontally();
  r.spacing = 16;
  const a = col(r);
  a.size = new Size(118, 0);
  headline(a, x, 12, C, L);
  text(a, dur(d.total), 34, C[2], "round", { min: 0.6 });
  a.addSpacer();
  const b = a.addImage(weekBars(d, L, C, 118, 62));
  b.imageSize = new Size(118, 62);
  const c = col(r, 7);
  if (d.sessions.length) for (const s of d.sessions.slice(-3).reverse()) await sessionRow(c, s, L, C);
  else {
    text(c, L.none, 14, C[2], "semibold");
    if (d.last) await sessionRow(c, d.last, L, C);
    facts(c, d, L, C);
  }
  c.addSpacer();
}

function facts(to, d, L, C) {
  const add = (v, l) => {
    const r = row(to, 4);
    text(r, v, 13, C[2], "round");
    text(r, l, 11, C[3]);
  };
  if (d.streak > 1) add(d.streak, L.streak);
  if (d.month) add(dur(d.month), L.month);
}
function footer(w, d, L, C, W, streakFirst) {
  const r = row(w, 6), chips = [];
  if (streakFirst && d.streak > 1) chips.push(`${d.streak} ${L.streak}`);
  if (d.lol && d.lol.games) chips.push(`LoL ${d.lol.wins}/${d.lol.games} ${L.win}`);
  if (d.chess && d.chess.rating) chips.push(`${d.chess.class[0].toUpperCase() + d.chess.class.slice(1)} ${d.chess.rating}${d.chess.change ? ` (${d.chess.change > 0 ? "+" : ""}${d.chess.change})` : ""}`);
  if (d.month) chips.push(`${hours(d.month)} ${L.month}`);
  if (d.year) chips.push(`${hours(d.year)} ${L.year}`);
  if (!streakFirst && d.streak > 1) chips.push(`${d.streak} ${L.streak}`);
  let left = W;
  for (const t of chips) {
    const need = t.length * 6.2 + 22; // a chip that would be cut is left out
    if (need > left) continue;
    left -= need;
    const b = r.addStack();
    b.setPadding(4, 8, 4, 8);
    b.cornerRadius = 8;
    b.backgroundColor = new Color(C[5]);
    text(b, t, 11, C[2], "medium", { min: 0.8 });
  }
  r.addSpacer();
}

/* ---------- extra large: 4×6 on the iPhone, wide on the iPad ---------- */
// the picture over the top of the widget, running into the plain colour below
function banner(img, W, H, h, C) {
  const c = new DrawContext(), z = 2, k = Math.max(W / img.size.width, h / img.size.height), iw = img.size.width * k, ih = img.size.height * k;
  c.size = new Size(W * z, H * z);
  c.opaque = true;
  c.respectScreenScale = false;
  c.setFillColor(new Color(C[1]));
  c.fillRect(new Rect(0, 0, W * z, H * z));
  c.drawImageInRect(img, new Rect(((W - iw) / 2) * z, ((h - ih) / 2) * z, iw * z, ih * z));
  c.fillRect(new Rect(0, h * z, W * z, (H - h) * z));
  const from = Math.round(h * 0.3);
  for (let y = 0; y < h; y++) {
    if (y < 48) {
      c.setFillColor(new Color("#08060a", 0.5 * (1 - y / 48)));
      c.fillRect(new Rect(0, y * z, W * z, z));
    }
    if (y >= from) {
      c.setFillColor(new Color(C[1], Math.pow((y - from + 1) / (h - from), 0.85)));
      c.fillRect(new Rect(0, y * z, W * z, z));
    }
  }
  return c.getImage();
}
// version 1: today, with the picture of the game played most
async function tallToday(w, x, L, C, W, H) {
  const { d } = x, s = [...d.sessions].sort((a, b) => !!b.live - !!a.live || b.end - b.start - (a.end - a.start))[0] || d.last, h = Math.round(H * 0.36);
  const img = s && ((await picture(s.app, "hero", 1200)) || (await picture(s.app, "cover", 300)));
  if (img) w.backgroundImage = banner(img, W, H, h, C);
  w.setPadding(16, 17, 15, 17);
  headline(w, x, 14, img ? ["", "", "#ffffff", "#ffffff", C[4], ""] : C, L, !!img);
  w.addSpacer(img ? h - 118 : 4);
  text(w, dur(d.total), 66, C[2], "round");
  const n = d.sessions.length;
  if (n) text(w, `${n} ${L.sess} · ${perGame(d).length} ${L.games}${d.avg && x.today ? ` · ${L.avg} ${dur(d.avg)}` : ""}`, 12.5, C[3], "medium");
  w.addSpacer(12);
  const fit = Math.max(2, Math.floor((H - (img ? h + 6 : 124) - 168) / 53)), b = col(w, 8), list = [...d.sessions].reverse().slice(0, n > fit ? fit : n);
  for (const q of list) await sessionRow(b, q, L, C, true);
  if (!n) await topWeek(b, d, L, C, fit);
  else if (n > fit) text(b, `+${n - fit} ${L.more}`, 11.5, C[3]);
  w.addSpacer();
  put(w, weekBars(d, L, C, W - 34, 92, d.avg), W - 34, 92);
  w.addSpacer(10);
  footer(w, d, L, C, W - 34, true);
}
// version 2: the day as a ring, then three rings of progress
function gameLines(to, d, L, C, n) {
  const gs = perGame(d);
  for (const g of gs.slice(0, n)) {
    const r = row(to, 8), dot = r.addStack();
    dot.size = new Size(5, 15);
    dot.cornerRadius = 2.5;
    dot.backgroundColor = new Color(g.color || C[4]);
    text(r, g.name, 13.5, C[2], "semibold");
    r.addSpacer();
    const e = row(r);
    e.size = new Size(48, 0);
    e.addSpacer();
    text(e, dur(g.total), 16, C[2], "round");
  }
  if (!gs.length && d.last) text(to, `${L.last}: ${d.last.name}`, 13, C[3], "medium", { lines: 2 });
}
function progressRow(to, d, L, C, W) {
  const m = Number(d.day.split("-")[1]), week = d.week.reduce((a, x) => a + x.total, 0), of = (a, b) => (b ? a / b : null), S = Math.min(88, (W - 24) / 3), r = row(to);
  const all = [
    [L.today, of(d.total, d.avg), `${L.avg} ${dur(d.avg || 0)}`],
    [`${L.week}: ${hours(week)}`, of(week, d.prevWeek), `${L.before} ${hours(d.prevWeek || 0)}`],
    [`${L.mon(m)}: ${hours(d.month)}`, of(d.month, d.prevMonth), `${L.mon(m === 1 ? 12 : m - 1)}: ${hours(d.prevMonth || 0)}`],
  ];
  all.forEach(([a, p, b], i) => {
    if (i) r.addSpacer();
    const c = col(r, 1);
    c.size = new Size(Math.floor((W - 12) / 3), 0);
    put(c, progressRing(p, C, S, 9), S, S);
    c.addSpacer(5);
    for (const [t, sz, clr, f] of [[a, 11.5, C[2], "semibold"], [b, 10.5, C[3], "regular"]]) {
      const q = row(c);
      q.addSpacer();
      text(q, t, sz, clr, f, { min: 0.6 });
      q.addSpacer();
    }
  });
}
function topLine(w, x, L, C) {
  const { d } = x, r = row(w), live = !x.stale && d.sessions.find((s) => s.live);
  text(r, dayName(d, L), 13.5, C[3], "semibold");
  r.addSpacer();
  if (live) headline(r, { ...x, today: true }, 13, C, { ...L, today: live.paused ? L.afk : L.live });
  else if (x.stale) text(r, `${L.old} ${clock(d.generated)}`, 11.5, C[3]);
}
function tallRings(w, x, L, C, W, H, wide) {
  const { d } = x, n = Math.max(1, Math.min(wide ? 6 : H > 540 ? 4 : 3, perGame(d).length));
  w.setPadding(16, 17, 14, 17);
  if (wide) {
    const r = row(w, 28), S = H - 32, b = col(r);
    b.size = new Size(W - 34 - S - 28, 0);
    r.addImage(dayRing(x, C, S, 26, L, true)).imageSize = new Size(S, S);
    topLine(b, x, L, C);
    b.addSpacer(12);
    gameLines(col(b, 6), d, L, C, n);
    b.addSpacer();
    progressRow(b, d, L, C, W - 34 - S - 28);
    return;
  }
  const S = Math.floor(Math.min(W - 44, H - 30 - 18 - n * 25 - 126 - 26));
  topLine(w, x, L, C);
  w.addSpacer();
  put(w, dayRing(x, C, S, Math.round(S * 0.1), L, true), S, S);
  w.addSpacer();
  gameLines(col(w, 5), d, L, C, n);
  w.addSpacer();
  progressRow(w, d, L, C, W - 34);
}
// version 3: the month as a calendar of covers, then its games
function dayCell(x, n, img, w, h, C) {
  const c = canvas(w, h);
  if (!x || !x.total) {
    c.setFillColor(new Color(C[5], x ? 0.85 : 0.35));
    c.fillRect(new Rect(0, 0, w, h));
    label(c, n, 11, 10, 11, new Color(C[3], x ? 1 : 0.55), true);
    return c.getImage();
  }
  c.setFillColor(new Color(x.color || C[4]));
  c.fillRect(new Rect(0, 0, w, h));
  if (img) {
    const k = Math.max(w / img.size.width, h / img.size.height), iw = img.size.width * k, ih = img.size.height * k;
    c.drawImageInRect(img, new Rect((w - iw) / 2, (h - ih) * 0.35, iw, ih));
  }
  for (let y = 0; y < h; y++) {
    const f = y / h; // darker behind the day at the top and the time at the bottom
    c.setFillColor(new Color("#08060a", 0.16 + (f < 0.4 ? 0.42 * (1 - f / 0.4) : 0.66 * Math.min(1, (f - 0.4) / 0.42))));
    c.fillRect(new Rect(0, y, w, 1));
  }
  label(c, n, 11, 10, 11.5, "#ffffff", true);
  label(c, dur(x.total), w / 2, h - 9, 12.5, "#ffffff", true);
  return c.getImage();
}
async function calendar(to, d, L, C, W, H) {
  const [y, m] = d.day.split("-").map(Number), n = new Date(y, m, 0).getDate(), lead = (new Date(y, m - 1, 1).getDay() + 6) % 7, rows = Math.ceil((lead + n) / 7), gap = 4;
  const w = Math.floor((W - 6 * gap) / 7), h = Math.min(Math.floor((H - 16) / rows - gap), Math.round(w * 1.4)), pics = {};
  await Promise.all([...new Set(d.days.map((x) => x.app).filter(Boolean))].map(async (a) => (pics[a] = await picture(a, "cover", 120))));
  const c = col(to, gap), hd = row(c, gap);
  for (let i = 1; i <= 7; i++) {
    const s = hd.addStack();
    s.size = new Size(w, 12);
    s.addSpacer();
    text(s, L.days[i % 7], 9.5, C[3], "medium");
    s.addSpacer();
  }
  for (let r = 0; r < rows; r++) {
    const q = row(c, gap);
    for (let i = 0; i < 7; i++) {
      const k = r * 7 + i - lead + 1;
      if (k < 1 || k > n) {
        q.addStack().size = new Size(w, h);
        continue;
      }
      const x = d.days[k - 1], im = q.addImage(dayCell(x, k, x && pics[x.app], w, h, C));
      im.imageSize = new Size(w, h);
      im.cornerRadius = 6;
      if (k === d.days.length) {
        im.borderColor = new Color(C[4]);
        im.borderWidth = 2;
      }
    }
  }
}
function monthHead(to, d, L, C) {
  const m = Number(d.day.split("-")[1]), r = row(to), a = col(r, 1);
  text(a, L.mon(m), 20, C[2], "bold");
  text(a, `${d.days.filter((x) => x.total).length}/${d.days.length} ${L.played}`, 12, C[3]);
  r.addSpacer();
  const b = col(r), p = row(b), q = row(b);
  p.addSpacer();
  text(p, hours(d.month), 34, C[2], "round");
  q.addSpacer();
  text(q, `${L.mon(m === 1 ? 12 : m - 1)}: ${hours(d.prevMonth || 0)}`, 11, C[3]);
}
async function monthTop(to, d, L, C, W, n) {
  text(to, L.topm, 12, C[3], "semibold");
  const top = (d.monthTop || []).slice(0, n), bw = W - 24 - 10 - 52 - 10;
  for (const g of top) {
    const r = row(to, 10), img = await picture(g.app, "cover", 120), c = canvas(bw, 5);
    if (img) {
      const i = r.addImage(img);
      i.imageSize = new Size(22, 32);
      i.cornerRadius = 4;
      i.applyFillingContentMode();
    } else {
      const s = r.addStack();
      s.size = new Size(22, 32);
      s.cornerRadius = 4;
      s.backgroundColor = new Color(g.color || C[4]);
    }
    const a = col(r, 4);
    a.size = new Size(bw, 0);
    text(a, g.name, 12.5, C[2], "semibold");
    bar(c, 0, 0, bw, 5, 2.5, new Color(C[5]));
    bar(c, 0, 0, Math.max(5, (bw * g.total) / top[0].total), 5, 2.5, new Color(C[4]));
    a.addImage(c.getImage()).imageSize = new Size(bw, 5);
    const e = row(r);
    e.size = new Size(52, 0);
    e.addSpacer();
    text(e, dur(g.total), 17, C[2], "round");
  }
}
async function tallMonth(w, x, L, C, W, H, wide) {
  const { d } = x;
  w.setPadding(15, 17, 13, 17);
  if (wide) {
    const r = row(w, 26), a = col(r), cw = Math.min(Math.round((W - 34) * 0.52), H + 20);
    a.size = new Size(cw, 0);
    await calendar(a, d, L, C, cw, H - 28);
    const b = col(r), bw = W - 34 - 26 - cw;
    b.size = new Size(bw, 0);
    monthHead(b, d, L, C);
    b.addSpacer();
    await monthTop(col(b, 7), d, L, C, bw, Math.floor((H - 100) / 40));
    return;
  }
  const n = H > 540 ? 3 : 2;
  monthHead(w, d, L, C);
  w.addSpacer(8);
  await calendar(w, d, L, C, W - 34, H - 28 - 58 - 8 - (22 + n * 39) - 6);
  w.addSpacer();
  await monthTop(col(w, 7), d, L, C, W - 34, n);
}
async function extraLarge(w, x, L, C, wide) {
  const [W, H] = sizeOf(wide ? "xl" : "tall");
  if (VER > 1 && !x.d.days) return void text(w, L.upd, 15, C[2], "semibold", { lines: 5 });
  if (VER === 2) return tallRings(w, x, L, C, W, H, wide);
  if (VER === 3) return tallMonth(w, x, L, C, W, H, wide);
  return wide ? large(w, x, L, C, true) : tallToday(w, x, L, C, W, H);
}

async function large(w, x, L, C, xl) {
  const { d } = x;
  w.setPadding(16, 17, 15, 17);
  if (xl) {
    const r = w.addStack();
    r.layoutHorizontally();
    r.spacing = 26;
    const a = col(r), b = col(r, 9);
    a.size = new Size(300, 0);
    headline(a, x, 14, C, L);
    text(a, dur(d.total), 54, C[2], "round");
    a.addSpacer();
    const i = a.addImage(weekBars(d, L, C, 300, 150));
    i.imageSize = new Size(300, 150);
    for (const s of d.sessions.slice(-5).reverse()) await sessionRow(b, s, L, C, true);
    if (!d.sessions.length) await topWeek(b, d, L, C, 5);
    b.addSpacer();
  } else {
    const r = w.addStack();
    r.layoutHorizontally();
    r.bottomAlignContent();
    const a = col(r);
    headline(a, x, 13, C, L);
    text(a, dur(d.total), 44, C[2], "round");
    r.addSpacer();
    const i = r.addImage(weekBars(d, L, C, 168, 82));
    i.imageSize = new Size(168, 82);
    w.addSpacer(12);
    const b = col(w, 8), n = sizeOf("xl")[1] > 370 ? 4 : 3, list = d.sessions.slice(-n).reverse();
    for (const s of list) await sessionRow(b, s, L, C, true);
    if (!list.length) await topWeek(b, d, L, C, n);
    else if (d.sessions.length > n) text(b, `+${d.sessions.length - n} ${L.more}`, 11, C[3]);
    w.addSpacer();
  }
  if (xl) w.addSpacer();
  footer(w, d, L, C, sizeOf(xl ? "xl" : "tall")[0] - 34, xl);
}
// a day without play shows what the week was about
async function topWeek(to, d, L, C, n) {
  text(to, `${L.none} · ${L.week}`, 12, C[3], "semibold");
  for (const g of (d.top || []).slice(0, n)) {
    const r = row(to, 10), img = await picture(g.app, "cover", 120);
    if (img) {
      const i = r.addImage(img);
      i.imageSize = new Size(28, 42);
      i.cornerRadius = 4;
      i.applyFillingContentMode();
    }
    text(r, g.name, 14, C[2], "semibold");
    r.addSpacer();
    const e = row(r);
    e.size = new Size(50, 0);
    e.addSpacer();
    text(e, dur(g.total), 16, C[2], "round");
  }
}

function lockScreen(w, x, L, fam) {
  const { d } = x, live = d.sessions.find((s) => s.live), white = "#ffffff";
  if (fam === "accessoryInline") return void text(w, `${L.today} ${dur(d.total)}${live ? " · " + live.name : ""}`, 12, white);
  if (fam === "accessoryCircular") {
    w.addAccessoryWidgetBackground = true;
    const a = col(w);
    const r1 = row(a);
    r1.addSpacer();
    const i = r1.addImage(SFSymbol.named(live ? "gamecontroller.fill" : "gamecontroller").image);
    i.imageSize = new Size(20, 16);
    i.tintColor = Color.white();
    r1.addSpacer();
    const r2 = row(a);
    r2.addSpacer();
    text(r2, dur(d.total), 16, white, "round", { min: 0.5 });
    r2.addSpacer();
    return;
  }
  const s = live || d.sessions[d.sessions.length - 1] || d.last;
  text(w, `${L.today} ${dur(d.total)}`, 16, white, "round");
  if (s) text(w, s.name, 13, white, "semibold");
  if (s) text(w, live ? `${clock(s.start)} · ${s.paused ? L.afk : L.live}` : `${clock(s.start)}–${clock(s.end)}`, 12, new Color("#ffffff", 0.75));
}

async function build(family) {
  const w = new ListWidget(), { d, stale } = await loadData(), L = TX[(d && d.lang) || "vi"] || TX.vi;
  MIN = L.min;
  const forced = PARAMS.find((p) => TH[p]), key = forced || (d && TH[d.theme] ? d.theme : "dark"), C = TH[key];
  const g = new LinearGradient();
  g.colors = [new Color(C[0]), new Color(C[1])];
  g.locations = [0, 0.75];
  w.backgroundGradient = g;
  w.url = BASE + "/#lich";
  w.refreshAfterDate = new Date(Date.now() + (d && !stale && d.sessions.some((s) => s.live) ? 5 : 15) * 60e3);
  if (!d) {
    text(w, "GameLog", 16, C[2], "bold");
    text(w, L.off, 12, C[3], "regular", { lines: 5 });
    return w;
  }
  // a copy from an earlier day is shown under that day's name, never as today's play
  const x = { d, stale, today: d.day === dayKey(new Date()) };
  if (family.startsWith("accessory")) {
    if (!x.today) x.d = { ...d, total: 0, sessions: [] };
    lockScreen(w, x, L, family);
    return w;
  }
  // a home-screen size this script does not know yet gets the tall layout: it can only be a bigger one
  const lay = PARAMS.find((p) => ["small", "medium", "large", "xl", "tall"].includes(p)) || { small: "small", medium: "medium", large: "large", extraLarge: "xl" }[family] || "tall";
  if (lay === "small") await small(w, x, L, C);
  else if (lay === "medium") await medium(w, x, L, C);
  else if (lay === "large") await large(w, x, L, C);
  else await extraLarge(w, x, L, C, lay === "xl");
  return w;
}

if (config.runsInWidget || config.runsInAccessoryWidget) {
  Script.setWidget(await build(config.widgetFamily || "medium"));
} else {
  // run inside Scriptable: choose a version and look at it
  const V = [
    ["2×2 · 1 Số / Figures", "small", 1, "presentSmall"],
    ["2×2 · 2 Vòng 24 giờ / 24-hour ring", "small", 2, "presentSmall"],
    ["2×2 · 3 Cột 7 ngày / 7 days", "small", 3, "presentSmall"],
    ...(Device.isPad() ? [["extraLarge", "presentExtraLarge", "XL"]] : []).concat([["extraLargePortrait", "presentExtraLargePortrait", "4×6"]]).flatMap(([f, p, n]) => [
      [`${n} · 1 Hôm nay / Today`, f, 1, p],
      [`${n} · 2 Vòng tròn / Rings`, f, 2, p],
      [`${n} · 3 Lịch tháng / Month`, f, 3, p],
    ]),
    ["Vừa / Medium", "medium", 1, "presentMedium"],
    ["Lớn / Large", "large", 1, "presentLarge"],
  ];
  const a = new Alert();
  a.title = "GameLog";
  a.message = "Xem thử mẫu nào? Số đứng trước tên mẫu là số điền vào Parameter của widget.\nPreview which version? Its number goes into the widget's Parameter.";
  for (const v of V) a.addAction(v[0]);
  a.addCancelAction("Đóng / Close");
  const i = await a.presentSheet();
  if (i >= 0) {
    const [, f, v, show] = V[i];
    VER = v;
    const w = await build(f);
    if (w[show]) await w[show]();
    else await w.presentLarge(); // Scriptable before 1.8 has no 4×6 preview
  }
}
Script.complete();
