/* ============================================================
   Screens 2 + 3 — Question bank (master-detail) + detail/edit panel
   ============================================================ */

const CATS = TAGS.filter(t => t.kind === "category");
const DIFFS = TAGS.filter(t => t.kind === "difficulty");

/* ---------------- Filter rail ---------------- */
function FilterRail({ questions, theme, typeFilter, setTypeFilter, tagFilter, toggleTag, clearAll }) {
  const typeCount = (t) => questions.filter(q => q.type === t).length;
  const tagCount = (id) => questions.filter(q => q.tags.includes(id)).length;
  const anyFilter = typeFilter.size || tagFilter.size;

  const TypeRow = ({ id }) => {
    const active = typeFilter.has(id);
    return (
      <button onClick={() => setTypeFilter(id)} className="row gap8"
        style={{ width: "100%", textAlign: "left", padding: "6px 9px", borderRadius: 6, border: "1px solid " + (active ? "var(--accent-line)" : "transparent"),
          background: active ? "var(--accent-soft)" : "transparent", color: active ? "var(--accent-deep)" : "var(--ink-soft)", cursor: "pointer", font: "inherit", fontWeight: 600, fontSize: 13 }}>
        <Icon d={TYPE_ICON[id]} size={14} stroke={2} />
        {TYPES[id].label}
        <span className="mono" style={{ marginLeft: "auto", fontSize: 11, color: "var(--ink-ghost)" }}>{typeCount(id)}</span>
      </button>
    );
  };

  return (
    <aside style={{ width: 224, flex: "0 0 224px", borderRight: "1px solid var(--line)", background: "var(--surface)", overflowY: "auto", padding: "16px 12px" }}>
      <div className="row" style={{ justifyContent: "space-between", padding: "0 4px 6px" }}>
        <span className="label" style={{ display: "flex", alignItems: "center", gap: 6 }}><Icon d={I.filter} size={13} fill stroke={0} />Filters</span>
        {anyFilter ? <button className="mono" onClick={clearAll} style={{ fontSize: 10.5, color: "var(--accent)", background: "none", border: "none", cursor: "pointer", fontWeight: 700 }}>CLEAR</button> : null}
      </div>

      <div className="col gap6" style={{ marginBottom: 18 }}>
        <div className="label" style={{ padding: "6px 4px 2px", color: "var(--ink-ghost)" }}>Type</div>
        {Object.keys(TYPES).map(t => <TypeRow key={t} id={t} />)}
      </div>

      <div className="col gap8" style={{ marginBottom: 16 }}>
        <div className="label" style={{ padding: "0 4px", color: "var(--ink-ghost)" }}>Category</div>
        <div style={{ display: "flex", flexWrap: "wrap", gap: 5, padding: "0 2px" }}>
          {CATS.map(t => {
            const n = tagCount(t.id);
            return <span key={t.id} style={{ opacity: n ? 1 : 0.4 }}><Tag id={t.id} theme={theme} active={tagFilter.has(t.id)} onClick={() => toggleTag(t.id)} /></span>;
          })}
        </div>
      </div>

      <div className="col gap8">
        <div className="label" style={{ padding: "0 4px", color: "var(--ink-ghost)" }}>Difficulty</div>
        <div style={{ display: "flex", flexWrap: "wrap", gap: 5, padding: "0 2px" }}>
          {DIFFS.map(t => <Tag key={t.id} id={t.id} theme={theme} active={tagFilter.has(t.id)} onClick={() => toggleTag(t.id)} />)}
        </div>
      </div>
    </aside>
  );
}

/* ---------------- List row ---------------- */
function QuestionRow({ q, theme, selected, onClick, density }) {
  return (
    <div onClick={onClick} className="qrow"
      style={{ display: "grid", gridTemplateColumns: "78px 1fr auto", alignItems: "center", gap: 14, padding: "0 16px 0 14px",
        height: density, minHeight: density, cursor: "pointer", borderBottom: "1px solid var(--line)",
        background: selected ? "var(--accent-soft)" : "transparent",
        boxShadow: selected ? "inset 3px 0 0 var(--accent)" : "inset 3px 0 0 transparent", transition: "background .1s" }}
      onMouseEnter={e => { if (!selected) e.currentTarget.style.background = "var(--paper-2)"; }}
      onMouseLeave={e => { if (!selected) e.currentTarget.style.background = "transparent"; }}>
      <div className="row gap6">
        {q.fav && <Icon d={I.star} size={12} fill stroke={0} style={{ color: "var(--warn)" }} />}
        <span className="qid">{q.id}</span>
      </div>
      <div style={{ minWidth: 0 }}>
        <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
          <span style={{ fontWeight: 600, fontSize: 14, color: "var(--ink)", whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>{q.text}</span>
        </div>
      </div>
      <div className="row gap8" style={{ justifyContent: "flex-end" }}>
        <div className="row" style={{ gap: 4 }}>
          {q.image && <span title="Has image" style={{ color: "var(--ink-ghost)", display: "inline-flex" }}><Icon d={I.image} size={13} /></span>}
          {q.tags.slice(0, 3).map(t => <Tag key={t} id={t} theme={theme} />)}
          {q.tags.length > 3 && <span className="mono faint" style={{ fontSize: 11 }}>+{q.tags.length - 3}</span>}
        </div>
        <TypeBadge type={q.type} />
      </div>
    </div>
  );
}

/* ---------------- Answer editor (with DnD reorder) ---------------- */
function AnswerEditor({ q, update, theme }) {
  const dragIdx = useRef(null);
  const [over, setOver] = useState(null);
  const showPoints = q.type === "mc" || q.type === "multi";
  const isTF = q.type === "tf";

  const setAnswer = (i, patch) => update({ answers: q.answers.map((a, j) => j === i ? { ...a, ...patch } : a) });
  const toggleCorrect = (i) => {
    if (q.type === "mc" || q.type === "tf") update({ answers: q.answers.map((a, j) => ({ ...a, correct: j === i })) });
    else setAnswer(i, { correct: !q.answers[i].correct });
  };
  const addAnswer = () => update({ answers: [...q.answers, { id: Math.random().toString(36).slice(2, 8), text: "", correct: false, points: showPoints ? 1 : null }] });
  const removeAnswer = (i) => update({ answers: q.answers.filter((_, j) => j !== i) });

  const onDrop = (i) => {
    const from = dragIdx.current; if (from == null || from === i) { setOver(null); return; }
    const arr = [...q.answers]; const [m] = arr.splice(from, 1); arr.splice(i, 0, m);
    update({ answers: arr }); dragIdx.current = null; setOver(null);
  };

  return (
    <div className="col gap8">
      <div className="row" style={{ justifyContent: "space-between" }}>
        <span className="label">{q.type === "simple" ? "Accepted answers" : "Answers"}</span>
        <span className="mono faint" style={{ fontSize: 10.5 }}>
          {isTF ? "PICK CORRECT" : q.type === "multi" ? "✓ ALL CORRECT" : q.type === "mc" ? "✓ ONE CORRECT" : "ALL ACCEPTED"}
        </span>
      </div>

      <div className="col gap6">
        {q.answers.map((a, i) => {
          const correctStyle = a.correct;
          return (
            <div key={a.id}
              draggable={!isTF}
              onDragStart={() => { dragIdx.current = i; }}
              onDragOver={(e) => { e.preventDefault(); setOver(i); }}
              onDragLeave={() => setOver(o => o === i ? null : o)}
              onDrop={() => onDrop(i)}
              className="row gap8"
              style={{ padding: "6px 8px 6px 6px", borderRadius: 8,
                border: "1px solid " + (correctStyle ? "var(--accent-line)" : "var(--line)"),
                background: correctStyle ? "var(--accent-soft)" : "var(--surface)",
                outline: over === i ? "2px dashed var(--accent)" : "none", transition: "border .1s" }}>
              {!isTF && <span style={{ color: "var(--ink-ghost)", cursor: "grab", display: "inline-flex", touchAction: "none" }}><Icon d={I.grip} size={16} stroke={2} /></span>}

              <button onClick={() => toggleCorrect(i)} title="Mark correct"
                style={{ width: 22, height: 22, borderRadius: q.type === "multi" || q.type === "simple" ? 6 : 99, flex: "0 0 auto",
                  border: "1.6px solid " + (a.correct ? "var(--accent)" : "var(--line-strong)"),
                  background: a.correct ? "var(--accent)" : "transparent", color: "var(--accent-ink)", cursor: "pointer", display: "grid", placeItems: "center", padding: 0 }}>
                {a.correct && <Icon d={I.check} size={13} stroke={3} />}
              </button>

              <input value={a.text} onChange={e => setAnswer(i, { text: e.target.value })} disabled={isTF}
                placeholder={isTF ? "" : "Answer text…"}
                style={{ flex: 1, border: "none", background: "transparent", fontSize: 14, fontWeight: a.correct ? 600 : 500,
                  color: a.correct ? "var(--accent-deep)" : "var(--ink)", outline: "none", padding: "2px 0" }} />

              {showPoints && (
                <div className="row" style={{ gap: 3, opacity: 0.9 }}>
                  <input type="number" value={a.points ?? 0} onChange={e => setAnswer(i, { points: Number(e.target.value) })}
                    style={{ width: 38, border: "1px solid var(--line)", borderRadius: 5, background: "var(--surface-2)", textAlign: "center", fontSize: 12.5, padding: "3px 2px", fontFamily: "var(--ff-mono)" }} />
                  <span className="mono faint" style={{ fontSize: 10 }}>pts</span>
                </div>
              )}

              {!isTF && q.answers.length > 1 && (
                <button onClick={() => removeAnswer(i)} className="btn icon sm" style={{ width: 26, height: 26, border: "none", background: "transparent", color: "var(--ink-ghost)" }}>
                  <Icon d={I.close} size={14} />
                </button>
              )}
            </div>
          );
        })}
      </div>

      {!isTF && (
        <button onClick={addAnswer} className="row gap6"
          style={{ alignSelf: "flex-start", marginTop: 2, padding: "6px 10px", borderRadius: 7, border: "1px dashed var(--line-strong)", background: "transparent", color: "var(--ink-soft)", cursor: "pointer", fontWeight: 600, fontSize: 13 }}>
          <Icon d={I.plus} size={14} /> Add answer
        </button>
      )}
    </div>
  );
}

/* ---------------- Detail / edit panel ---------------- */
function DetailPanel({ q, theme, update, onDelete, onDuplicate, onClose, push }) {
  const [tagPick, setTagPick] = useState(false);
  const textRef = useRef(null);

  useEffect(() => {
    if (textRef.current) { textRef.current.style.height = "auto"; textRef.current.style.height = textRef.current.scrollHeight + "px"; }
  }, [q && q.id, q && q.text]);

  if (!q) {
    return (
      <div style={{ width: 440, flex: "0 0 440px", borderLeft: "1px solid var(--line)", background: "var(--surface)", display: "grid", placeItems: "center", padding: 28 }}>
        <div style={{ textAlign: "center", maxWidth: 220 }}>
          <div style={{ width: 46, height: 46, borderRadius: 12, background: "var(--surface-2)", border: "1px solid var(--line)", display: "grid", placeItems: "center", margin: "0 auto 12px", color: "var(--ink-ghost)" }}>
            <Icon d={I.list} size={20} />
          </div>
          <div style={{ fontWeight: 600, color: "var(--ink-soft)" }}>Select a question</div>
          <p className="muted" style={{ fontSize: 12.5, marginTop: 4 }}>Pick a row to view and edit it here, or create a new one.</p>
        </div>
      </div>
    );
  }

  const changeType = (t) => {
    let answers = q.answers;
    if (t === "tf") answers = [{ id: "t", text: "True", correct: true, points: null }, { id: "f", text: "False", correct: false, points: null }];
    else if (q.type === "tf") answers = [{ id: Math.random().toString(36).slice(2, 8), text: "", correct: true, points: t === "mc" || t === "multi" ? 1 : null }];
    else if ((t === "mc" || t === "multi") && q.type === "simple") answers = q.answers.map(a => ({ ...a, points: 1 }));
    update({ type: t, answers });
  };

  const available = TAGS.filter(t => !q.tags.includes(t.id));

  return (
    <div style={{ width: 440, flex: "0 0 440px", borderLeft: "1px solid var(--line)", background: "var(--surface)", display: "flex", flexDirection: "column" }}>
      {/* head */}
      <div className="row" style={{ justifyContent: "space-between", padding: "12px 14px", borderBottom: "1px solid var(--line)", flex: "0 0 auto" }}>
        <div className="row gap8">
          <span className="qid" style={{ fontSize: 12 }}>{q.id}</span>
          <button onClick={() => update({ fav: !q.fav })} className="btn icon sm" style={{ border: "none", background: "transparent", color: q.fav ? "var(--warn)" : "var(--ink-ghost)" }} title="Favourite">
            <Icon d={I.star} size={15} fill={q.fav} stroke={q.fav ? 0 : 1.7} />
          </button>
        </div>
        <div className="row gap6">
          <Button variant="ghost" size="sm" icon={I.copy} onClick={onDuplicate}>Duplicate</Button>
          <Button variant="ghost" size="sm" onClick={onDelete} style={{ color: "var(--accent)" }} icon={I.trash} />
          <button onClick={onClose} className="btn icon sm" style={{ border: "none", background: "transparent", color: "var(--ink-faint)" }}><Icon d={I.close} size={16} /></button>
        </div>
      </div>

      {/* body */}
      <div style={{ overflowY: "auto", padding: "18px 20px 28px", flex: 1 }}>
        {/* question text — document-like inline edit */}
        <span className="label" style={{ display: "block", marginBottom: 6 }}>Question</span>
        <textarea ref={textRef} value={q.text} onChange={e => update({ text: e.target.value })}
          placeholder="Type your question…"
          style={{ width: "100%", border: "1px solid transparent", borderRadius: 8, background: "transparent", resize: "none", overflow: "hidden",
            fontFamily: "var(--ff-serif)", fontSize: 20, lineHeight: 1.3, fontWeight: 500, color: "var(--ink)", padding: "6px 8px", margin: "0 -8px", outline: "none", transition: ".12s" }}
          onFocus={e => { e.target.style.background = "var(--paper-2)"; e.target.style.borderColor = "var(--line)"; }}
          onBlur={e => { e.target.style.background = "transparent"; e.target.style.borderColor = "transparent"; }} />

        {/* type segmented */}
        <div style={{ marginTop: 18 }}>
          <span className="label" style={{ display: "block", marginBottom: 7 }}>Type</span>
          <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 6 }}>
            {Object.keys(TYPES).map(t => {
              const active = q.type === t;
              return (
                <button key={t} onClick={() => changeType(t)} className="row gap8"
                  style={{ padding: "8px 11px", borderRadius: 8, cursor: "pointer", font: "inherit", fontWeight: 600, fontSize: 13,
                    border: "1px solid " + (active ? "var(--accent)" : "var(--line-strong)"),
                    background: active ? "var(--accent-soft)" : "var(--surface)", color: active ? "var(--accent-deep)" : "var(--ink-soft)" }}>
                  <Icon d={TYPE_ICON[t]} size={14} stroke={2} />{TYPES[t].label}
                </button>
              );
            })}
          </div>
        </div>

        {/* answers */}
        <div style={{ marginTop: 20 }}><AnswerEditor q={q} update={update} theme={theme} /></div>

        {/* tags */}
        <div style={{ marginTop: 22 }}>
          <span className="label" style={{ display: "block", marginBottom: 8 }}>Tags</span>
          <div style={{ display: "flex", flexWrap: "wrap", gap: 6, alignItems: "center" }}>
            {q.tags.map(t => <Tag key={t} id={t} theme={theme} onRemove={() => update({ tags: q.tags.filter(x => x !== t) })} />)}
            <div style={{ position: "relative" }}>
              <button onClick={() => setTagPick(v => !v)} className="row gap6"
                style={{ height: 21, padding: "0 9px", borderRadius: 99, border: "1px dashed var(--line-strong)", background: "transparent", color: "var(--ink-soft)", cursor: "pointer", fontSize: 11.5, fontWeight: 700 }}>
                <Icon d={I.plus} size={11} stroke={2.4} /> Tag
              </button>
              {tagPick && (
                <div className="pop" style={{ position: "absolute", top: 26, left: 0, zIndex: 20, width: 200, background: "var(--surface)", border: "1px solid var(--line)", borderRadius: 10, boxShadow: "var(--shadow-lg)", padding: 10 }}>
                  {available.length === 0 ? <div className="muted" style={{ fontSize: 12, padding: 4 }}>All tags applied.</div> :
                    [["Category", CATS], ["Difficulty", DIFFS]].map(([lbl, list]) => {
                      const items = list.filter(t => !q.tags.includes(t.id));
                      if (!items.length) return null;
                      return (
                        <div key={lbl} style={{ marginBottom: 8 }}>
                          <div className="label" style={{ color: "var(--ink-ghost)", marginBottom: 6 }}>{lbl}</div>
                          <div style={{ display: "flex", flexWrap: "wrap", gap: 5 }}>
                            {items.map(t => <Tag key={t.id} id={t.id} theme={theme} onClick={() => { update({ tags: [...q.tags, t.id] }); setTagPick(false); }} />)}
                          </div>
                        </div>
                      );
                    })}
                </div>
              )}
            </div>
          </div>
        </div>

        {/* image */}
        <div style={{ marginTop: 22 }}>
          <span className="label" style={{ display: "block", marginBottom: 8 }}>Image <span className="faint" style={{ textTransform: "none", letterSpacing: 0, fontWeight: 500 }}>· optional</span></span>
          {q.image ? (
            <div className="row gap10">
              <div className="placeholder-img" style={{ width: 96, height: 64, borderRadius: 8, flex: "0 0 auto" }}>image</div>
              <div className="col gap6">
                <span className="mono faint" style={{ fontSize: 11 }}>round-2-clue.jpg · 240 KB</span>
                <button onClick={() => update({ image: false })} className="mono" style={{ fontSize: 11, color: "var(--accent)", background: "none", border: "none", cursor: "pointer", fontWeight: 700, textAlign: "left", padding: 0 }}>REMOVE</button>
              </div>
            </div>
          ) : (
            <button onClick={() => update({ image: true })} className="placeholder-img" style={{ width: "100%", height: 80, borderRadius: 8, cursor: "pointer", flexDirection: "column", gap: 5 }}>
              <Icon d={I.image} size={18} /><span>Drop an image or click to upload</span>
            </button>
          )}
        </div>
      </div>

      {/* foot — autosave indicator */}
      <div className="row gap6" style={{ padding: "9px 16px", borderTop: "1px solid var(--line)", color: "var(--ink-ghost)", flex: "0 0 auto" }}>
        <Icon d={I.check} size={13} stroke={2.5} style={{ color: "var(--ok)" }} />
        <span className="mono" style={{ fontSize: 11 }}>Saved automatically</span>
      </div>
    </div>
  );
}

/* ---------------- Bank (composition) ---------------- */
function QuestionBank({ questions, setQuestions, theme, selId, setSelId, density, push }) {
  const [search, setSearch] = useState("");
  const [typeFilter, setTypeFilter] = useState(new Set());
  const [tagFilter, setTagFilter] = useState(new Set());
  const [sort, setSort] = useState("recent");
  const [confirmDel, setConfirmDel] = useState(false);
  const [newOpen, setNewOpen] = useState(false);

  const toggleType = (id) => setTypeFilter(s => { const n = new Set(s); n.has(id) ? n.delete(id) : n.add(id); return n; });
  const toggleTag = (id) => setTagFilter(s => { const n = new Set(s); n.has(id) ? n.delete(id) : n.add(id); return n; });
  const clearAll = () => { setTypeFilter(new Set()); setTagFilter(new Set()); setSearch(""); };

  const filtered = useMemo(() => {
    let r = questions.filter(q => {
      if (search && !q.text.toLowerCase().includes(search.toLowerCase()) && !answerSummary(q).toLowerCase().includes(search.toLowerCase())) return false;
      if (typeFilter.size && !typeFilter.has(q.type)) return false;
      if (tagFilter.size && ![...tagFilter].some(t => q.tags.includes(t))) return false;
      return true;
    });
    if (sort === "az") r = [...r].sort((a, b) => a.text.localeCompare(b.text));
    if (sort === "type") r = [...r].sort((a, b) => a.type.localeCompare(b.type));
    return r;
  }, [questions, search, typeFilter, tagFilter, sort]);

  const sel = questions.find(q => q.id === selId) || null;
  const update = (patch) => setQuestions(qs => qs.map(q => q.id === selId ? { ...q, ...patch } : q));

  const newQuestion = () => {
    let n = 100; questions.forEach(q => { const v = parseInt(q.id.slice(2)); if (v > n) n = v; });
    const id = "Q-" + String(n + 1).padStart(4, "0");
    const nq = { id, type: "simple", text: "", answers: [{ id: Math.random().toString(36).slice(2, 8), text: "", correct: true, points: null }], tags: [], image: false, fav: false };
    setQuestions(qs => [nq, ...qs]); setSelId(id); push("New question created");
  };
  const duplicate = () => {
    if (!sel) return;
    let n = 100; questions.forEach(q => { const v = parseInt(q.id.slice(2)); if (v > n) n = v; });
    const id = "Q-" + String(n + 1).padStart(4, "0");
    const copy = { ...sel, id, fav: false, answers: sel.answers.map(a => ({ ...a, id: Math.random().toString(36).slice(2, 8) })) };
    setQuestions(qs => [copy, ...qs]); setSelId(id); push("Question duplicated");
  };
  const createFromAI = (res) => {
    const id = nextQid(questions);
    const nq = { ...res, id, fav: false }; delete nq._fallback;
    setQuestions(qs => [nq, ...qs]); setSelId(id); setNewOpen(false); push("Question added");
  };

  return (
    <div style={{ display: "flex", width: "100%", height: "100%", minHeight: 0 }}>
      <FilterRail questions={questions} theme={theme} typeFilter={typeFilter} setTypeFilter={toggleType} tagFilter={tagFilter} toggleTag={toggleTag} clearAll={clearAll} />

      {/* center */}
      <div style={{ flex: 1, minWidth: 0, display: "flex", flexDirection: "column", background: "var(--paper)" }}>
        {/* toolbar */}
        <div className="row gap10" style={{ padding: "14px 16px", borderBottom: "1px solid var(--line)", flex: "0 0 auto" }}>
          <div style={{ position: "relative", flex: 1, maxWidth: 420 }}>
            <span style={{ position: "absolute", left: 11, top: "50%", transform: "translateY(-50%)", color: "var(--ink-ghost)", pointerEvents: "none" }}><Icon d={I.search} size={16} /></span>
            <input className="input" value={search} onChange={e => setSearch(e.target.value)} placeholder="Search questions & answers…" style={{ paddingLeft: 34, height: 38 }} />
          </div>
          <div className="spacer" />
          <select className="select" value={sort} onChange={e => setSort(e.target.value)} style={{ width: "auto", height: 38, paddingRight: 28 }}>
            <option value="recent">Recently added</option>
            <option value="az">A → Z</option>
            <option value="type">By type</option>
          </select>
          <Button variant="primary" icon={I.plus} onClick={() => setNewOpen(true)}>New question</Button>
        </div>

        {/* count strip */}
        <div className="row" style={{ padding: "8px 18px", borderBottom: "1px solid var(--line)", background: "var(--surface)", flex: "0 0 auto", justifyContent: "space-between" }}>
          <span className="mono" style={{ fontSize: 11.5, color: "var(--ink-faint)" }}>
            {filtered.length} {filtered.length === 1 ? "QUESTION" : "QUESTIONS"}{(typeFilter.size || tagFilter.size || search) ? <span style={{ color: "var(--ink-ghost)" }}> · filtered from {questions.length}</span> : ""}
          </span>
          <div className="row gap6">
            {[...tagFilter].map(t => <Tag key={t} id={t} theme={theme} onRemove={() => toggleTag(t)} />)}
          </div>
        </div>

        {/* list */}
        <div style={{ flex: 1, overflowY: "auto", minHeight: 0 }}>
          {filtered.length === 0 ? (
            <div style={{ padding: "40px 20px", textAlign: "center", color: "var(--ink-faint)" }}>
              <div className="mono" style={{ fontSize: 12 }}>No questions match.</div>
              <button onClick={clearAll} style={{ marginTop: 8, color: "var(--accent)", background: "none", border: "none", cursor: "pointer", fontWeight: 600 }}>Clear filters</button>
            </div>
          ) : filtered.map(q => <QuestionRow key={q.id} q={q} theme={theme} selected={q.id === selId} onClick={() => setSelId(q.id)} density={density} />)}
        </div>
      </div>

      <DetailPanel q={sel} theme={theme} update={update} onDuplicate={duplicate} onDelete={() => setConfirmDel(true)} onClose={() => setSelId(null)} push={push} />

      {confirmDel && sel && (
        <Confirm title="Delete this question?" body={`“${sel.text.slice(0, 70)}${sel.text.length > 70 ? "…" : ""}” will be removed from your bank. This can't be undone.`}
          onConfirm={del} onClose={() => setConfirmDel(false)} />
      )}

      {newOpen && <NewQuestionModal theme={theme} assignLabel="Add to bank"
        onCreate={createFromAI} onClose={() => setNewOpen(false)} />}
    </div>
  );
}
window.QuestionBank = QuestionBank;
