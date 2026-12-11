/* ============================================================
   Trivialize — deck generator
   buildDeck(event, byId) -> { theme, slides[] }
   Slide model:
     { id, kind, layout, kicker, title, body, answer, options, image,
       roundId, questionId, hidden }
   Layout governs arrangement; kind governs default styling accents.
   ============================================================ */

const DECK_THEMES = {
  catalog: { name: "Card Catalog", bg: "#f4f1ea", panel: "#e8e2d4", fg: "#2b2722", muted: "#6f685c", accent: "#a8432f", accentFg: "#fdfcf9", line: "#dcd5c6", grid: "#e2dccd" },
  chalk:   { name: "Chalkboard",   bg: "#1e2a25", panel: "#28352f", fg: "#eef2ea", muted: "#9cb0a6", accent: "#e7b24c", accentFg: "#1e2a25", line: "#39473f", grid: "#26332d" },
  spotlight:{ name: "Spotlight",   bg: "#15120e", panel: "#231d16", fg: "#f6efe4", muted: "#a99a85", accent: "#e8743b", accentFg: "#15120e", line: "#312820", grid: "#1f1a14" },
  classic: { name: "Classic",      bg: "#ffffff", panel: "#eef1f6", fg: "#16191f", muted: "#5b626d", accent: "#2f5bbf", accentFg: "#ffffff", line: "#e3e7ee", grid: "#eef1f6" },
};

const SLIDE_LAYOUTS = [
  { id: "statement", label: "Statement" },
  { id: "center",    label: "Centered" },
  { id: "left",      label: "Text left" },
  { id: "image-left",label: "Image left" },
  { id: "image-right",label:"Image right" },
];

// kinds that read as section dividers (accent background option etc.)
const KIND_META = {
  "event-title":  { label: "Event title",     section: true },
  "round-title":  { label: "Round title",     section: true },
  "question":     { label: "Question",        section: false },
  "questions-end":{ label: "Pens down",        section: true },
  "answers-start":{ label: "Answers intro",    section: true },
  "restate":      { label: "Question (recap)", section: false },
  "answer":       { label: "Answer",           section: false },
  "round-end":    { label: "Round end",        section: true },
  "event-end":    { label: "Event end",        section: true },
};

let _sid = 0;
const slideId = () => "s" + (++_sid) + "-" + Math.random().toString(36).slice(2, 6);

function mkSlide(s) { return { id: slideId(), layout: "center", kicker: "", title: "", body: "", answer: "", options: null, image: false, roundId: null, questionId: null, hidden: false, ...s }; }

function buildDeck(event, byId) {
  const slides = [];
  const seriesName = (SERIES_BY_ID[event.seriesId] || {}).name || "";

  slides.push(mkSlide({ kind: "event-title", layout: "statement", kicker: seriesName, title: event.title, body: `${fmtDate(event.date)}  ·  ${event.venue}` }));

  event.rounds.forEach((r, ri) => {
    const rn = `Round ${ri + 1}`;
    const qs = r.questionIds.map(id => byId[id]).filter(Boolean);
    const themeName = r.tagId ? (TAG_BY_ID[r.tagId] || {}).name : "";

    slides.push(mkSlide({ kind: "round-title", layout: "statement", kicker: rn, title: r.name, body: themeName ? `Theme — ${themeName}` : "", roundId: r.id }));

    qs.forEach((q, qi) => {
      const opts = (q.type === "mc" || q.type === "multi") ? q.answers.map(a => a.text) : null;
      slides.push(mkSlide({ kind: "question", layout: q.image ? "image-left" : "center", kicker: `${rn} · Question ${qi + 1}`, title: q.text, options: opts, image: !!q.image, roundId: r.id, questionId: q.id }));
    });

    slides.push(mkSlide({ kind: "questions-end", layout: "statement", kicker: rn, title: "Pens down!", body: "That’s the end of the questions for this round.", roundId: r.id }));
    slides.push(mkSlide({ kind: "answers-start", layout: "statement", kicker: rn, title: "Answers", body: r.name, roundId: r.id }));

    qs.forEach((q, qi) => {
      const opts = (q.type === "mc" || q.type === "multi") ? q.answers.map(a => a.text) : null;
      slides.push(mkSlide({ kind: "restate", layout: q.image ? "image-left" : "center", kicker: `Answer ${qi + 1}`, title: q.text, options: opts, image: !!q.image, roundId: r.id, questionId: q.id }));
      slides.push(mkSlide({ kind: "answer", layout: "center", kicker: `Answer ${qi + 1}`, title: q.text, answer: answerSummary(q), roundId: r.id, questionId: q.id }));
    });

    slides.push(mkSlide({ kind: "round-end", layout: "statement", kicker: rn, title: `End of ${r.name}`, body: "Swap sheets and mark up.", roundId: r.id }));
  });

  slides.push(mkSlide({ kind: "event-end", layout: "statement", title: "Thanks for playing!", body: event.title }));

  return { theme: "catalog", slides };
}

// a blank slide for manual insertion
function blankSlide(afterKind) {
  return mkSlide({ kind: "question", layout: "center", kicker: "", title: "New slide", body: "" });
}

Object.assign(window, { DECK_THEMES, SLIDE_LAYOUTS, KIND_META, buildDeck, blankSlide, mkSlide, slideId });
