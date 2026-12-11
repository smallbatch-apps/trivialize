/* ============================================================
   Trivialize — UI primitives, icons, helpers
   ============================================================ */
const { useState, useEffect, useRef, useCallback, useMemo } = React;

/* ---------- Icons (simple, single-stroke) ---------- */
function Icon({ d, fill, size, stroke = 1.7, style }) {
  return (
    <svg viewBox="0 0 24 24" width={size || 16} height={size || 16} fill={fill ? "currentColor" : "none"}
         stroke={fill ? "none" : "currentColor"} strokeWidth={stroke} strokeLinecap="round" strokeLinejoin="round" style={style}>
      {Array.isArray(d) ? d.map((p, i) => <path key={i} d={p} />) : <path d={d} />}
    </svg>
  );
}
const I = {
  search:   "M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14ZM20 20l-3.5-3.5",
  plus:     "M12 5v14M5 12h14",
  close:    "M6 6l12 12M18 6L6 18",
  check:    "M5 12.5l4.5 4.5L19 7",
  chevR:    "M9 6l6 6-6 6",
  chevD:    "M6 9l6 6 6-6",
  chevL:    "M15 6l-6 6 6 6",
  trash:    ["M4 7h16", "M9 7V5a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2", "M6 7l1 13a1 1 0 0 0 1 1h8a1 1 0 0 0 1-1l1-13"],
  grip:     ["M8 6h.01M8 12h.01M8 18h.01M14 6h.01M14 12h.01M14 18h.01"],
  image:    ["M3 5h18v14H3z", "M3 16l5-5 4 4 3-3 6 6", "M9 9.5a1.5 1.5 0 1 1-3 0 1.5 1.5 0 0 1 3 0Z"],
  star:     "M12 3.5l2.6 5.3 5.9.9-4.3 4.1 1 5.8L12 17l-5.2 2.6 1-5.8L3.5 9.7l5.9-.9L12 3.5Z",
  tagIcon:  ["M3 12V5a2 2 0 0 1 2-2h7l9 9-9 9-9-9Z", "M7.5 7.5h.01"],
  cal:      ["M4 6h16v15H4z", "M4 9h16", "M8 3v4M16 3v4"],
  layers:   ["M12 3l9 5-9 5-9-5 9-5Z", "M3 13l9 5 9-5"],
  pin:      ["M12 2a6 6 0 0 0-6 6c0 4 6 12 6 12s6-8 6-12a6 6 0 0 0-6-6Z", "M12 11a2 2 0 1 0 0-4 2 2 0 0 0 0 4Z"],
  list:     ["M8 6h13M8 12h13M8 18h13", "M3.5 6h.01M3.5 12h.01M3.5 18h.01"],
  google:   null,
  arrowR:   "M5 12h14M13 6l6 6-6 6",
  filter:   "M3 5h18l-7 8v6l-4 2v-8L3 5Z",
  sun:      ["M12 17a5 5 0 1 0 0-10 5 5 0 0 0 0 10Z", "M12 1v2M12 21v2M4.2 4.2l1.4 1.4M18.4 18.4l1.4 1.4M1 12h2M21 12h2M4.2 19.8l1.4-1.4M18.4 5.6l1.4-1.4"],
  moon:     "M20 14.5A8 8 0 0 1 9.5 4 7 7 0 1 0 20 14.5Z",
  dots:     ["M12 6h.01M12 12h.01M12 18h.01"],
  copy:     ["M9 9h11v11H9z", "M5 15V4h11"],
  logout:   ["M14 8V6a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h7a2 2 0 0 0 2-2v-2", "M9 12h12M18 9l3 3-3 3"],
  user:     ["M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8Z", "M5 21a7 7 0 0 1 14 0"],
  bolt:     "M13 2L4 14h7l-1 8 9-12h-7l1-8Z",
  spark:    "M12 4l1.6 5.4L19 11l-5.4 1.6L12 18l-1.6-5.4L5 11l5.4-1.6L12 4Z",
  clock:    ["M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18Z", "M12 7.5V12l3 2"],
  eye:      ["M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7-10-7-10-7Z", "M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6Z"],
  refresh:  ["M20.5 12a8.5 8.5 0 1 1-2.6-6.1", "M20.5 4.5V9h-4.5"],
  pencil:   ["M4 20h4L18.5 9.5l-4-4L4 16v4Z", "M13.5 6.5l4 4"],
  warn:     ["M12 3 2 20h20L12 3Z", "M12 10v4", "M12 17h.01"],
  slides:   ["M3 4h18v12H3z", "M9 20h6", "M12 16v4"],
};
function GoogleG({ size = 16 }) {
  return (
    <svg width={size} height={size} viewBox="0 0 48 48">
      <path fill="#EA4335" d="M24 9.5c3.5 0 6.6 1.2 9 3.6l6.7-6.7C35.6 2.6 30.1 0 24 0 14.6 0 6.4 5.4 2.5 13.3l7.8 6.1C12.2 13.4 17.6 9.5 24 9.5Z"/>
      <path fill="#4285F4" d="M46.5 24.5c0-1.6-.1-3.1-.4-4.5H24v9h12.7c-.6 3-2.3 5.5-4.8 7.2l7.5 5.8C43.7 38 46.5 31.9 46.5 24.5Z"/>
      <path fill="#FBBC05" d="M10.3 28.6c-.5-1.5-.8-3-.8-4.6s.3-3.1.8-4.6l-7.8-6.1C.9 16.5 0 20.1 0 24s.9 7.5 2.5 10.7l7.8-6.1Z"/>
      <path fill="#34A853" d="M24 48c6.1 0 11.3-2 15-5.5l-7.5-5.8c-2 1.4-4.7 2.3-7.5 2.3-6.4 0-11.8-3.9-13.7-9.4l-7.8 6.1C6.4 42.6 14.6 48 24 48Z"/>
    </svg>
  );
}

/* ---------- Tag color system (pastel fill + strong dark label) ---------- */
function tagColors(hue, theme) {
  if (theme === "dark") {
    return {
      bg: `oklch(0.33 0.055 ${hue})`,
      fg: `oklch(0.88 0.075 ${hue})`,
      bd: `oklch(0.44 0.07 ${hue})`,
      dot: `oklch(0.72 0.12 ${hue})`,
      solid: `oklch(0.66 0.12 ${hue})`,
    };
  }
  return {
    bg: `oklch(0.935 0.045 ${hue})`,
    fg: `oklch(0.40 0.10 ${hue})`,
    bd: `oklch(0.86 0.055 ${hue})`,
    dot: `oklch(0.62 0.13 ${hue})`,
    solid: `oklch(0.55 0.13 ${hue})`,
  };
}
const TAG_BY_ID = Object.fromEntries(TAGS.map(t => [t.id, t]));

function Tag({ id, theme, onClick, onRemove, active, dot = true, size }) {
  const t = TAG_BY_ID[id];
  if (!t) return null;
  const c = tagColors(t.hue, theme);
  const style = {
    background: c.bg, color: c.fg, borderColor: active ? c.dot : c.bd,
    boxShadow: active ? `0 0 0 1.5px ${c.dot}` : "none",
    height: size === "lg" ? 24 : undefined, fontSize: size === "lg" ? 12.5 : undefined,
  };
  return (
    <span className={"tag" + (onClick ? " clickable" : "")} style={style} onClick={onClick}>
      {dot && <span className="dot" style={{ background: c.dot }} />}
      {t.name}
      {onRemove && <span className="x" onClick={(e) => { e.stopPropagation(); onRemove(); }}><Icon d={I.close} size={11} stroke={2.4} /></span>}
    </span>
  );
}

/* ---------- Type badge ---------- */
const TYPE_ICON = { simple: I.check, mc: I.list, multi: I.layers, tf: I.bolt };
function TypeBadge({ type, mono = true }) {
  const t = TYPES[type];
  if (!t) return null;
  return (
    <span className="tbadge"><Icon d={TYPE_ICON[type]} size={11} stroke={2} />{mono ? t.short : t.label}</span>
  );
}

/* ---------- Button ---------- */
function Button({ variant = "", size = "", icon, iconRight, children, ...rest }) {
  return (
    <button className={`btn ${variant} ${size}`.trim()} {...rest}>
      {icon && <Icon d={icon} size={size === "sm" ? 14 : 15} />}
      {children}
      {iconRight && <Icon d={iconRight} size={size === "sm" ? 14 : 15} />}
    </button>
  );
}

/* ---------- Modal / Confirm ---------- */
function Modal({ children, onClose, width = 480 }) {
  useEffect(() => {
    const k = (e) => { if (e.key === "Escape") onClose && onClose(); };
    window.addEventListener("keydown", k); return () => window.removeEventListener("keydown", k);
  }, [onClose]);
  return (
    <div className="scrim" onMouseDown={(e) => { if (e.target === e.currentTarget) onClose && onClose(); }}>
      <div className="modal" style={{ width }}>{children}</div>
    </div>
  );
}
function Confirm({ title, body, confirmLabel = "Delete", danger = true, onConfirm, onClose }) {
  return (
    <Modal onClose={onClose} width={400}>
      <div style={{ padding: "22px 22px 18px" }}>
        <h3 style={{ fontSize: 19 }}>{title}</h3>
        <p style={{ color: "var(--ink-soft)", marginTop: 8, marginBottom: 0, lineHeight: 1.5 }}>{body}</p>
      </div>
      <div className="row gap8" style={{ justifyContent: "flex-end", padding: "12px 18px", borderTop: "1px solid var(--line)" }}>
        <Button variant="ghost" onClick={onClose}>Cancel</Button>
        <Button variant={danger ? "danger" : "primary"} onClick={() => { onConfirm(); onClose(); }}>{confirmLabel}</Button>
      </div>
    </Modal>
  );
}

/* ---------- Toast ---------- */
function useToasts() {
  const [items, setItems] = useState([]);
  const push = useCallback((msg) => {
    const id = Math.random().toString(36).slice(2);
    setItems(s => [...s, { id, msg }]);
    setTimeout(() => setItems(s => s.filter(t => t.id !== id)), 2400);
  }, []);
  const node = (
    <div style={{ position: "fixed", bottom: 18, left: "50%", transform: "translateX(-50%)", zIndex: 80, display: "flex", flexDirection: "column", gap: 8, alignItems: "center", pointerEvents: "none" }}>
      {items.map(t => (
        <div key={t.id} className="pop" style={{ background: "var(--ink)", color: "var(--paper)", padding: "9px 16px", borderRadius: 99, fontSize: 13, fontWeight: 600, boxShadow: "var(--shadow-md)", display: "flex", alignItems: "center", gap: 8 }}>
          <Icon d={I.check} size={14} stroke={2.5} style={{ color: "var(--ok)" }} />{t.msg}
        </div>
      ))}
    </div>
  );
  return [push, node];
}

/* ---------- misc helpers ---------- */
function correctCount(q) {
  if (q.type === "simple") return q.answers.length;
  return q.answers.filter(a => a.correct).length;
}
function answerSummary(q) {
  if (q.type === "tf") { const c = q.answers.find(a => a.correct); return c ? c.text : "—"; }
  if (q.type === "simple") return q.answers.map(a => a.text).join(" / ");
  const c = q.answers.filter(a => a.correct).map(a => a.text);
  return c.join(", ");
}
function fmtDate(iso) {
  const d = new Date(iso + "T00:00:00");
  return d.toLocaleDateString("en-GB", { weekday: "short", day: "numeric", month: "short" });
}
const STATUS = {
  draft:     { label: "Draft",     hue: 70,  solid: false },
  published: { label: "Published", hue: 250, solid: true },
  completed: { label: "Completed", hue: 150, solid: false },
};
function StatusPill({ status, theme }) {
  const s = STATUS[status]; const c = tagColors(s.hue, theme);
  return (
    <span style={{ display: "inline-flex", alignItems: "center", gap: 6, height: 22, padding: "0 10px", borderRadius: 99, fontSize: 11.5, fontWeight: 700,
      background: s.solid ? c.solid : c.bg, color: s.solid ? "white" : c.fg, border: `1px solid ${s.solid ? c.solid : c.bd}` }}>
      <span style={{ width: 6, height: 6, borderRadius: 99, background: s.solid ? "white" : c.dot }} />{s.label}
    </span>
  );
}

/* ---------- usage / time helpers ---------- */
function relativeTime(iso) {
  if (!iso) return "";
  const then = new Date(iso + "T00:00:00").getTime();
  const d = Math.round((Date.now() - then) / 86400000);
  if (d < 0) { const a = -d; return a < 7 ? `in ${a}d` : `in ${Math.round(a / 7)}w`; }
  if (d === 0) return "today";
  if (d === 1) return "yesterday";
  if (d < 7) return `${d}d ago`;
  if (d < 14) return "last week";
  if (d < 60) return `${Math.round(d / 7)}w ago`;
  if (d < 365) return `${Math.round(d / 30)}mo ago`;
  return `${Math.round(d / 365)}y ago`;
}
function buildUsageMap(events) {
  const today = new Date().toISOString().slice(0, 10);
  const m = {};
  events.forEach(e => {
    const occurred = e.status === "completed" || e.date < today;
    const qids = new Set(e.rounds.flatMap(r => r.questionIds));
    qids.forEach(qid => { (m[qid] = m[qid] || []).push({ eventId: e.id, title: e.title, seriesId: e.seriesId, date: e.date, status: e.status, occurred }); });
  });
  Object.values(m).forEach(arr => arr.sort((a, b) => b.date.localeCompare(a.date)));
  return m;
}
function nextQid(questions) {
  let n = 100; questions.forEach(q => { const v = parseInt(q.id.slice(2)); if (v > n) n = v; });
  return "Q-" + String(n + 1).padStart(4, "0");
}
const SERIES_BY_ID = Object.fromEntries(SERIES.map(s => [s.id, s]));

Object.assign(window, {
  Icon, I, GoogleG, tagColors, TAG_BY_ID, Tag, TypeBadge, TYPE_ICON, Button,
  Modal, Confirm, useToasts, correctCount, answerSummary, fmtDate, STATUS, StatusPill,
  relativeTime, buildUsageMap, nextQid, SERIES_BY_ID,
});
