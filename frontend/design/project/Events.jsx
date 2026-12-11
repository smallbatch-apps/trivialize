/* ============================================================
   Screens 4 + 5 + 6 — Series/Events index, Event detail, Planner
   ============================================================ */

/* ---------------- shared: page header ---------------- */
function PageHead({ crumbs, title, right, sub }) {
  return (
    <div style={{ padding: "18px 24px 16px", borderBottom: "1px solid var(--line)", background: "var(--surface)", flex: "0 0 auto" }}>
      {crumbs && (
        <div className="row gap6" style={{ marginBottom: 8, fontSize: 12.5, color: "var(--ink-faint)" }}>
          {crumbs.map((c, i) => (
            <React.Fragment key={i}>
              {i > 0 && <Icon d={I.chevR} size={13} style={{ color: "var(--ink-ghost)" }} />}
              {c.onClick ? <button onClick={c.onClick} style={{ background: "none", border: "none", color: "var(--ink-faint)", cursor: "pointer", font: "inherit", fontWeight: 600, padding: 0 }} onMouseEnter={e => e.target.style.color = "var(--accent)"} onMouseLeave={e => e.target.style.color = "var(--ink-faint)"}>{c.label}</button>
                : <span style={{ fontWeight: 600, color: "var(--ink-soft)" }}>{c.label}</span>}
            </React.Fragment>
          ))}
        </div>
      )}
      <div className="row" style={{ justifyContent: "space-between", alignItems: "flex-end", gap: 16, flexWrap: "wrap" }}>
        <div>
          <h1 style={{ fontSize: 28, letterSpacing: "-0.02em", whiteSpace: "nowrap" }}>{title}</h1>
          {sub && <div className="muted" style={{ marginTop: 4, fontSize: 13.5 }}>{sub}</div>}
        </div>
        {right}
      </div>
    </div>
  );
}

/* ---------------- Screen 4 — Series & events index ---------------- */
function EventsIndex({ events, theme, openEvent, push, setEvents }) {
  const [newEvtFor, setNewEvtFor] = useState(null);

  const bySeries = SERIES.map(s => ({ ...s, events: events.filter(e => e.seriesId === s.id).sort((a, b) => b.date.localeCompare(a.date)) }));
  const orphans = events.filter(e => !SERIES.some(s => s.id === e.seriesId));

  const fillStat = (e) => {
    const filled = e.rounds.reduce((n, r) => n + r.questionIds.length, 0);
    const target = e.rounds.reduce((n, r) => n + r.target, 0);
    return { filled, target, rounds: e.rounds.length };
  };

  const EventCard = ({ e }) => {
    const st = fillStat(e);
    const pct = st.target ? Math.round((st.filled / st.target) * 100) : 0;
    return (
      <button onClick={() => openEvent(e.id)} className="evtcard"
        style={{ display: "grid", gridTemplateColumns: "auto 1fr auto auto", alignItems: "center", gap: 18, width: "100%", textAlign: "left",
          padding: "14px 18px", background: "var(--surface)", border: "1px solid var(--line)", borderRadius: 10, cursor: "pointer", transition: ".12s", font: "inherit" }}
        onMouseEnter={e => { e.currentTarget.style.borderColor = "var(--line-strong)"; e.currentTarget.style.boxShadow = "var(--shadow-sm)"; }}
        onMouseLeave={e => { e.currentTarget.style.borderColor = "var(--line)"; e.currentTarget.style.boxShadow = "none"; }}>
        <div style={{ width: 50, textAlign: "center", flex: "0 0 auto" }}>
          <div className="mono" style={{ fontSize: 10, color: "var(--accent)", fontWeight: 700, textTransform: "uppercase" }}>{new Date(e.date + "T00:00:00").toLocaleDateString("en-GB", { month: "short" })}</div>
          <div style={{ fontFamily: "var(--ff-serif)", fontSize: 26, fontWeight: 700, lineHeight: 1 }}>{new Date(e.date + "T00:00:00").getDate()}</div>
        </div>
        <div style={{ minWidth: 0 }}>
          <div style={{ fontWeight: 700, fontSize: 15.5, fontFamily: "var(--ff-serif)" }}>{e.title}</div>
          <div className="muted row gap6" style={{ fontSize: 12.5, marginTop: 3 }}>
            <Icon d={I.pin} size={12} />{e.venue} <span className="faint">·</span> {fmtDate(e.date)}
          </div>
        </div>
        <div className="col" style={{ alignItems: "flex-end", gap: 6, minWidth: 120 }}>
          <span className="mono" style={{ fontSize: 11, color: "var(--ink-faint)" }}>{st.filled}/{st.target} slots · {st.rounds} rounds</span>
          <div style={{ width: 110, height: 5, borderRadius: 99, background: "var(--surface-2)", overflow: "hidden", border: "1px solid var(--line)" }}>
            <div style={{ width: pct + "%", height: "100%", background: pct >= 100 ? "var(--ok)" : "var(--accent)", transition: "width .3s" }} />
          </div>
        </div>
        <StatusPill status={e.status} theme={theme} />
      </button>
    );
  };

  const addEvent = (seriesId) => {
    const id = "e" + Math.random().toString(36).slice(2, 6);
    const s = SERIES.find(x => x.id === seriesId);
    const nv = { id, seriesId, title: (s ? s.name : "New event") + " — new", date: new Date().toISOString().slice(0, 10), venue: s ? s.venue : "", status: "draft", rounds: [] };
    setEvents(ev => [...ev, nv]); push("Event created"); openEvent(id);
  };

  return (
    <div style={{ flex: 1, display: "flex", flexDirection: "column", minHeight: 0 }}>
      <PageHead title="Events" sub="Your recurring series and the nights within them."
        right={<div className="row gap8"><Button variant="ghost" icon={I.plus}>New series</Button><Button variant="primary" icon={I.plus} onClick={() => addEvent(SERIES[0].id)}>New event</Button></div>} />
      <div style={{ overflowY: "auto", padding: "22px 24px 40px", flex: 1 }}>
        <div className="col" style={{ gap: 28, maxWidth: 920, margin: "0 auto" }}>
          {bySeries.map(s => (
            <div key={s.id}>
              <div className="row" style={{ justifyContent: "space-between", marginBottom: 12 }}>
                <div className="row gap10">
                  <h2 style={{ fontSize: 18 }}>{s.name}</h2>
                  <span className="mono faint" style={{ fontSize: 11, alignSelf: "center" }}>{s.events.length} events</span>
                </div>
                <Button variant="ghost" size="sm" icon={I.plus} onClick={() => addEvent(s.id)}>Add night</Button>
              </div>
              <div className="col gap8" style={{ paddingLeft: 14, borderLeft: "2px solid var(--line)" }}>
                {s.events.length ? s.events.map(e => <EventCard key={e.id} e={e} />)
                  : <div className="muted" style={{ fontSize: 13, padding: "8px 2px" }}>No nights yet. <button onClick={() => addEvent(s.id)} style={{ color: "var(--accent)", background: "none", border: "none", cursor: "pointer", fontWeight: 600, font: "inherit" }}>Schedule the first one.</button></div>}
              </div>
            </div>
          ))}
          {orphans.length > 0 && (
            <div><h2 style={{ fontSize: 18, marginBottom: 12 }}>Standalone nights</h2>
              <div className="col gap8">{orphans.map(e => <EventCard key={e.id} e={e} />)}</div></div>
          )}
        </div>
      </div>
    </div>
  );
}

/* ---------------- Screen 5 — Event detail ---------------- */
function EventDetail({ event, setEvents, theme, back, openPlanner, openDeck, push }) {
  const dragIdx = useRef(null);
  const [over, setOver] = useState(null);
  const patch = (p) => setEvents(ev => ev.map(e => e.id === event.id ? { ...e, ...p } : e));
  const patchRound = (rid, p) => patch({ rounds: event.rounds.map(r => r.id === rid ? { ...r, ...p } : r) });

  const addRound = () => patch({ rounds: [...event.rounds, { id: "r" + Math.random().toString(36).slice(2, 6), name: "New round", tagId: null, target: 6, questionIds: [] }] });
  const delRound = (rid) => patch({ rounds: event.rounds.filter(r => r.id !== rid) });
  const onDrop = (i) => { const f = dragIdx.current; if (f == null || f === i) { setOver(null); return; } const arr = [...event.rounds]; const [m] = arr.splice(f, 1); arr.splice(i, 0, m); patch({ rounds: arr }); dragIdx.current = null; setOver(null); };

  const totalFilled = event.rounds.reduce((n, r) => n + r.questionIds.length, 0);
  const totalTarget = event.rounds.reduce((n, r) => n + r.target, 0);

  return (
    <div style={{ flex: 1, display: "flex", flexDirection: "column", minHeight: 0 }}>
      <PageHead crumbs={[{ label: "Events", onClick: back }, { label: SERIES.find(s => s.id === event.seriesId)?.name || "Event" }]}
        title={event.title}
        right={<div className="row gap8"><StatusPill status={event.status} theme={theme} /><Button variant="ghost" icon={I.slides} onClick={() => openDeck(event.id)}>Slide deck</Button><Button variant="primary" icon={I.layers} onClick={() => openPlanner(event.id)}>Plan questions</Button></div>} />

      <div style={{ overflowY: "auto", padding: "22px 24px 40px", flex: 1 }}>
        <div style={{ maxWidth: 760, margin: "0 auto", display: "flex", flexDirection: "column", gap: 24 }}>

          {/* metadata card */}
          <div style={{ background: "var(--surface)", border: "1px solid var(--line)", borderRadius: 12, padding: 20 }}>
            <div className="label" style={{ marginBottom: 14 }}>Event details</div>
            <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 14 }}>
              <div className="field" style={{ gridColumn: "1 / -1" }}><span className="label">Title</span>
                <input className="input" value={event.title} onChange={e => patch({ title: e.target.value })} /></div>
              <div className="field"><span className="label">Date</span>
                <input className="input" type="date" value={event.date} onChange={e => patch({ date: e.target.value })} /></div>
              <div className="field"><span className="label">Venue / description</span>
                <input className="input" value={event.venue} onChange={e => patch({ venue: e.target.value })} /></div>
              <div className="field"><span className="label">Series</span>
                <select className="select" value={event.seriesId} onChange={e => patch({ seriesId: e.target.value })}>
                  {SERIES.map(s => <option key={s.id} value={s.id}>{s.name}</option>)}
                </select></div>
              <div className="field"><span className="label">Status</span>
                <select className="select" value={event.status} onChange={e => patch({ status: e.target.value })}>
                  {Object.keys(STATUS).map(s => <option key={s} value={s}>{STATUS[s].label}</option>)}
                </select></div>
            </div>
          </div>

          {/* rounds */}
          <div>
            <div className="row" style={{ justifyContent: "space-between", marginBottom: 12 }}>
              <div className="row gap10"><h2 style={{ fontSize: 18 }}>Rounds</h2>
                <span className="mono faint" style={{ fontSize: 11, alignSelf: "center" }}>{event.rounds.length} rounds · {totalFilled}/{totalTarget} questions</span></div>
              <Button variant="ghost" size="sm" icon={I.plus} onClick={addRound}>Add round</Button>
            </div>

            <div className="col gap8">
              {event.rounds.map((r, i) => {
                const pct = r.target ? Math.min(100, Math.round(r.questionIds.length / r.target * 100)) : 0;
                return (
                  <div key={r.id} draggable onDragStart={() => dragIdx.current = i} onDragOver={e => { e.preventDefault(); setOver(i); }} onDragLeave={() => setOver(o => o === i ? null : o)} onDrop={() => onDrop(i)}
                    className="row gap12" style={{ padding: "12px 14px", background: "var(--surface)", border: "1px solid var(--line)", borderRadius: 10, outline: over === i ? "2px dashed var(--accent)" : "none" }}>
                    <span style={{ color: "var(--ink-ghost)", cursor: "grab" }}><Icon d={I.grip} size={16} stroke={2} /></span>
                    <span className="mono" style={{ fontSize: 12, color: "var(--ink-ghost)", width: 22 }}>{String(i + 1).padStart(2, "0")}</span>
                    <input value={r.name} onChange={e => patchRound(r.id, { name: e.target.value })}
                      style={{ flex: 1, border: "1px solid transparent", borderRadius: 6, background: "transparent", fontWeight: 600, fontSize: 15, fontFamily: "var(--ff-serif)", padding: "4px 8px", margin: "0 -8px", outline: "none", color: "var(--ink)" }}
                      onFocus={e => { e.target.style.background = "var(--paper-2)"; e.target.style.borderColor = "var(--line)"; }} onBlur={e => { e.target.style.background = "transparent"; e.target.style.borderColor = "transparent"; }} />
                    <RoundTagPick r={r} theme={theme} onPick={(tagId) => patchRound(r.id, { tagId })} />
                    <div className="row gap6">
                      <span className="mono faint" style={{ fontSize: 10.5 }}>TARGET</span>
                      <input type="number" min="1" value={r.target} onChange={e => patchRound(r.id, { target: Math.max(1, Number(e.target.value)) })}
                        style={{ width: 42, border: "1px solid var(--line)", borderRadius: 5, background: "var(--surface-2)", textAlign: "center", fontFamily: "var(--ff-mono)", fontSize: 12.5, padding: "4px 2px" }} />
                    </div>
                    <div className="row gap8" style={{ width: 120, justifyContent: "flex-end" }}>
                      <span className="mono" style={{ fontSize: 11, color: r.questionIds.length >= r.target ? "var(--ok)" : "var(--ink-faint)" }}>{r.questionIds.length}/{r.target}</span>
                      <div style={{ width: 54, height: 5, borderRadius: 99, background: "var(--surface-2)", overflow: "hidden", border: "1px solid var(--line)" }}>
                        <div style={{ width: pct + "%", height: "100%", background: pct >= 100 ? "var(--ok)" : "var(--accent)" }} /></div>
                    </div>
                    <button onClick={() => delRound(r.id)} className="btn icon sm" style={{ border: "none", background: "transparent", color: "var(--ink-ghost)" }}><Icon d={I.trash} size={15} /></button>
                  </div>
                );
              })}
              {event.rounds.length === 0 && <div className="muted" style={{ fontSize: 13, padding: "10px 2px" }}>No rounds yet. Add one to start shaping the night.</div>}
            </div>

            <div style={{ marginTop: 18, padding: 18, borderRadius: 12, border: "1px dashed var(--accent-line)", background: "var(--accent-soft)", display: "flex", alignItems: "center", justifyContent: "space-between", gap: 16 }}>
              <div><div style={{ fontWeight: 700, fontFamily: "var(--ff-serif)", fontSize: 16, color: "var(--accent-deep)" }}>Ready to fill these rounds?</div>
                <div style={{ fontSize: 13, color: "var(--accent-deep)", opacity: .85, marginTop: 2 }}>Pull questions straight from your bank — no copying, no re-typing.</div></div>
              <Button variant="primary" icon={I.arrowR} onClick={() => openPlanner(event.id)} style={{ flex: "0 0 auto" }}>Plan questions for this night</Button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

function RoundTagPick({ r, theme, onPick }) {
  const [open, setOpen] = useState(false);
  return (
    <div style={{ position: "relative" }}>
      {r.tagId ? <span onClick={() => setOpen(o => !o)} style={{ cursor: "pointer" }}><Tag id={r.tagId} theme={theme} onRemove={() => onPick(null)} /></span>
        : <button onClick={() => setOpen(o => !o)} className="row gap6" style={{ height: 21, padding: "0 9px", borderRadius: 99, border: "1px dashed var(--line-strong)", background: "transparent", color: "var(--ink-soft)", cursor: "pointer", fontSize: 11.5, fontWeight: 700 }}><Icon d={I.tagIcon} size={11} /> Theme</button>}
      {open && (
        <div className="pop" style={{ position: "absolute", top: 26, left: 0, zIndex: 20, width: 190, background: "var(--surface)", border: "1px solid var(--line)", borderRadius: 10, boxShadow: "var(--shadow-lg)", padding: 10 }}>
          <div className="label" style={{ color: "var(--ink-ghost)", marginBottom: 6 }}>Theme tag</div>
          <div style={{ display: "flex", flexWrap: "wrap", gap: 5 }}>
            {TAGS.filter(t => t.kind === "category").map(t => <Tag key={t.id} id={t.id} theme={theme} onClick={() => { onPick(t.id); setOpen(false); }} />)}
          </div>
        </div>
      )}
    </div>
  );
}

window.EventsIndex = EventsIndex;
window.EventDetail = EventDetail;
