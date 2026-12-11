/* ============================================================
   Screen 7 — Event slide deck editor
   Rail (reorder / insert / remove) · editable canvas · per-slide
   design panel · deck theme selector · present mode.
   ============================================================ */

function LayoutIcon({ id, color, dim }) {
  const c = color, d = dim || "currentColor";
  const bar = (x, y, w, h, fill) => <rect x={x} y={y} width={w} height={h} rx="1.5" fill={fill} />;
  return (
    <svg viewBox="0 0 40 28" width="38" height="26" style={{ display: "block" }}>
      <rect x="0.5" y="0.5" width="39" height="27" rx="3" fill="none" stroke={d} strokeWidth="1" />
      {id === "statement" && <>{bar(10, 11, 20, 4, c)}{bar(14, 17, 12, 2, d)}</>}
      {id === "center" && <>{bar(13, 7, 14, 3, c)}{bar(9, 13, 22, 2, d)}{bar(11, 17, 18, 2, d)}</>}
      {id === "left" && <>{bar(6, 7, 12, 3, c)}{bar(6, 13, 20, 2, d)}{bar(6, 17, 16, 2, d)}</>}
      {id === "image-left" && <>{bar(5, 6, 14, 16, c)}{bar(23, 9, 12, 3, d)}{bar(23, 15, 11, 2, d)}{bar(23, 19, 9, 2, d)}</>}
      {id === "image-right" && <>{bar(21, 6, 14, 16, c)}{bar(5, 9, 12, 3, d)}{bar(5, 15, 11, 2, d)}{bar(5, 19, 9, 2, d)}</>}
    </svg>
  );
}

const Thumb = React.memo(function Thumb({ slide, t, i, active, onSelect, onDelete, onDup, onDragStart, onDragOver, onDrop, over }) {
  const sc = 150 / SLIDE_W;
  const n = i + 1;
  return (
    <div draggable onDragStart={() => onDragStart(i)} onDragOver={(e) => onDragOver(e, i)} onDrop={() => onDrop(i)}
      onClick={() => onSelect(i)} className="thumb"
      style={{ position: "relative", cursor: "pointer", borderRadius: 8, padding: 3,
        background: active ? "var(--accent-soft)" : "transparent",
        boxShadow: active ? "0 0 0 2px var(--accent)" : "none", outline: over ? "2px dashed var(--accent)" : "none" }}>
      <div className="row gap6" style={{ padding: "1px 3px 4px", alignItems: "center" }}>
        <span className="mono" style={{ fontSize: 10, color: active ? "var(--accent-deep)" : "var(--ink-ghost)", width: 18 }}>{String(n).padStart(2, "0")}</span>
        <span style={{ fontSize: 10.5, fontWeight: 600, color: "var(--ink-faint)", whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis", flex: 1 }}>{(KIND_META[slide.kind] || {}).label}</span>
        <span className="thumb-acts" style={{ display: "none", gap: 2 }}>
          <button onClick={e => { e.stopPropagation(); onDup(i); }} title="Duplicate" style={tbBtn}><Icon d={I.copy} size={11} /></button>
          <button onClick={e => { e.stopPropagation(); onDelete(i); }} title="Delete" style={tbBtn}><Icon d={I.trash} size={11} /></button>
        </span>
      </div>
      <div style={{ width: 150, height: SLIDE_H * sc, borderRadius: 5, overflow: "hidden", border: "1px solid var(--line)", position: "relative", pointerEvents: "none" }}>
        <div style={{ transform: `scale(${sc})`, transformOrigin: "top left", width: SLIDE_W, height: SLIDE_H }}>
          <SlideView slide={slide} t={t} editable={false} onEdit={() => {}} />
        </div>
      </div>
    </div>
  );
});
const tbBtn = { width: 18, height: 18, display: "grid", placeItems: "center", border: "none", background: "var(--surface)", borderRadius: 4, color: "var(--ink-faint)", cursor: "pointer", padding: 0, boxShadow: "var(--shadow-sm)" };

function DeckEditor({ event, deck, setDeck, theme, back, backToEvent, regen, push }) {
  const [sel, setSel] = useState(0);
  const [present, setPresent] = useState(false);
  const [scale, setScale] = useState(0.5);
  const [dragIdx, setDragIdx] = useState(null);
  const [overIdx, setOverIdx] = useState(null);
  const canvasRef = useRef(null);
  const railRef = useRef(null);

  const slides = deck.slides;
  const t = DECK_THEMES[deck.theme] || DECK_THEMES.catalog;
  const cur = slides[Math.min(sel, slides.length - 1)] || slides[0];

  useEffect(() => {
    const fit = () => {
      const el = canvasRef.current; if (!el) return;
      const w = el.clientWidth - 64, h = el.clientHeight - 64;
      setScale(Math.max(0.15, Math.min(w / SLIDE_W, h / SLIDE_H)));
    };
    fit(); const ro = new ResizeObserver(fit); if (canvasRef.current) ro.observe(canvasRef.current);
    return () => ro.disconnect();
  }, []);

  useEffect(() => {
    const k = (e) => {
      if (document.activeElement && document.activeElement.isContentEditable) return;
      if (e.key === "ArrowRight" || e.key === "ArrowDown") { e.preventDefault(); setSel(s => Math.min(slides.length - 1, s + 1)); }
      if (e.key === "ArrowLeft" || e.key === "ArrowUp") { e.preventDefault(); setSel(s => Math.max(0, s - 1)); }
      if (present && e.key === "Escape") setPresent(false);
    };
    window.addEventListener("keydown", k); return () => window.removeEventListener("keydown", k);
  }, [slides.length, present]);

  const slidesRef = useRef(slides); slidesRef.current = slides;
  const dragRef = useRef(null);
  const curIdRef = useRef(null); curIdRef.current = cur && cur.id;
  const mut = useCallback((fn) => setDeck(d => ({ ...d, slides: fn(d.slides) })), []);
  const updateCur = useCallback((field, val) => mut(ss => ss.map(s => s.id === curIdRef.current ? { ...s, [field]: val } : s)), [mut]);
  const patchCur = (patch) => mut(ss => ss.map(s => s.id === cur.id ? { ...s, ...patch } : s));
  const onSelect = useCallback((i) => setSel(i), []);
  const insertAt = useCallback((i) => { mut(ss => { const n = [...ss]; n.splice(i, 0, blankSlide()); return n; }); setSel(i); push("Slide inserted"); }, [mut, push]);
  const del = useCallback((i) => { const len = slidesRef.current.length; if (len <= 1) return; mut(ss => ss.filter((_, j) => j !== i)); setSel(s => s > i ? s - 1 : Math.min(s, len - 2)); }, [mut]);
  const dup = useCallback((i) => { mut(ss => { const n = [...ss]; n.splice(i + 1, 0, mkSlide({ ...ss[i], id: undefined })); return n; }); setSel(i + 1); push("Slide duplicated"); }, [mut, push]);
  const onDragStart = useCallback((i) => { dragRef.current = i; }, []);
  const onDragOver = useCallback((e, i) => { e.preventDefault(); setOverIdx(i); }, []);
  const onDrop = useCallback((i) => { const from = dragRef.current; if (from != null && from !== i) { mut(ss => { const n = [...ss]; const [m] = n.splice(from, 1); n.splice(i, 0, m); return n; }); setSel(i); } dragRef.current = null; setOverIdx(null); }, [mut]);

  // present mode
  if (present) {
    const psc = Math.min(window.innerWidth / SLIDE_W, window.innerHeight / SLIDE_H);
    return (
      <div style={{ position: "fixed", inset: 0, background: "#000", zIndex: 200, display: "grid", placeItems: "center" }}
        onClick={() => setSel(s => Math.min(slides.length - 1, s + 1))}>
        <div style={{ width: SLIDE_W * psc, height: SLIDE_H * psc, overflow: "hidden" }}><div style={{ transform: `scale(${psc})`, transformOrigin: "top left" }}><SlideView slide={cur} t={t} editable={false} onEdit={() => {}} /></div></div>
        <div style={{ position: "fixed", top: 16, right: 16, display: "flex", gap: 8 }} onClick={e => e.stopPropagation()}>
          <span className="mono" style={{ color: "#fff", fontSize: 13, alignSelf: "center", opacity: .7 }}>{sel + 1} / {slides.length}</span>
          <button onClick={() => setPresent(false)} className="btn sm">Exit</button>
        </div>
        <div style={{ position: "fixed", bottom: 16, left: "50%", transform: "translateX(-50%)", display: "flex", gap: 10 }} onClick={e => e.stopPropagation()}>
          <button onClick={() => setSel(s => Math.max(0, s - 1))} className="btn icon"><Icon d={I.chevL} size={18} /></button>
          <button onClick={() => setSel(s => Math.min(slides.length - 1, s + 1))} className="btn icon"><Icon d={I.chevR} size={18} /></button>
        </div>
      </div>
    );
  }

  return (
    <div style={{ flex: 1, display: "flex", flexDirection: "column", minHeight: 0 }}>
      <PageHead crumbs={[{ label: "Events", onClick: back }, { label: event.title, onClick: backToEvent }, { label: "Slide deck" }]}
        title="Slide deck"
        right={<div className="row gap10">
          <div className="row gap6" style={{ paddingRight: 4 }}>
            {Object.keys(DECK_THEMES).map(k => {
              const th = DECK_THEMES[k]; const on = deck.theme === k;
              return <button key={k} title={th.name} onClick={() => setDeck(d => ({ ...d, theme: k }))}
                style={{ width: 26, height: 26, borderRadius: 7, cursor: "pointer", background: th.bg, border: on ? "2px solid var(--accent)" : "1px solid var(--line-strong)", position: "relative", padding: 0 }}>
                <span style={{ position: "absolute", right: 3, bottom: 3, width: 8, height: 8, borderRadius: 99, background: th.accent }} />
              </button>;
            })}
          </div>
          <Button variant="ghost" icon={I.refresh} onClick={regen}>Regenerate</Button>
          <Button variant="ghost" icon={I.eye} onClick={() => setPresent(true)}>Present</Button>
          <Button variant="primary" icon={I.check} onClick={backToEvent}>Done</Button>
        </div>} />

      <div style={{ flex: 1, display: "flex", minHeight: 0 }}>
        {/* rail */}
        <div ref={railRef} style={{ width: 196, flex: "0 0 196px", borderRight: "1px solid var(--line)", background: "var(--surface)", overflowY: "auto", padding: "10px 8px 30px" }}>
          <div className="row" style={{ justifyContent: "space-between", padding: "2px 6px 8px" }}>
            <span className="label">{slides.length} slides</span>
          </div>
          {slides.map((s, i) => (
            <React.Fragment key={s.id}>
              <InsertLine onClick={() => insertAt(i)} />
              <Thumb slide={s} t={t} i={i} active={i === sel} over={overIdx === i}
                onSelect={onSelect} onDelete={del} onDup={dup}
                onDragStart={onDragStart} onDragOver={onDragOver} onDrop={onDrop} />
            </React.Fragment>
          ))}
          <InsertLine onClick={() => insertAt(slides.length)} />
        </div>

        {/* canvas */}
        <div ref={canvasRef} style={{ flex: 1, minWidth: 0, display: "grid", placeItems: "center", background: "var(--paper-2)", position: "relative", padding: 32 }}>
          <div style={{ width: SLIDE_W * scale, height: SLIDE_H * scale, boxShadow: "var(--shadow-lg)", borderRadius: 6, overflow: "hidden", flex: "0 0 auto" }}>
            <div style={{ transform: `scale(${scale})`, transformOrigin: "top left" }}>
              <SlideView key={cur.id} slide={cur} t={t} editable onEdit={updateCur} />
            </div>
          </div>
          <div style={{ position: "absolute", bottom: 14, left: "50%", transform: "translateX(-50%)", display: "flex", alignItems: "center", gap: 10 }}>
            <button onClick={() => setSel(s => Math.max(0, s - 1))} disabled={sel === 0} className="btn icon sm"><Icon d={I.chevL} size={16} /></button>
            <span className="mono" style={{ fontSize: 12, color: "var(--ink-faint)", minWidth: 54, textAlign: "center" }}>{sel + 1} / {slides.length}</span>
            <button onClick={() => setSel(s => Math.min(slides.length - 1, s + 1))} disabled={sel === slides.length - 1} className="btn icon sm"><Icon d={I.chevR} size={16} /></button>
          </div>
        </div>

        {/* design panel */}
        <div style={{ width: 248, flex: "0 0 248px", borderLeft: "1px solid var(--line)", background: "var(--surface)", overflowY: "auto", padding: 16 }}>
          <div className="label" style={{ marginBottom: 4 }}>Design</div>
          <div className="muted" style={{ fontSize: 11.5, marginBottom: 16 }}>This slide · <span className="mono">{(KIND_META[cur.kind] || {}).label}</span></div>

          <div className="label" style={{ color: "var(--ink-ghost)", marginBottom: 8 }}>Layout</div>
          <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 7, marginBottom: 18 }}>
            {SLIDE_LAYOUTS.map(L => {
              const on = cur.layout === L.id;
              return (
                <button key={L.id} onClick={() => patchCur({ layout: L.id })}
                  style={{ padding: "9px 8px 7px", borderRadius: 9, cursor: "pointer", display: "flex", flexDirection: "column", alignItems: "center", gap: 5,
                    border: "1px solid " + (on ? "var(--accent)" : "var(--line-strong)"), background: on ? "var(--accent-soft)" : "var(--surface)" }}>
                  <span style={{ color: on ? "var(--accent)" : "var(--ink-faint)" }}><LayoutIcon id={L.id} color={on ? "var(--accent)" : "var(--ink-soft)"} dim="var(--line-strong)" /></span>
                  <span style={{ fontSize: 10.5, fontWeight: 600, color: on ? "var(--accent-deep)" : "var(--ink-soft)" }}>{L.label}</span>
                </button>
              );
            })}
          </div>

          <div className="label" style={{ color: "var(--ink-ghost)", marginBottom: 8 }}>Elements</div>
          <label className="row" style={{ justifyContent: "space-between", padding: "8px 10px", border: "1px solid var(--line)", borderRadius: 8, cursor: "pointer", marginBottom: 8 }}>
            <span className="row gap8" style={{ fontSize: 13, fontWeight: 600 }}><Icon d={I.image} size={15} />Image area</span>
            <input type="checkbox" checked={cur.image} onChange={e => { const im = e.target.checked; patchCur({ image: im, layout: im && cur.layout !== "image-left" && cur.layout !== "image-right" ? "image-left" : cur.layout }); }} />
          </label>

          <div className="divider" style={{ margin: "16px 0" }} />
          <div className="label" style={{ color: "var(--ink-ghost)", marginBottom: 8 }}>Slide</div>
          <div className="col gap6">
            <Button variant="ghost" size="sm" icon={I.copy} onClick={() => dup(sel)} style={{ justifyContent: "flex-start" }}>Duplicate slide</Button>
            <Button variant="ghost" size="sm" icon={I.plus} onClick={() => insertAt(sel + 1)} style={{ justifyContent: "flex-start" }}>Insert blank after</Button>
            <Button variant="ghost" size="sm" icon={I.trash} onClick={() => del(sel)} disabled={slides.length <= 1} style={{ justifyContent: "flex-start", color: "var(--accent)" }}>Delete slide</Button>
          </div>

          <div className="divider" style={{ margin: "16px 0" }} />
          <div className="faint" style={{ fontSize: 11.5, lineHeight: 1.5 }}>Click any text on the slide to edit it. Edits stay on the slide — your question bank isn’t touched.</div>
        </div>
      </div>
    </div>
  );
}

function InsertLine({ onClick }) {
  return (
    <div onClick={onClick} className="insline" style={{ height: 10, margin: "1px 0", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer", position: "relative" }}>
      <span className="insline-bar" style={{ display: "none", alignItems: "center", gap: 4, color: "var(--accent)" }}>
        <span style={{ flex: 1, height: 2, background: "var(--accent)", width: 40, borderRadius: 2 }} />
        <Icon d={I.plus} size={12} stroke={2.5} />
      </span>
    </div>
  );
}

window.DeckEditor = DeckEditor;
