/* ============================================================
   Screen 6 — Event question planner
   Left: bank (filterable, usage-aware). Right: rounds w/ drop targets.
   Drag a question onto a round, or click a round to focus then click
   questions to drop them in. Peek any question (eye) for full detail +
   usage history. Generate new questions with AI from here.
   ============================================================ */
function Planner({ event, events, questions, setQuestions, setEvents, theme, back, backToEvent, openInBank, push }) {
  const [search, setSearch] = useState("");
  const [tagFilter, setTagFilter] = useState(new Set());
  const [focus, setFocus] = useState(event.rounds[0]?.id || null);
  const [dragId, setDragId] = useState(null);
  const [overRound, setOverRound] = useState(null);
  const [hideUsed, setHideUsed] = useState(false);
  const [quick, setQuick] = useState(null);
  const [genOpen, setGenOpen] = useState(false);
  const [reuseConfirm, setReuseConfirm] = useState(null);

  const usageMap = useMemo(() => buildUsageMap(events), [events]);
  const assignedAll = useMemo(() => new Set(event.rounds.flatMap(r => r.questionIds)), [event.rounds]);
  const focusRound = event.rounds.find(r => r.id === focus) || null;

  const usageFor = (qid) => {
    const all = usageMap[qid] || [];
    const others = all.filter(u => u.eventId !== event.id && u.occurred);
    const inSeries = others.filter(u => u.seriesId === event.seriesId);
    return { others, inSeries, recent: inSeries.length > 0, last: others[0] || null };
  };

  const toggleTag = (id) => setTagFilter(s => { const n = new Set(s); n.has(id) ? n.delete(id) : n.add(id); return n; });

  const bankList = useMemo(() => questions.filter(q => {
    if (search && !q.text.toLowerCase().includes(search.toLowerCase())) return false;
    if (tagFilter.size && ![...tagFilter].some(t => q.tags.includes(t))) return false;
    if (hideUsed && usageFor(q.id).recent) return false;
    return true;
  }), [questions, search, tagFilter, hideUsed, usageMap, event.id]);

  const addToRound = (rid, qid) => setEvents(ev => ev.map(e => e.id === event.id ? { ...e, rounds: e.rounds.map(r => r.id === rid && !r.questionIds.includes(qid) ? { ...r, questionIds: [...r.questionIds, qid] } : r) } : e));
  const removeFromRound = (rid, qid) => setEvents(ev => ev.map(e => e.id === event.id ? { ...e, rounds: e.rounds.map(r => r.id === rid ? { ...r, questionIds: r.questionIds.filter(x => x !== qid) } : r) } : e));

  const doAssign = (rid, qid) => {
    if (assignedAll.has(qid)) return;
    addToRound(rid, qid);
    push("Added to " + (event.rounds.find(r => r.id === rid)?.name || "round"));
  };
  const assign = (rid, qid) => {
    if (assignedAll.has(qid)) return;
    if (usageFor(qid).recent) { setReuseConfirm({ rid, qid }); return; }
    doAssign(rid, qid);
  };
  const clickAssign = (qid) => { if (!focus) { push("Pick a round first"); return; } assign(focus, qid); };

  const fillFromTag = (r) => {
    if (!r.tagId) return;
    const need = r.target - r.questionIds.length;
    if (need <= 0) { push("Round already full"); return; }
    // prefer questions NOT recently used in this series
    const pool = questions.filter(q => q.tags.includes(r.tagId) && !assignedAll.has(q.id));
    const fresh = pool.filter(q => !usageFor(q.id).recent);
    const cands = [...fresh, ...pool.filter(q => usageFor(q.id).recent)].slice(0, need);
    if (!cands.length) { push("No unused questions for that tag"); return; }
    setEvents(ev => ev.map(e => e.id === event.id ? { ...e, rounds: e.rounds.map(x => x.id === r.id ? { ...x, questionIds: [...x.questionIds, ...cands.map(c => c.id)] } : x) } : e));
    push(`Added ${cands.length} ${TAG_BY_ID[r.tagId].name} question${cands.length > 1 ? "s" : ""}`);
  };

  const createAndAssign = (res) => {
    const id = nextQid(questions);
    const nq = { ...res, id, fav: false }; delete nq._fallback;
    setQuestions(qs => [nq, ...qs]);
    if (focus) { addToRound(focus, id); push("Added → " + (focusRound?.name || "round")); }
    else push("Added to bank");
    setGenOpen(false);
  };

  const totalFilled = event.rounds.reduce((n, r) => n + r.questionIds.length, 0);
  const totalTarget = event.rounds.reduce((n, r) => n + r.target, 0);

  const UsageChip = ({ qid }) => {
    const u = usageFor(qid);
    if (u.recent) return <span className="row gap6" style={{ fontSize: 10.5, fontWeight: 700, color: "var(--warn)", background: "var(--warn-soft)", borderRadius: 99, padding: "1px 7px", whiteSpace: "nowrap" }}><Icon d={I.clock} size={10} stroke={2.2} />This series · {relativeTime(u.last.date)}</span>;
    if (u.others.length) return <span className="row gap6 faint" style={{ fontSize: 10.5, fontWeight: 600, whiteSpace: "nowrap" }}><Icon d={I.clock} size={10} stroke={2} />Used {relativeTime(u.last.date)}</span>;
    return null;
  };

  return (
    <div style={{ flex: 1, display: "flex", flexDirection: "column", minHeight: 0 }}>
      <PageHead crumbs={[{ label: "Events", onClick: back }, { label: event.title, onClick: backToEvent }, { label: "Plan" }]}
        title="Question planner"
        sub={<span>Drag a question onto a round — or click a round to focus it, then click questions to drop them in.</span>}
        right={<div className="row gap10"><span className="mono" style={{ fontSize: 12, color: totalFilled >= totalTarget ? "var(--ok)" : "var(--ink-faint)" }}>{totalFilled}/{totalTarget} slots filled</span><Button variant="primary" icon={I.check} onClick={backToEvent}>Done planning</Button></div>} />

      <div style={{ flex: 1, display: "grid", gridTemplateColumns: "minmax(380px, 1fr) minmax(440px, 1.1fr)", minHeight: 0 }}>

        {/* LEFT — bank */}
        <div style={{ display: "flex", flexDirection: "column", borderRight: "1px solid var(--line)", background: "var(--paper)", minHeight: 0 }}>
          <div className="col gap10" style={{ padding: "14px 16px", borderBottom: "1px solid var(--line)", flex: "0 0 auto" }}>
            <div className="row" style={{ justifyContent: "space-between" }}>
              <span className="label" style={{ display: "flex", alignItems: "center", gap: 6 }}><Icon d={I.list} size={13} />Question bank</span>
              <Button variant="ghost" size="sm" icon={I.plus} onClick={() => setGenOpen(true)}>New question</Button>
            </div>
            <div style={{ position: "relative" }}>
              <span style={{ position: "absolute", left: 11, top: "50%", transform: "translateY(-50%)", color: "var(--ink-ghost)" }}><Icon d={I.search} size={15} /></span>
              <input className="input" value={search} onChange={e => setSearch(e.target.value)} placeholder="Search the bank…" style={{ paddingLeft: 33, height: 36 }} />
            </div>
            <div style={{ display: "flex", flexWrap: "wrap", gap: 5 }}>
              {TAGS.filter(t => t.kind === "category").map(t => <Tag key={t.id} id={t.id} theme={theme} active={tagFilter.has(t.id)} onClick={() => toggleTag(t.id)} />)}
            </div>
            <div className="row" style={{ justifyContent: "space-between" }}>
              <button onClick={() => setHideUsed(v => !v)} className="row gap8" style={{ background: "none", border: "none", cursor: "pointer", padding: 0, color: "var(--ink-soft)", font: "inherit" }}>
                <span style={{ width: 30, height: 17, borderRadius: 99, background: hideUsed ? "var(--accent)" : "var(--line-strong)", position: "relative", transition: ".15s", flex: "0 0 auto" }}>
                  <span style={{ position: "absolute", top: 2, left: hideUsed ? 15 : 2, width: 13, height: 13, borderRadius: 99, background: "white", transition: ".15s", boxShadow: "var(--shadow-sm)" }} />
                </span>
                <span style={{ fontSize: 12.5, fontWeight: 600 }}>Hide recently used <span className="faint" style={{ fontWeight: 500 }}>in this series</span></span>
              </button>
              <span className="mono faint" style={{ fontSize: 11 }}>{bankList.length} shown</span>
            </div>
          </div>

          <div style={{ flex: 1, overflowY: "auto", padding: "10px 14px", minHeight: 0 }}>
            <div className="col gap6">
              {bankList.map(q => {
                const used = assignedAll.has(q.id);
                const u = usageFor(q.id);
                return (
                  <div key={q.id} data-anno="bankcard" draggable={!used} onDragStart={() => setDragId(q.id)} onDragEnd={() => setDragId(null)}
                    onClick={() => clickAssign(q.id)}
                    style={{ display: "grid", gridTemplateColumns: "auto 1fr auto", gap: 10, alignItems: "center", padding: "8px 10px", borderRadius: 8,
                      border: "1px solid " + (used ? "var(--line)" : u.recent ? "var(--warn)" : "var(--line-strong)"),
                      background: used ? "var(--paper-2)" : "var(--surface)", opacity: used ? 0.55 : 1, cursor: used ? "default" : "grab", transition: ".1s" }}
                    onMouseEnter={e => { if (!used) e.currentTarget.style.borderColor = "var(--accent)"; }}
                    onMouseLeave={e => { if (!used) e.currentTarget.style.borderColor = u.recent ? "var(--warn)" : "var(--line-strong)"; }}>
                    <span style={{ color: "var(--ink-ghost)" }}>{used ? <Icon d={I.check} size={15} stroke={2.5} style={{ color: "var(--ok)" }} /> : <Icon d={I.grip} size={15} stroke={2} />}</span>
                    <div style={{ minWidth: 0 }}>
                      <div style={{ fontWeight: 600, fontSize: 13.5, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>{q.text || <span className="faint">Untitled question</span>}</div>
                      <div className="row gap6" style={{ marginTop: 3, flexWrap: "wrap" }}>
                        <span className="qid" style={{ fontSize: 10 }}>{q.id}</span>
                        {q.tags.slice(0, 2).map(t => <Tag key={t} id={t} theme={theme} />)}
                        <UsageChip qid={q.id} />
                      </div>
                    </div>
                    <div className="row gap6">
                      <button onClick={e => { e.stopPropagation(); setQuick(q.id); }} title="Quick look" className="btn icon sm" style={{ width: 28, height: 28, border: "1px solid var(--line)", background: "var(--surface)", color: "var(--ink-faint)" }}><Icon d={I.eye} size={15} /></button>
                      <TypeBadge type={q.type} />
                    </div>
                  </div>
                );
              })}
              {bankList.length === 0 && <div className="muted" style={{ fontSize: 13, padding: 16, textAlign: "center" }}>{hideUsed ? "Nothing fresh left — toggle off “Hide recently used”, or generate a new one." : "No questions match."}</div>}
            </div>
          </div>
        </div>

        {/* RIGHT — rounds */}
        <div style={{ display: "flex", flexDirection: "column", background: "var(--surface)", minHeight: 0 }}>
          <div className="row" style={{ padding: "14px 18px", borderBottom: "1px solid var(--line)", justifyContent: "space-between", flex: "0 0 auto" }}>
            <span className="label" style={{ display: "flex", alignItems: "center", gap: 6 }}><Icon d={I.layers} size={13} />{event.title} · rounds</span>
            <span className="mono faint" style={{ fontSize: 11 }}>click a round to focus</span>
          </div>

          <div style={{ flex: 1, overflowY: "auto", padding: "16px 18px 40px", minHeight: 0 }}>
            <div className="col" style={{ gap: 14 }}>
              {event.rounds.map((r, ri) => {
                const focused = focus === r.id;
                const full = r.questionIds.length >= r.target;
                const isOver = overRound === r.id;
                return (
                  <div key={r.id} data-anno="round" onClick={() => setFocus(r.id)}
                    onDragOver={e => { e.preventDefault(); setOverRound(r.id); }} onDragLeave={() => setOverRound(o => o === r.id ? null : o)}
                    onDrop={e => { e.preventDefault(); if (dragId) { assign(r.id, dragId); setFocus(r.id); } setDragId(null); setOverRound(null); }}
                    style={{ borderRadius: 12, border: "1.5px solid " + (isOver ? "var(--accent)" : focused ? "var(--accent-line)" : "var(--line)"),
                      background: isOver ? "var(--accent-soft)" : "var(--surface)", boxShadow: focused ? "var(--shadow-sm)" : "none", transition: ".12s", cursor: "pointer" }}>
                    <div className="row gap10" style={{ padding: "11px 14px", borderBottom: r.questionIds.length || isOver ? "1px solid var(--line)" : "none" }}>
                      <span className="mono" style={{ fontSize: 11, color: "var(--ink-ghost)" }}>{String(ri + 1).padStart(2, "0")}</span>
                      <span style={{ fontWeight: 700, fontFamily: "var(--ff-serif)", fontSize: 15 }}>{r.name}</span>
                      {r.tagId && <Tag id={r.tagId} theme={theme} />}
                      <div className="spacer" />
                      {r.tagId && !full && <button onClick={e => { e.stopPropagation(); fillFromTag(r); }} className="row gap6" style={{ height: 26, padding: "0 10px", borderRadius: 7, border: "1px solid var(--accent-line)", background: "var(--accent-soft)", color: "var(--accent-deep)", cursor: "pointer", fontSize: 12, fontWeight: 600 }}><Icon d={I.bolt} size={12} fill stroke={0} />Fill from {TAG_BY_ID[r.tagId].name}</button>}
                      <span className="mono" style={{ fontSize: 11.5, fontWeight: 700, color: full ? "var(--ok)" : "var(--ink-faint)" }}>{r.questionIds.length}/{r.target}</span>
                    </div>
                    <div className="col gap6" style={{ padding: "10px 12px" }}>
                      {r.questionIds.map((qid, qi) => {
                        const q = questions.find(x => x.id === qid); if (!q) return null;
                        return (
                          <div key={qid} className="row gap8" style={{ padding: "7px 9px", borderRadius: 7, background: "var(--paper-2)", border: "1px solid var(--line)" }}>
                            <span className="mono" style={{ fontSize: 10.5, color: "var(--accent)", width: 16 }}>{qi + 1}</span>
                            <span style={{ flex: 1, minWidth: 0, fontSize: 13, fontWeight: 500, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>{q.text || "Untitled question"}</span>
                            <TypeBadge type={q.type} />
                            <button onClick={e => { e.stopPropagation(); setQuick(qid); }} title="Quick look" className="btn icon sm" style={{ width: 24, height: 24, border: "none", background: "transparent", color: "var(--ink-ghost)" }}><Icon d={I.eye} size={14} /></button>
                            <button onClick={e => { e.stopPropagation(); removeFromRound(r.id, qid); }} title="Remove" className="btn icon sm" style={{ width: 24, height: 24, border: "none", background: "transparent", color: "var(--ink-ghost)" }}><Icon d={I.close} size={14} /></button>
                          </div>
                        );
                      })}
                      {Array.from({ length: Math.max(0, r.target - r.questionIds.length) }).map((_, k) => (
                        <div key={k} className="row gap8" style={{ padding: "7px 9px", borderRadius: 7, border: "1px dashed var(--line-strong)", color: "var(--ink-ghost)", fontSize: 12.5 }}>
                          <span className="mono" style={{ fontSize: 10.5, width: 16 }}>{r.questionIds.length + k + 1}</span>
                          <span style={{ fontStyle: "italic" }}>empty slot{focused ? " — click a question to add" : ""}</span>
                        </div>
                      ))}
                    </div>
                  </div>
                );
              })}
              {event.rounds.length === 0 && (
                <div className="muted" style={{ fontSize: 13, padding: 20, textAlign: "center", border: "1px dashed var(--line-strong)", borderRadius: 12 }}>
                  This night has no rounds yet. <button onClick={backToEvent} style={{ color: "var(--accent)", background: "none", border: "none", cursor: "pointer", fontWeight: 600, font: "inherit" }}>Add rounds first.</button>
                </div>
              )}
            </div>
          </div>
        </div>
      </div>

      {quick && (() => {
        const q = questions.find(x => x.id === quick);
        return <QuickLook q={q} theme={theme} usage={usageMap[quick] || []} currentSeriesId={event.seriesId} currentEventId={event.id}
          focusRoundName={focusRound?.name} alreadyIn={assignedAll.has(quick)}
          onAdd={focus ? () => { assign(focus, quick); setQuick(null); } : null}
          onEdit={() => { setQuick(null); openInBank(quick); }} onClose={() => setQuick(null)} />;
      })()}

      {genOpen && <NewQuestionModal theme={theme} assignLabel={focusRound ? `Add & assign to ${focusRound.name}` : "Add to bank"}
        initialTags={focusRound?.tagId ? [focusRound.tagId] : []}
        contextLabel={focusRound ? focusRound.name : null}
        onCreate={createAndAssign} onClose={() => setGenOpen(false)} />}

      {reuseConfirm && (() => {
        const q = questions.find(x => x.id === reuseConfirm.qid);
        const su = usageFor(reuseConfirm.qid).inSeries[0];
        const rname = event.rounds.find(r => r.id === reuseConfirm.rid)?.name || "this round";
        return <Confirm title="Reuse a question from this series?" danger={false} confirmLabel="Add it anyway"
          body={<span>“{(q?.text || "").slice(0, 80)}{(q?.text || "").length > 80 ? "…" : ""}” already ran in <b>{su?.title}</b> ({(SERIES_BY_ID[event.seriesId] || {}).name}) {su ? relativeTime(su.date) : ""}. Regulars may remember it — add it to {rname}?</span>}
          onConfirm={() => doAssign(reuseConfirm.rid, reuseConfirm.qid)} onClose={() => setReuseConfirm(null)} />;
      })()}
    </div>
  );
}
window.Planner = Planner;
