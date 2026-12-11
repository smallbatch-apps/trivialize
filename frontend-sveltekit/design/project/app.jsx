/* ============================================================
   Trivialize — app shell: nav, routing, dark-mode, tweaks, annotations
   ============================================================ */

const TWEAK_DEFAULTS = /*EDITMODE-BEGIN*/{
  "dark": false,
  "accent": "brick",
  "density": 44
}/*EDITMODE-END*/;

const ACCENTS = {
  brick:  { l: 0.52, c: 0.13, h: 30 },
  ink:    { l: 0.50, c: 0.09, h: 250 },
  forest: { l: 0.50, c: 0.10, h: 158 },
  plum:   { l: 0.50, c: 0.12, h: 320 },
};
function applyAccent(name, dark) {
  const a = ACCENTS[name] || ACCENTS.brick;
  const root = document.documentElement.style;
  const L = dark ? a.l + 0.18 : a.l;
  root.setProperty("--accent", `oklch(${L} ${a.c} ${a.h})`);
  root.setProperty("--accent-deep", `oklch(${L - 0.08} ${a.c} ${a.h})`);
  root.setProperty("--accent-soft", dark ? `oklch(0.34 ${a.c * 0.45} ${a.h})` : `oklch(0.945 ${a.c * 0.3} ${a.h + 6})`);
  root.setProperty("--accent-line", dark ? `oklch(0.45 ${a.c * 0.6} ${a.h})` : `oklch(0.86 ${a.c * 0.45} ${a.h + 4})`);
}

/* ---------- Annotations ---------- */
const ANNOTATIONS = {
  bank: [
    { sel: ".input", pos: "below", text: "Search matches question text and answers as you type." },
    { sel: "aside .label", pos: "right", text: "Filter by type, category & difficulty — chips combine to narrow the list." },
    { selText: "New question", pos: "below", text: "Creates a draft inline and opens it in the editor — no separate page." },
  ],
  planner: [
    { selFirst: "[data-anno='bankcard']", pos: "right", text: "Drag a question onto any round — or click a round, then click questions to drop them in." },
    { selFirst: "[data-anno='round']", pos: "left", text: "Each round shows live fill progress and target slots." },
  ],
};

function Annotations({ screen, on }) {
  const [pins, setPins] = useState([]);
  useEffect(() => {
    if (!on) { setPins([]); return; }
    const calc = () => {
      const defs = ANNOTATIONS[screen] || [];
      const out = [];
      defs.forEach((d, i) => {
        let el = null;
        if (d.selText) el = [...document.querySelectorAll("button")].find(b => b.textContent.trim().includes(d.selText));
        else if (d.selFirst) el = document.querySelector(d.selFirst);
        else el = document.querySelector(d.sel);
        if (!el) return;
        const r = el.getBoundingClientRect();
        let x = r.left, y = r.top;
        if (d.pos === "below") { x = r.left; y = r.bottom + 8; }
        if (d.pos === "right") { x = r.right + 8; y = r.top; }
        if (d.pos === "left") { x = r.left - 238; y = r.top; }
        out.push({ ...d, x, y, n: i + 1 });
      });
      setPins(out);
    };
    const t = setTimeout(calc, 60);
    window.addEventListener("resize", calc);
    return () => { clearTimeout(t); window.removeEventListener("resize", calc); };
  }, [screen, on]);

  if (!on) return null;
  return pins.map((p, i) => (
    <div key={i} className="annot fade" style={{ left: p.x, top: p.y, flexDirection: p.pos === "left" ? "row-reverse" : "row" }}>
      <div className="annot-dot">{p.n}</div>
      <div className="annot-txt">{p.text}</div>
    </div>
  ));
}

/* ---------- App ---------- */
function App() {
  const [t, setTweak] = useTweaks(TWEAK_DEFAULTS);
  const theme = t.dark ? "dark" : "light";

  const [authed, setAuthed] = useState(false);
  const [tab, setTab] = useState("bank");            // bank | events
  const [ev, setEv] = useState({ mode: "index", id: null }); // events sub-view
  const [selId, setSelId] = useState("Q-0101");
  const [acctOpen, setAcctOpen] = useState(false);
  const [annoOn, setAnnoOn] = useState(false);

  const [questions, setQuestions] = useState(() => QUESTIONS.map(q => ({ ...q })));
  const [events, setEvents] = useState(() => EVENTS.map(e => ({ ...e, rounds: e.rounds.map(r => ({ ...r, questionIds: [...r.questionIds] })) })));
  const [decks, setDecks] = useState({});
  const [push, toastNode] = useToasts();

  const byId = useMemo(() => Object.fromEntries(questions.map(q => [q.id, q])), [questions]);
  const openDeck = (id) => { setDecks(d => d[id] ? d : { ...d, [id]: buildDeck(events.find(e => e.id === id), byId) }); setEv({ mode: "deck", id }); };
  const setDeck = (updater) => setDecks(d => ({ ...d, [ev.id]: typeof updater === "function" ? updater(d[ev.id]) : updater }));
  const regenDeck = () => { setDecks(d => ({ ...d, [ev.id]: buildDeck(curEvent, byId) })); push("Deck regenerated from the lineup"); };

  useEffect(() => { document.documentElement.setAttribute("data-theme", theme); }, [theme]);
  useEffect(() => { applyAccent(t.accent, t.dark); }, [t.accent, t.dark]);
  useEffect(() => { document.documentElement.style.setProperty("--row-h", t.density + "px"); }, [t.density]);

  const goTab = (name) => { setTab(name); if (name === "events") setEv({ mode: "index", id: null }); setAcctOpen(false); };

  const curEvent = events.find(e => e.id === ev.id);
  const screenKey = tab === "bank" ? "bank" : (ev.mode === "planner" ? "planner" : "events");

  if (!authed) return <><Login onAuth={() => setAuthed(true)} theme={theme} /><TweaksUI t={t} setTweak={setTweak} /></>;

  return (
    <div className="app">
      {/* top bar */}
      <header className="topbar">
        <div className="brand"><div className="brand-mark">T</div><div className="brand-name">Trivia<b>lize</b></div></div>
        <nav className="nav">
          <button className={"nav-item" + (tab === "bank" ? " active" : "")} onClick={() => goTab("bank")}><Icon d={I.list} size={15} />Questions</button>
          <button className={"nav-item" + (tab === "events" ? " active" : "")} onClick={() => goTab("events")}><Icon d={I.cal} size={15} />Events</button>
          <div className="nav-item disabled" title="Future — out of scope">Live night <span className="nav-soon">soon</span></div>
        </nav>
        <div className="topbar-spacer" />
        <div className="row gap8" style={{ color: "var(--ink-faint)" }}>
          <span className="mono" style={{ fontSize: 11 }}>{questions.length} questions · {events.length} events</span>
        </div>
        <div className="acct">
          <button className="acct-btn" onClick={() => setAcctOpen(o => !o)}>
            <div className="avatar">AQ</div><span className="acct-name">Alex Q.</span><Icon d={I.chevD} size={14} style={{ color: "var(--ink-faint)" }} />
          </button>
          {acctOpen && (
            <div className="menu pop">
              <div className="menu-head"><div className="nm">Alex the Quizmaster</div><div className="em">host@crownanchor.pub</div></div>
              <button className="menu-item"><Icon d={I.user} size={15} />Account</button>
              <button className="menu-item" onClick={() => setTweak("dark", !t.dark)}><Icon d={t.dark ? I.sun : I.moon} size={15} />{t.dark ? "Light mode" : "Dark mode"}</button>
              <div className="divider" style={{ margin: "5px 0" }} />
              <button className="menu-item" onClick={() => { setAuthed(false); setAcctOpen(false); }}><Icon d={I.logout} size={15} />Sign out</button>
            </div>
          )}
        </div>
      </header>

      {/* stage */}
      <div className="stage">
        {tab === "bank" && (
          <QuestionBank questions={questions} setQuestions={setQuestions} theme={theme} selId={selId} setSelId={setSelId} density={t.density} push={push} />
        )}
        {tab === "events" && ev.mode === "index" && (
          <EventsIndex events={events} setEvents={setEvents} theme={theme} push={push} openEvent={(id) => setEv({ mode: "detail", id })} />
        )}
        {tab === "events" && ev.mode === "detail" && curEvent && (
          <EventDetail event={curEvent} setEvents={setEvents} theme={theme} push={push}
            back={() => setEv({ mode: "index", id: null })} openPlanner={(id) => setEv({ mode: "planner", id })} openDeck={openDeck} />
        )}
        {tab === "events" && ev.mode === "planner" && curEvent && (
          <Planner event={curEvent} events={events} questions={questions} setQuestions={setQuestions} setEvents={setEvents} theme={theme} push={push}
            openInBank={(qid) => { setSelId(qid); setTab("bank"); }}
            back={() => setEv({ mode: "index", id: null })} backToEvent={() => setEv({ mode: "detail", id: ev.id })} />
        )}
        {tab === "events" && ev.mode === "deck" && curEvent && decks[ev.id] && (
          <DeckEditor event={curEvent} deck={decks[ev.id]} setDeck={setDeck} theme={theme} push={push} regen={regenDeck}
            back={() => setEv({ mode: "index", id: null })} backToEvent={() => setEv({ mode: "detail", id: ev.id })} />
        )}
      </div>

      {/* annotation toggle + pins */}
      <button className="btn sm annot-toggle" onClick={() => setAnnoOn(o => !o)} style={annoOn ? { background: "var(--accent)", color: "var(--accent-ink)", borderColor: "var(--accent)" } : {}}>
        <Icon d={I.pin} size={14} fill={annoOn} stroke={annoOn ? 0 : 1.7} />{annoOn ? "Hide notes" : "Show notes"}
      </button>
      <Annotations screen={screenKey} on={annoOn} />

      {toastNode}
      <TweaksUI t={t} setTweak={setTweak} />
    </div>
  );
}

/* ---------- Tweaks panel ---------- */
function TweaksUI({ t, setTweak }) {
  return (
    <TweaksPanel title="Tweaks">
      <TweakSection label="Appearance" />
      <TweakToggle label="Dark mode" value={t.dark} onChange={v => setTweak("dark", v)} />
      <TweakColor label="Accent" value={t.accent === "brick" ? "#a8432f" : t.accent === "ink" ? "#3b5bbf" : t.accent === "forest" ? "#2f8060" : "#9a4f8e"}
        options={["#a8432f", "#3b5bbf", "#2f8060", "#9a4f8e"]}
        onChange={(hex) => { const map = { "#a8432f": "brick", "#3b5bbf": "ink", "#2f8060": "forest", "#9a4f8e": "plum" }; setTweak("accent", map[hex] || "brick"); }} />
      <TweakSection label="Density" />
      <TweakSlider label="List row height" value={t.density} min={34} max={56} step={2} unit="px" onChange={v => setTweak("density", v)} />
    </TweaksPanel>
  );
}

ReactDOM.createRoot(document.getElementById("root")).render(<App />);
