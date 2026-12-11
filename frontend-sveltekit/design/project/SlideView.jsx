/* ============================================================
   Trivialize — SlideView (renders one slide at 1280x720 logical)
   Parent scales via transform. Text is inline-editable when editable.
   ============================================================ */
const SLIDE_W = 1280, SLIDE_H = 720;

function EditableText({ value, onCommit, editable, placeholder, className, style, tag = "div" }) {
  const ref = useRef(null);
  useEffect(() => {
    const el = ref.current;
    if (el && document.activeElement !== el && el.textContent !== (value || "")) el.textContent = value || "";
  }, [value]);
  const Tag = tag;
  return (
    <Tag ref={ref} className={"slide-edit " + (className || "")} data-ph={placeholder || ""}
      contentEditable={editable} suppressContentEditableWarning spellCheck={false}
      onInput={editable ? (e) => onCommit(e.currentTarget.textContent) : undefined}
      onBlur={editable ? (e) => onCommit(e.currentTarget.textContent) : undefined}
      onMouseDown={editable ? (e) => e.stopPropagation() : undefined}
      style={{ outline: "none", cursor: editable ? "text" : "default", ...style }} />
  );
}

function sizeFor(text, big, mid, small) {
  const n = (text || "").length;
  if (n <= 30) return big; if (n <= 75) return mid; return small;
}

function SlideView({ slide, t, editable, onEdit }) {
  const s = slide;
  const accentKinds = { "round-title": 1, "questions-end": 1, "answers-start": 1, "round-end": 1, "event-end": 1, "event-title": 1 };
  const isAnswer = s.kind === "answer";
  const titleSize = s.layout === "statement" ? sizeFor(s.title, 104, 76, 54) : sizeFor(s.title, 64, 50, 40);

  const Kicker = (s.kicker || editable) ? (
    <EditableText value={s.kicker} editable={editable} onCommit={(v) => onEdit("kicker", v)} placeholder="Label" className="mono"
       style={{ fontFamily: "var(--ff-mono)", fontSize: 24, fontWeight: 700, letterSpacing: "0.14em", textTransform: "uppercase", color: t.accent, marginBottom: 22 }} />
  ) : null;

  const TitleEl = (
    <EditableText value={s.title} editable={editable} onCommit={(v) => onEdit("title", v)} placeholder="Title text"
       style={{ fontFamily: "var(--ff-serif)", fontWeight: 700, fontSize: titleSize, lineHeight: 1.08, letterSpacing: "-0.015em", color: t.fg, textWrap: "balance" }} />
  );

  const Body = (s.body || editable) ? (
    <EditableText value={s.body} editable={editable} onCommit={(v) => onEdit("body", v)} placeholder="Supporting line"
       style={{ fontSize: 28, lineHeight: 1.4, color: t.muted, marginTop: 24, fontWeight: 500, maxWidth: 900 }} />
  ) : null;

  const Options = s.options && s.options.length ? (
    <div style={{ marginTop: 30, display: "grid", gridTemplateColumns: s.options.length > 2 ? "1fr 1fr" : "1fr", gap: "14px 36px", maxWidth: 980 }}>
      {s.options.map((o, i) => (
        <div key={i} style={{ display: "flex", gap: 14, alignItems: "baseline", fontSize: 26, color: t.fg }}>
          <span style={{ fontFamily: "var(--ff-mono)", fontWeight: 700, color: t.accent, opacity: 0.8 }}>{String.fromCharCode(65 + i)}</span>
          <span>{o}</span>
        </div>
      ))}
    </div>
  ) : null;

  const Answer = isAnswer ? (
    <div style={{ marginTop: 30 }}>
      <div className="mono" style={{ fontSize: 20, fontWeight: 700, letterSpacing: "0.14em", textTransform: "uppercase", color: t.muted, marginBottom: 14 }}>Answer</div>
      <div style={{ display: "inline-flex", alignItems: "center", gap: 18, background: t.accent, color: t.accentFg, padding: "18px 30px", borderRadius: 14 }}>
        <svg viewBox="0 0 24 24" width="34" height="34" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round"><path d="M5 12.5l4.5 4.5L19 7" /></svg>
        <EditableText value={s.answer} editable={editable} onCommit={(v) => onEdit("answer", v)} placeholder="Answer"
          style={{ fontFamily: "var(--ff-serif)", fontWeight: 700, fontSize: sizeFor(s.answer, 60, 46, 36), lineHeight: 1.1 }} />
      </div>
    </div>
  ) : null;

  const Image = (
    <div style={{ width: "100%", height: "100%", borderRadius: 18, background: t.panel,
      backgroundImage: `repeating-linear-gradient(45deg, transparent, transparent 12px, ${t.grid} 12px, ${t.grid} 13px)`,
      display: "flex", alignItems: "center", justifyContent: "center", border: `2px dashed ${t.line}` }}>
      <span className="mono" style={{ color: t.muted, fontSize: 20 }}>image</span>
    </div>
  );

  // ---- layout shells ----
  const PAD = 96;
  let inner;
  const textCol = (align) => (
    <div style={{ display: "flex", flexDirection: "column", justifyContent: "center", alignItems: align === "center" ? "center" : "flex-start", textAlign: align === "center" ? "center" : "left", height: "100%" }}>
      {Kicker}
      {TitleEl}
      {Body}{!isAnswer && Options}{Answer}
    </div>
  );

  if (s.layout === "statement") inner = <div style={{ padding: PAD, height: "100%" }}>{textCol("center")}</div>;
  else if (s.layout === "center") inner = <div style={{ padding: PAD, height: "100%" }}>{textCol("center")}</div>;
  else if (s.layout === "left") inner = <div style={{ padding: PAD, height: "100%" }}>{textCol("left")}</div>;
  else if (s.layout === "image-left" || s.layout === "image-right") {
    const img = <div style={{ padding: s.layout === "image-left" ? `${PAD}px 0 ${PAD}px ${PAD}px` : `${PAD}px ${PAD}px ${PAD}px 0` }}>{Image}</div>;
    const txt = <div style={{ padding: `${PAD}px ${PAD}px` }}>{textCol("left")}</div>;
    inner = <div style={{ display: "grid", gridTemplateColumns: "44% 56%", height: "100%" }}>
      {s.layout === "image-left" ? <>{img}{txt}</> : <>{txt}{img}</>}
    </div>;
  }

  return (
    <div style={{ width: SLIDE_W, height: SLIDE_H, background: t.bg, color: t.fg, position: "relative", overflow: "hidden",
      ...(accentKinds[s.kind] ? { backgroundImage: `radial-gradient(circle at 88% 12%, ${t.grid}, transparent 38%)` } : {}) }}>
      {inner}
      {/* footer rule */}
      <div style={{ position: "absolute", left: PAD, right: PAD, bottom: 46, display: "flex", justifyContent: "space-between", alignItems: "center", color: t.muted }}>
        <span className="mono" style={{ fontSize: 16, letterSpacing: "0.1em" }}>{(KIND_META[s.kind] || {}).label || ""}</span>
        <span style={{ width: 40, height: 4, borderRadius: 99, background: t.accent }} />
      </div>
    </div>
  );
}

Object.assign(window, { SlideView, EditableText, SLIDE_W, SLIDE_H });
