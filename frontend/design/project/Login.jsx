/* ============================================================
   Screen 1 — Login / Sign up
   Minimal, split layout. No marketing hero.
   ============================================================ */
function Login({ onAuth, theme }) {
  const [mode, setMode] = useState("signin");
  const [email, setEmail] = useState("host@crownanchor.pub");
  const [pw, setPw] = useState("trivia123");

  const submit = (e) => { e.preventDefault(); onAuth(); };

  // A few category dots for the left-panel "catalog spine" motif
  const spine = ["film", "music", "geo", "history", "science", "sport", "food", "lit", "tv", "art"];

  return (
    <div style={{ height: "100%", display: "grid", gridTemplateColumns: "1.05fr 1fr", background: "var(--paper)" }}>
      {/* Left — identity panel */}
      <div style={{ position: "relative", background: "var(--surface)", borderRight: "1px solid var(--line)", padding: "44px 56px", display: "flex", flexDirection: "column", overflow: "hidden" }}>
        <div className="brand" style={{ position: "relative", zIndex: 2 }}>
          <div className="brand-mark">T</div>
          <div className="brand-name">Trivia<b>lize</b></div>
        </div>

        <div style={{ marginTop: "auto", marginBottom: "auto", position: "relative", zIndex: 2, maxWidth: 440 }}>
          <div className="eyebrow" style={{ marginBottom: 18 }}>The quizmaster's workbench</div>
          <h1 style={{ fontSize: 46, lineHeight: 1.05, letterSpacing: "-0.025em" }}>
            Your whole question<br />backlog, finally in<br />one catalog.
          </h1>
          <p style={{ color: "var(--ink-soft)", fontSize: 16, lineHeight: 1.55, marginTop: 20, maxWidth: 380 }}>
            Write once, tag it, find it in seconds — then build any night's lineup from what you already have. No copying questions around.
          </p>
        </div>

        {/* catalog-spine motif at the foot */}
        <div style={{ position: "relative", zIndex: 2, display: "flex", gap: 6, marginTop: 24 }}>
          {spine.map((t, i) => {
            const c = tagColors(TAG_BY_ID[t].hue, theme);
            return <div key={t} style={{ height: 26 + (i % 4) * 7, width: 9, borderRadius: 3, background: c.dot, opacity: 0.85 }} />;
          })}
          <div className="mono" style={{ alignSelf: "flex-end", fontSize: 11, color: "var(--ink-ghost)", marginLeft: 8 }}>// 1,284 questions filed</div>
        </div>

        {/* faint index-card grid texture */}
        <div style={{ position: "absolute", inset: 0, opacity: 0.5,
          backgroundImage: "linear-gradient(var(--line) 1px, transparent 1px)", backgroundSize: "100% 30px", backgroundPosition: "0 70px", maskImage: "linear-gradient(transparent, black 30%, black 70%, transparent)" }} />
      </div>

      {/* Right — form */}
      <div style={{ display: "grid", placeItems: "center", padding: 40 }}>
        <div className="fade" style={{ width: "100%", maxWidth: 360 }}>
          <h2 style={{ fontSize: 27 }}>{mode === "signin" ? "Sign in" : "Create your account"}</h2>
          <p className="muted" style={{ marginTop: 6, marginBottom: 26, fontSize: 14 }}>
            {mode === "signin" ? "Welcome back. Let's get to the bank." : "Start filing questions in under a minute."}
          </p>

          <button className="btn" style={{ width: "100%", height: 42 }} onClick={onAuth}>
            <GoogleG size={17} /> Continue with Google
          </button>

          <div className="row gap12" style={{ margin: "18px 0" }}>
            <div className="divider spacer" /><span className="mono faint" style={{ fontSize: 11 }}>OR</span><div className="divider spacer" />
          </div>

          <form onSubmit={submit} className="col gap12">
            {mode === "signup" && (
              <div className="field"><span className="label">Name</span>
                <input className="input" placeholder="Alex the Quizmaster" defaultValue="" /></div>
            )}
            <div className="field"><span className="label">Email</span>
              <input className="input" type="email" value={email} onChange={e => setEmail(e.target.value)} /></div>
            <div className="field">
              <div className="row" style={{ justifyContent: "space-between" }}>
                <span className="label">Password</span>
                {mode === "signin" && <a className="mono" style={{ fontSize: 11, color: "var(--accent)" }} href="#">Forgot?</a>}
              </div>
              <input className="input" type="password" value={pw} onChange={e => setPw(e.target.value)} />
            </div>
            <Button variant="primary" style={{ width: "100%", height: 42, marginTop: 4 }} type="submit">
              {mode === "signin" ? "Sign in" : "Create account"}
            </Button>
          </form>

          <p className="muted" style={{ textAlign: "center", marginTop: 22, fontSize: 13.5 }}>
            {mode === "signin" ? "New to Trivialize?" : "Already have an account?"}{" "}
            <a style={{ color: "var(--accent)", fontWeight: 600 }} href="#" onClick={(e) => { e.preventDefault(); setMode(mode === "signin" ? "signup" : "signin"); }}>
              {mode === "signin" ? "Create an account" : "Sign in"}
            </a>
          </p>
        </div>
      </div>
    </div>
  );
}
window.Login = Login;
