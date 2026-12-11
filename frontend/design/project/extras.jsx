/* ============================================================
   Trivialize — extras
   · generateQuestion / fallback   (AI-assisted authoring)
   · QuickLook    (read-only question peek + usage history)
   · NewQuestionModal  (blank or AI-generated)
   ============================================================ */

const TAG_NAME_TO_ID = Object.fromEntries(TAGS.map(t => [t.name.toLowerCase(), t.id]));

function fallbackQuestion({ topic, difficulty, type }) {
  const t = type === "any" ? "mc" : type;
  const base = topic ? topic.trim() : "general knowledge";
  let answers;
  if (t === "tf") answers = [{ id: "t", text: "True", correct: true, points: null }, { id: "f", text: "False", correct: false, points: null }];
  else if (t === "mc") answers = ["First option", "Second option", "Third option", "Fourth option"].map((x, i) => ({ id: Math.random().toString(36).slice(2, 8), text: x, correct: i === 0, points: null }));
  else if (t === "multi") answers = ["First option", "Second option", "Third option", "Fourth option"].map((x, i) => ({ id: Math.random().toString(36).slice(2, 8), text: x, correct: i < 2, points: null }));
  else answers = [{ id: Math.random().toString(36).slice(2, 8), text: "Type the answer", correct: true, points: null }];
  const tags = []; if (["easy", "medium", "hard"].includes(difficulty)) tags.push(difficulty);
  return { type: t, text: `Draft question about ${base} — edit me`, answers, tags, image: false, _fallback: true };
}

async function generateQuestion({ topic, difficulty, type }) {
  const cats = TAGS.filter(t => t.kind === "category").map(t => t.name).join(", ");
  const typeAsk = type === "any" ? "Choose the most fitting type from simple, mc, multi, tf." : `Use type "${type}".`;
  const diffAsk = difficulty === "any" ? "" : ` Target difficulty: ${difficulty}.`;
  const prompt = `Write ONE original pub-quiz trivia question. Topic: ${topic || "general knowledge"}.${diffAsk} ${typeAsk}
Reply with ONLY valid JSON (no markdown, no prose) shaped exactly:
{"type":"simple|mc|multi|tf","text":"<question, one sentence>","answers":[{"text":"...","correct":true|false}],"category":"<one of: ${cats}>"}
Rules: simple => exactly 1 answer (correct true). mc => exactly 4 options, exactly 1 correct. multi => 4-5 options, 2 or more correct. tf => exactly two answers "True" and "False", one correct.`;
  let raw;
  try { raw = await window.claude.complete(prompt); }
  catch (e) { return fallbackQuestion({ topic, difficulty, type }); }
  try {
    const json = JSON.parse(raw.slice(raw.indexOf("{"), raw.lastIndexOf("}") + 1));
    let t = ["simple", "mc", "multi", "tf"].includes(json.type) ? json.type : (type === "any" ? "mc" : type);
    let answers = (json.answers || []).map(a => ({ id: Math.random().toString(36).slice(2, 8), text: String(a.text || "").trim(), correct: !!a.correct, points: (t === "mc" || t === "multi") ? 1 : null }));
    if (t === "tf") {
      const trueCorrect = !!(answers.find(a => /^true/i.test(a.text)) || {}).correct;
      answers = [{ id: "t", text: "True", correct: trueCorrect, points: null }, { id: "f", text: "False", correct: !trueCorrect, points: null }];
    }
    if (!answers.length) answers = [{ id: Math.random().toString(36).slice(2, 8), text: "", correct: true, points: null }];
    if ((t === "mc") && !answers.some(a => a.correct)) answers[0].correct = true;
    const tags = [];
    const cid = TAG_NAME_TO_ID[String(json.category || "").toLowerCase()]; if (cid) tags.push(cid);
    if (["easy", "medium", "hard"].includes(difficulty)) tags.push(difficulty);
    const text = String(json.text || "").trim();
    if (!text) return fallbackQuestion({ topic, difficulty, type });
    return { type: t, text, answers, tags, image: false };
  } catch (e) { return fallbackQuestion({ topic, difficulty, type }); }
}

/* ---------------- QuickLook — read-only peek + usage ---------------- */
function QuickLook({ q, theme, usage = [], currentSeriesId, currentEventId, focusRoundName, alreadyIn, onAdd, onEdit, onClose }) {
  if (!q) return null;
  const others = usage.filter(u => u.eventId !== currentEventId && u.occurred);
  const inSeries = others.filter(u => u.seriesId === currentSeriesId);
  return (
    <Modal onClose={onClose} width={520}>
      <div className="row" style={{ justifyContent: "space-between", padding: "13px 16px", borderBottom: "1px solid var(--line)" }}>
        <div className="row gap8">
          <span className="qid" style={{ fontSize: 12 }}>{q.id}</span>
          {q.fav && <Icon d={I.star} size={14} fill stroke={0} style={{ color: "var(--warn)" }} />}
          <TypeBadge type={q.type} />
        </div>
        <button onClick={onClose} className="btn icon sm" style={{ border: "none", background: "transparent", color: "var(--ink-faint)" }}><Icon d={I.close} size={16} /></button>
      </div>

      <div style={{ padding: "18px 20px", maxHeight: "62vh", overflowY: "auto" }}>
        <div style={{ fontFamily: "var(--ff-serif)", fontSize: 21, fontWeight: 500, lineHeight: 1.3 }}>{q.text}</div>
        {q.image && <div className="placeholder-img" style={{ width: "100%", height: 90, borderRadius: 8, marginTop: 14 }}>image attached</div>}

        <div className="label" style={{ margin: "18px 0 8px" }}>{q.type === "simple" ? "Accepted answers" : "Answers"}</div>
        <div className="col gap6">
          {q.answers.map(a => (
            <div key={a.id} className="row gap8" style={{ padding: "7px 10px", borderRadius: 7, border: "1px solid " + (a.correct ? "var(--accent-line)" : "var(--line)"), background: a.correct ? "var(--accent-soft)" : "var(--surface)" }}>
              <span style={{ width: 18, height: 18, borderRadius: q.type === "multi" || q.type === "simple" ? 5 : 99, border: "1.5px solid " + (a.correct ? "var(--accent)" : "var(--line-strong)"), background: a.correct ? "var(--accent)" : "transparent", color: "var(--accent-ink)", display: "grid", placeItems: "center", flex: "0 0 auto" }}>{a.correct && <Icon d={I.check} size={11} stroke={3} />}</span>
              <span style={{ flex: 1, fontSize: 14, fontWeight: a.correct ? 600 : 500, color: a.correct ? "var(--accent-deep)" : "var(--ink)" }}>{a.text || <span className="faint">—</span>}</span>
              {a.points != null && <span className="mono faint" style={{ fontSize: 11 }}>{a.points} pt</span>}
            </div>
          ))}
        </div>

        {q.tags.length > 0 && <div style={{ display: "flex", flexWrap: "wrap", gap: 6, marginTop: 16 }}>{q.tags.map(t => <Tag key={t} id={t} theme={theme} />)}</div>}

        {/* usage history */}
        <div className="label" style={{ margin: "22px 0 8px", display: "flex", alignItems: "center", gap: 6 }}><Icon d={I.clock} size={13} />Usage history</div>
        {others.length === 0 ? (
          <div className="row gap8" style={{ padding: "10px 12px", borderRadius: 8, background: "var(--ok-soft)", color: "var(--ink-soft)", fontSize: 13 }}>
            <Icon d={I.check} size={14} stroke={2.5} style={{ color: "var(--ok)" }} /><span style={{ fontWeight: 600 }}>Never used — fresh question.</span>
          </div>
        ) : (
          <div className="col gap6">
            {others.map((u, i) => {
              const sameSeries = u.seriesId === currentSeriesId;
              return (
                <div key={i} className="row gap10" style={{ padding: "8px 11px", borderRadius: 8, border: "1px solid " + (sameSeries ? "var(--warn)" : "var(--line)"), background: sameSeries ? "var(--warn-soft)" : "var(--surface)", borderLeftWidth: sameSeries ? 3 : 1 }}>
                  <div style={{ minWidth: 0, flex: 1 }}>
                    <div style={{ fontWeight: 600, fontSize: 13, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>{u.title}</div>
                    <div className="muted" style={{ fontSize: 11.5 }}>{(SERIES_BY_ID[u.seriesId] || {}).name || "Standalone"} · {fmtDate(u.date)}</div>
                  </div>
                  {sameSeries && <span className="mono" style={{ fontSize: 10, fontWeight: 700, color: "var(--warn)", textTransform: "uppercase" }}>this series</span>}
                  <span className="mono" style={{ fontSize: 11, color: "var(--ink-faint)" }}>{relativeTime(u.date)}</span>
                </div>
              );
            })}
            {inSeries.length > 0 && (
              <div className="row gap8" style={{ marginTop: 4, fontSize: 12, color: "var(--warn)", fontWeight: 600 }}>
                <Icon d={I.warn} size={13} stroke={2} />Used in this series — players may remember it.
              </div>
            )}
          </div>
        )}
      </div>

      <div className="row gap8" style={{ justifyContent: "space-between", padding: "12px 16px", borderTop: "1px solid var(--line)" }}>
        <Button variant="ghost" icon={I.pencil} onClick={() => { onEdit && onEdit(); }}>Open in bank</Button>
        <div className="row gap8">
          <Button variant="ghost" onClick={onClose}>Close</Button>
          {onAdd && (alreadyIn
            ? <span className="row gap6" style={{ color: "var(--ok)", fontWeight: 600, fontSize: 13, paddingRight: 4 }}><Icon d={I.check} size={15} stroke={2.5} />In this lineup</span>
            : <Button variant="primary" icon={I.plus} onClick={onAdd}>{focusRoundName ? `Add to ${focusRoundName}` : "Add to round"}</Button>)}
        </div>
      </div>
    </Modal>
  );
}

/* ---------------- NewQuestionModal — blank or AI ---------------- */
function NewQuestionModal({ theme, assignLabel, initialTags = [], contextLabel, onCreate, onClose }) {
  const [draft, setDraft] = useState({ type: "simple", text: "", answers: [{ id: Math.random().toString(36).slice(2, 8), text: "", correct: true, points: null }], tags: initialTags, image: false });
  const [busy, setBusy] = useState(false);
  const [tagPick, setTagPick] = useState(false);
  const [aiNote, setAiNote] = useState(null);
  const textRef = useRef(null);
  const update = (patch) => setDraft(d => ({ ...d, ...patch }));

  useEffect(() => { if (textRef.current) { textRef.current.style.height = "auto"; textRef.current.style.height = textRef.current.scrollHeight + "px"; } }, [draft.text]);

  const changeType = (t) => {
    let answers = draft.answers;
    if (t === "tf") answers = [{ id: "t", text: "True", correct: true, points: null }, { id: "f", text: "False", correct: false, points: null }];
    else if (draft.type === "tf") answers = [{ id: Math.random().toString(36).slice(2, 8), text: "", correct: true, points: t === "mc" || t === "multi" ? 1 : null }];
    else if ((t === "mc" || t === "multi") && draft.type === "simple") answers = draft.answers.map(a => ({ ...a, points: 1 }));
    update({ type: t, answers });
  };

  // AI just drafts the wording — it reads the type / category / difficulty you've already chosen.
  const writeForMe = async () => {
    setBusy(true); setAiNote(null);
    const cat = draft.tags.map(id => TAG_BY_ID[id]).find(t => t && t.kind === "category");
    const diff = draft.tags.map(id => TAG_BY_ID[id]).find(t => t && t.kind === "difficulty");
    const res = await generateQuestion({ topic: cat ? cat.name : "", difficulty: diff ? diff.id : "any", type: draft.type });
    update({ text: res.text, answers: res.answers });
    setAiNote(res._fallback ? "Offline template — edit freely." : "Drafted — review & edit as your own.");
    setBusy(false);
  };

  const available = TAGS.filter(t => !draft.tags.includes(t.id));
  const valid = draft.text.trim().length > 0 && draft.answers.some(a => a.text.trim());

  return (
    <Modal onClose={onClose} width={540}>
      <div className="row" style={{ justifyContent: "space-between", padding: "14px 18px", borderBottom: "1px solid var(--line)" }}>
        <div className="row gap10">
          <h3 style={{ fontSize: 19 }}>New question</h3>
          {contextLabel && <span className="row gap6" style={{ fontSize: 11.5, fontWeight: 700, color: "var(--accent-deep)", background: "var(--accent-soft)", border: "1px solid var(--accent-line)", borderRadius: 99, padding: "2px 10px" }}><Icon d={I.layers} size={12} />{contextLabel}</span>}
        </div>
        <button onClick={onClose} className="btn icon sm" style={{ border: "none", background: "transparent", color: "var(--ink-faint)" }}><Icon d={I.close} size={16} /></button>
      </div>

      <div style={{ padding: "18px 20px", maxHeight: "66vh", overflowY: "auto" }}>
        {/* Question text + subtle AI assist */}
        <div className="row" style={{ justifyContent: "space-between", alignItems: "center", marginBottom: 6 }}>
          <span className="label">Question</span>
          <button onClick={writeForMe} disabled={busy} title="Draft the wording from your type & tags"
            style={{ display: "inline-flex", alignItems: "center", gap: 6, height: 24, padding: "0 9px", borderRadius: 99, border: "1px solid var(--line-strong)", background: "var(--surface)", color: "var(--ink-soft)", cursor: busy ? "default" : "pointer", fontSize: 11.5, fontWeight: 600, font: "inherit" }}>
            {busy ? <span className="spin" style={{ width: 11, height: 11, border: "2px solid currentColor", borderRightColor: "transparent", borderRadius: 99, display: "inline-block" }} /> : <Icon d={I.spark} size={12} fill stroke={0} style={{ color: "var(--ink-faint)" }} />}
            {busy ? "Writing…" : draft.text.trim() ? "Rewrite for me" : "Write one for me"}
          </button>
        </div>
        <textarea ref={textRef} value={draft.text} onChange={e => update({ text: e.target.value })} placeholder="Type your question — or let AI draft it from the type & tags below…"
          style={{ width: "100%", border: "1px solid var(--line-strong)", borderRadius: 8, background: "var(--surface)", resize: "none", overflow: "hidden",
            fontFamily: "var(--ff-serif)", fontSize: 19, lineHeight: 1.3, fontWeight: 500, color: "var(--ink)", padding: "10px 12px", outline: "none", minHeight: 52 }} />
        {aiNote && <div className="row gap6 faint" style={{ fontSize: 11, marginTop: 6 }}><Icon d={I.spark} size={11} fill stroke={0} />{aiNote}</div>}

        {/* Type */}
        <div style={{ marginTop: 18 }}>
          <span className="label" style={{ display: "block", marginBottom: 7 }}>Type</span>
          <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 6 }}>
            {Object.keys(TYPES).map(t => {
              const active = draft.type === t;
              return (
                <button key={t} onClick={() => changeType(t)} className="row gap8"
                  style={{ padding: "8px 11px", borderRadius: 8, cursor: "pointer", font: "inherit", fontWeight: 600, fontSize: 13,
                    border: "1px solid " + (active ? "var(--accent)" : "var(--line-strong)"), background: active ? "var(--accent-soft)" : "var(--surface)", color: active ? "var(--accent-deep)" : "var(--ink-soft)" }}>
                  <Icon d={TYPE_ICON[t]} size={14} stroke={2} />{TYPES[t].label}
                </button>
              );
            })}
          </div>
        </div>

        {/* Answers */}
        <div style={{ marginTop: 20 }}><AnswerEditor q={draft} update={update} theme={theme} /></div>

        {/* Tags */}
        <div style={{ marginTop: 22 }}>
          <span className="label" style={{ display: "block", marginBottom: 8 }}>Tags <span className="faint" style={{ textTransform: "none", letterSpacing: 0, fontWeight: 500 }}>· category & difficulty guide the AI draft</span></span>
          <div style={{ display: "flex", flexWrap: "wrap", gap: 6, alignItems: "center" }}>
            {draft.tags.map(t => <Tag key={t} id={t} theme={theme} onRemove={() => update({ tags: draft.tags.filter(x => x !== t) })} />)}
            <div style={{ position: "relative" }}>
              <button onClick={() => setTagPick(v => !v)} className="row gap6" style={{ height: 21, padding: "0 9px", borderRadius: 99, border: "1px dashed var(--line-strong)", background: "transparent", color: "var(--ink-soft)", cursor: "pointer", fontSize: 11.5, fontWeight: 700 }}><Icon d={I.plus} size={11} stroke={2.4} /> Tag</button>
              {tagPick && (
                <div className="pop" style={{ position: "absolute", top: 26, left: 0, zIndex: 20, width: 200, background: "var(--surface)", border: "1px solid var(--line)", borderRadius: 10, boxShadow: "var(--shadow-lg)", padding: 10 }}>
                  {available.length === 0 ? <div className="muted" style={{ fontSize: 12, padding: 4 }}>All tags applied.</div> :
                    [["Category", TAGS.filter(t => t.kind === "category")], ["Difficulty", TAGS.filter(t => t.kind === "difficulty")]].map(([lbl, list]) => {
                      const items = list.filter(t => !draft.tags.includes(t.id));
                      if (!items.length) return null;
                      return (
                        <div key={lbl} style={{ marginBottom: 8 }}>
                          <div className="label" style={{ color: "var(--ink-ghost)", marginBottom: 6 }}>{lbl}</div>
                          <div style={{ display: "flex", flexWrap: "wrap", gap: 5 }}>
                            {items.map(t => <Tag key={t.id} id={t.id} theme={theme} onClick={() => { update({ tags: [...draft.tags, t.id] }); setTagPick(false); }} />)}
                          </div>
                        </div>
                      );
                    })}
                </div>
              )}
            </div>
          </div>
        </div>
      </div>

      <div className="row gap8" style={{ justifyContent: "flex-end", padding: "12px 18px", borderTop: "1px solid var(--line)" }}>
        <Button variant="ghost" onClick={onClose}>Cancel</Button>
        <Button variant="primary" icon={I.check} disabled={!valid} onClick={() => onCreate(draft)}>{assignLabel || "Add to bank"}</Button>
      </div>
    </Modal>
  );
}

Object.assign(window, { generateQuestion, fallbackQuestion, QuickLook, NewQuestionModal });
