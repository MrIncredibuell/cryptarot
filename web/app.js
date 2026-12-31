// The page keeps the whole reading in the URL fragment:
//
//   #s=<spread>&r=<hex bytes>[&q=<question>]
//
// The bytes alone determine the reading, so a link without q shows the same
// cards with the question kept private. Fragments are never sent to the
// server.

const $ = (id) => document.getElementById(id);

// The page defaults to the Celtic Cross (the CLI defaults to "three").
const DEFAULT_SPREAD = "cross";

// Table layouts, by group index. The Celtic Cross is laid out traditionally:
// Challenge across Present, with Potential above, Foundation below, Past to
// the left and Near Future to the right; then the staff on the right, read
// from the bottom (Self) up to the Outcome.
const LAYOUTS = {
  cross: { present: 0, challenge: 1, below: 2, left: 3, above: 4, right: 5, staff: [9, 8, 7, 6] },
};

function call(fn, ...args) {
  const v = JSON.parse(cryptarot[fn](...args));
  if (v && v.error) throw new Error(v.error);
  return v;
}

function el(tag, className, text) {
  const e = document.createElement(tag);
  if (className) e.className = className;
  if (text !== undefined) e.textContent = text;
  return e;
}

function showError(msg) {
  $("error").textContent = msg;
  $("error").hidden = !msg;
}

function render(reading, question) {
  const asked = $("asked");
  asked.replaceChildren();
  if (question) {
    asked.append(el("p", "label", "The question"), el("blockquote", "", question));
  } else {
    asked.append(el("p", "label secret", "The question was kept secret."));
  }

  $("title").textContent = reading.title;
  const layout = LAYOUTS[reading.spread];
  $("short").textContent = layout ? "" : reading.short;
  $("table").replaceChildren(...(layout ? [table(reading, layout)] : []));
  $("table").hidden = !layout;

  const groups = $("groups");
  groups.replaceChildren();
  groups.className = "spread-" + reading.spread;
  for (const [i, g] of reading.groups.entries()) {
    const sec = el("section", "group");
    sec.id = "pos-" + i;
    sec.append(el("h3", "", (reading.groups.length > 1 ? `${i + 1} · ` : "") + g.position));
    const cards = el("div", "cards");
    for (const c of g.cards) {
      const card = el("div", "card" + (c.reversed ? " reversed" : ""));
      card.append(
        el("div", "symbol", c.symbol),
        el("div", "name", c.name + (c.reversed ? " ↓" : "")),
        el("div", "role", c.role),
        el("div", "meanings", c.meanings.join(" · ")),
      );
      card.title = `${c.name} (${c.suit})${c.reversed ? ", reversed" : ""}`;
      cards.append(card);
    }
    sec.append(cards);
    if (g.interpretation) sec.append(el("p", "interpretation", g.interpretation));
    groups.append(sec);
  }

  $("share-question").hidden = !question;
  $("share-status").textContent = "";
  $("reading").hidden = false;
}

// table draws the spread as it would be laid out on a table. Each tile shows
// a position's cards and scrolls to its details when clicked.
function table(reading, layout) {
  const tile = (i, area) => {
    const g = reading.groups[i];
    const t = el("button", "tile " + area);
    t.type = "button";
    t.title = g.cards.map((c) => c.name + (c.reversed ? " (reversed)" : "")).join(" / ");
    const label = el("span", "tile-label");
    label.append(el("span", "num", String(i + 1)), el("span", "pos", g.position));
    const syms = g.cards.map((c) => el("span", "sym" + (c.reversed ? " reversed" : ""), c.symbol));
    // The Challenge lies across the Present: its cards sit at either end,
    // with the label in the middle where the two overlap.
    if (area === "challenge") t.append(syms[0], label, ...syms.slice(1));
    else if (area === "present") t.append(label, syms[0], el("span", "gap"), ...syms.slice(1));
    else t.append(label, ...syms);
    t.addEventListener("click", () => {
      const sec = $("pos-" + i);
      sec.scrollIntoView({ behavior: "smooth", block: "center" });
      sec.classList.remove("flash");
      void sec.offsetWidth; // restart the animation
      sec.classList.add("flash");
    });
    return t;
  };

  const cross = el("div", "cross");
  const center = el("div", "center");
  center.append(tile(layout.present, "present"), tile(layout.challenge, "challenge"));
  cross.append(tile(layout.above, "above"), tile(layout.left, "left"), center,
    tile(layout.right, "right"), tile(layout.below, "below"));
  const staff = el("div", "staff");
  staff.append(...layout.staff.map((i) => tile(i, "staff-card")));
  const wrap = el("div", "layout");
  wrap.append(cross, staff);
  return wrap;
}

// Renders whatever reading the URL fragment describes.
function fromHash() {
  const p = new URLSearchParams(location.hash.slice(1));
  const s = p.get("s"), r = p.get("r");
  if (!s || !r) {
    $("reading").hidden = true;
    return;
  }
  try {
    const reading = call("lay", r, s);
    const q = p.get("q") || "";
    render(reading, q);
    if ([...$("spread").options].some((o) => o.value === s)) $("spread").value = s;
    showError("");
  } catch (e) {
    $("reading").hidden = true;
    showError("This link doesn't hold a valid reading: " + e.message);
  }
}

// openLink renders the URL's reading and puts its question in the box. redraw
// calls fromHash instead, so it can't overwrite a question being typed.
function openLink() {
  fromHash();
  if ($("reading").hidden) return;
  $("question").value = new URLSearchParams(location.hash.slice(1)).get("q") || "";
}

function link(withQuestion) {
  const p = new URLSearchParams(location.hash.slice(1));
  if (!withQuestion) p.delete("q");
  return location.origin + location.pathname + "#" + p.toString();
}

async function share(withQuestion) {
  const url = link(withQuestion);
  const status = $("share-status");
  try {
    if (navigator.share) {
      await navigator.share({ title: "My cryptarot reading", url });
      return;
    }
    await navigator.clipboard.writeText(url);
    status.textContent = "Link copied!";
  } catch (e) {
    if (e.name === "AbortError") return; // share sheet dismissed
    window.prompt("Copy this link:", url);
  }
}

function draw(event) {
  event.preventDefault();
  const question = $("question").value.trim();
  if (!question) return;
  const s = $("spread").value;
  // "Just for me" mixes in the time so the reading is unique. Unchecked, the
  // input is the question alone, matching `cryptarot -spread s "question"`.
  const input = $("just-for-me").checked
    ? question + "\n" + new Date().toISOString()
    : question;
  try {
    const reading = call("read", input, s);
    const p = new URLSearchParams({ s, r: reading.hex, q: question });
    location.hash = p.toString(); // triggers hashchange -> openLink
    showError("");
  } catch (e) {
    showError(e.message);
  }
}

function init() {
  const select = $("spread");
  for (const s of call("spreads")) {
    const o = el("option", "", s.title);
    o.value = s.name;
    o.selected = s.name === DEFAULT_SPREAD;
    select.append(o);
  }
  $("ask").addEventListener("submit", draw);
  $("share-question").addEventListener("click", () => share(true));
  $("share-reading").addEventListener("click", () => share(false));
  window.addEventListener("hashchange", openLink);
  const btn = $("draw");
  btn.disabled = false;
  btn.textContent = "Draw";
  openLink();
  loadPairs();
}

// The wasm is built without the bespoke pair interpretations to keep it
// small. They're fetched once the page is usable; until they arrive (or if
// the fetch fails), readings use the generated interpretations. Once loaded,
// the reading on screen is redrawn with the bespoke text.
async function loadPairs() {
  try {
    const res = await fetch("classic.pairs.txt");
    if (!res.ok) throw new Error(res.status + " " + res.statusText);
    call("pairs", await res.text());
  } catch (e) {
    console.warn("cryptarot: using generated interpretations only:", e.message);
    return;
  }
  if (!$("reading").hidden) redraw();
}

// redraw re-renders the current reading in place, keeping the scroll position.
function redraw() {
  const y = window.scrollY;
  fromHash();
  window.scrollTo(0, y);
}

window.addEventListener("cryptarot-ready", init, { once: true });
const go = new Go();
WebAssembly.instantiateStreaming(fetch("cryptarot.wasm"), go.importObject)
  .then((res) => go.run(res.instance))
  .catch((e) => showError("Couldn't load the deck: " + e.message));
