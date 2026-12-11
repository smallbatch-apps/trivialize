/* ============================================================
   Trivialize — sample data
   Tags carry a `hue` (OKLCH hue). Pastel fill + strong dark label
   are derived per-theme in ui.jsx (tagColors).
   ============================================================ */

const TAGS = [
  { id: "film",      name: "Film",        hue: 28,  kind: "category" },
  { id: "music",     name: "Music",       hue: 320, kind: "category" },
  { id: "geo",       name: "Geography",   hue: 165, kind: "category" },
  { id: "history",   name: "History",     hue: 60,  kind: "category" },
  { id: "science",   name: "Science",     hue: 250, kind: "category" },
  { id: "sport",     name: "Sport",       hue: 140, kind: "category" },
  { id: "food",      name: "Food & Drink",hue: 40,  kind: "category" },
  { id: "lit",       name: "Literature",  hue: 295, kind: "category" },
  { id: "tv",        name: "TV",          hue: 200, kind: "category" },
  { id: "art",       name: "Art",         hue: 12,  kind: "category" },
  { id: "easy",      name: "Easy",        hue: 150, kind: "difficulty" },
  { id: "medium",    name: "Medium",      hue: 75,  kind: "difficulty" },
  { id: "hard",      name: "Difficult",   hue: 25,  kind: "difficulty" },
];

const TYPES = {
  simple: { id: "simple", label: "Simple",     short: "SIMPLE" },
  mc:     { id: "mc",     label: "Multiple choice", short: "M·CHOICE" },
  multi:  { id: "multi",  label: "Multiple correct", short: "M·CORRECT" },
  tf:     { id: "tf",     label: "True / False", short: "T/F" },
};

let _qn = 100;
const qid = () => "Q-" + String(++_qn).padStart(4, "0");

function ans(text, correct = false, points = null) { return { id: Math.random().toString(36).slice(2, 8), text, correct, points }; }

const QUESTIONS = [
  { id: qid(), type: "simple", text: "Which 1994 film features the line “Life is like a box of chocolates”?",
    answers: [ans("Forrest Gump", true)], tags: ["film", "easy"], image: false, fav: true },
  { id: qid(), type: "mc", text: "Who painted the ceiling of the Sistine Chapel?",
    answers: [ans("Michelangelo", true), ans("Leonardo da Vinci"), ans("Raphael"), ans("Donatello")], tags: ["art", "history", "medium"], image: true },
  { id: qid(), type: "simple", text: "What is the capital city of Australia?",
    answers: [ans("Canberra", true)], tags: ["geo", "medium"], image: false },
  { id: qid(), type: "tf", text: "The Great Wall of China is visible from space with the naked eye.",
    answers: [ans("True"), ans("False", true)], tags: ["geo", "science", "medium"], image: false },
  { id: qid(), type: "multi", text: "Which of these elements are noble gases? (Select all that apply)",
    answers: [ans("Neon", true), ans("Argon", true), ans("Oxygen"), ans("Krypton", true), ans("Nitrogen")], tags: ["science", "hard"], image: false },
  { id: qid(), type: "mc", text: "In which year did the Berlin Wall fall?",
    answers: [ans("1987"), ans("1989", true), ans("1991"), ans("1993")], tags: ["history", "medium"], image: false },
  { id: qid(), type: "simple", text: "What is the chemical symbol for gold?",
    answers: [ans("Au", true)], tags: ["science", "easy"], image: false },
  { id: qid(), type: "mc", text: "Which band released the album “The Dark Side of the Moon”?",
    answers: [ans("Led Zeppelin"), ans("Pink Floyd", true), ans("The Who"), ans("Genesis")], tags: ["music", "easy"], image: true },
  { id: qid(), type: "simple", text: "Who wrote the novel “One Hundred Years of Solitude”?",
    answers: [ans("Gabriel García Márquez", true)], tags: ["lit", "hard"], image: false },
  { id: qid(), type: "mc", text: "Which country won the FIFA World Cup in 2018?",
    answers: [ans("Croatia"), ans("Brazil"), ans("France", true), ans("Germany")], tags: ["sport", "medium"], image: false },
  { id: qid(), type: "tf", text: "A tomato is botanically classified as a fruit.",
    answers: [ans("True", true), ans("False")], tags: ["food", "science", "easy"], image: false },
  { id: qid(), type: "simple", text: "What is the longest river in the world?",
    answers: [ans("The Nile", true, 1), ans("The Amazon", true, 1)], tags: ["geo", "hard"], image: false },
  { id: qid(), type: "mc", text: "Which sitcom is set in the fictional town of Pawnee, Indiana?",
    answers: [ans("The Office"), ans("Parks and Recreation", true), ans("Brooklyn Nine-Nine"), ans("Community")], tags: ["tv", "medium"], image: false },
  { id: qid(), type: "simple", text: "What spice is derived from the Crocus sativus flower?",
    answers: [ans("Saffron", true)], tags: ["food", "hard"], image: true },
  { id: qid(), type: "mc", text: "Who directed the 1975 film “Jaws”?",
    answers: [ans("George Lucas"), ans("Steven Spielberg", true), ans("Martin Scorsese"), ans("Francis Ford Coppola")], tags: ["film", "medium"], image: false },
  { id: qid(), type: "multi", text: "Which of the following are official languages of Switzerland?",
    answers: [ans("German", true), ans("French", true), ans("Italian", true), ans("Spanish"), ans("Romansh", true)], tags: ["geo", "hard"], image: false },
  { id: qid(), type: "simple", text: "How many strings does a standard violin have?",
    answers: [ans("Four", true)], tags: ["music", "easy"], image: false },
  { id: qid(), type: "tf", text: "Mount Everest is the tallest mountain measured from base to peak.",
    answers: [ans("True"), ans("False", true)], tags: ["geo", "science", "hard"], image: false },
  { id: qid(), type: "mc", text: "Which artist is famous for the painting “The Starry Night”?",
    answers: [ans("Claude Monet"), ans("Vincent van Gogh", true), ans("Paul Cézanne"), ans("Edvard Munch")], tags: ["art", "easy"], image: true },
  { id: qid(), type: "simple", text: "What is the smallest prime number?",
    answers: [ans("Two", true)], tags: ["science", "easy"], image: false },
  { id: qid(), type: "mc", text: "In Greek mythology, who is the king of the gods?",
    answers: [ans("Poseidon"), ans("Hades"), ans("Zeus", true), ans("Apollo")], tags: ["history", "lit", "easy"], image: false },
  { id: qid(), type: "simple", text: "Which planet is known as the Red Planet?",
    answers: [ans("Mars", true)], tags: ["science", "easy"], image: false },
];

const SERIES = [
  { id: "tue",  name: "Tuesday Pub Quiz", venue: "The Crown & Anchor" },
  { id: "thur", name: "Thursday Music Night", venue: "Vinyl Bar" },
];

const EVENTS = [
  { id: "e1", seriesId: "tue", title: "Tuesday Pub Quiz — Week 24", date: "2026-06-09", venue: "The Crown & Anchor", status: "draft",
    rounds: [
      { id: "r1", name: "Picture Round", tagId: "art", target: 6, questionIds: ["Q-0102", "Q-0119"] },
      { id: "r2", name: "General Knowledge", tagId: null, target: 8, questionIds: ["Q-0103", "Q-0107", "Q-0120"] },
      { id: "r3", name: "Wipeout — Science", tagId: "science", target: 6, questionIds: ["Q-0105"] },
    ] },
  { id: "e2", seriesId: "tue", title: "Tuesday Pub Quiz — Week 23", date: "2026-06-02", venue: "The Crown & Anchor", status: "completed",
    rounds: [
      { id: "r1", name: "Picture Round", tagId: "film", target: 6, questionIds: ["Q-0101", "Q-0115"] },
      { id: "r2", name: "Sport & Leisure", tagId: "sport", target: 8, questionIds: ["Q-0110"] },
    ] },
  { id: "e3", seriesId: "thur", title: "Thursday Music Night — Vol. 7", date: "2026-06-11", venue: "Vinyl Bar", status: "published",
    rounds: [
      { id: "r1", name: "Name That Decade", tagId: "music", target: 8, questionIds: ["Q-0108", "Q-0117"] },
      { id: "r2", name: "One-Hit Wonders", tagId: "music", target: 6, questionIds: [] },
    ] },
];

Object.assign(window, { TAGS, TYPES, QUESTIONS, SERIES, EVENTS });
