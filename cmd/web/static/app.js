"use strict";

// ================= утилиты =================
const $ = (sel, el = document) => el.querySelector(sel);
const $$ = (sel, el = document) => [...el.querySelectorAll(sel)];
const main = $("#main");
const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const store = {
  get(k, d) { try { const v = localStorage.getItem("gocourse:" + k); return v === null ? d : JSON.parse(v); } catch { return d; } },
  set(k, v) { try { localStorage.setItem("gocourse:" + k, JSON.stringify(v)); } catch {} },
};

class AuthError extends Error {}

async function api(path, opts = {}) {
  const res = await fetch(path, {
    ...opts,
    credentials: "same-origin",
    headers: { "X-Course": "1", ...(opts.body ? { "Content-Type": "application/json" } : {}), ...(opts.headers || {}) },
  });
  if (res.status === 401 && !path.startsWith("/api/login")) { showLogin(); throw new AuthError("нужно войти"); }
  if (!res.ok) throw new Error((await res.text()).trim() || res.statusText);
  const ct = res.headers.get("Content-Type") || "";
  return ct.includes("json") ? res.json() : res.text();
}
const post = (path, body) => api(path, { method: "POST", body: JSON.stringify(body || {}) });

function toast(msg, ms = 2600) {
  const t = $("#toast");
  t.textContent = msg;
  t.classList.add("show");
  clearTimeout(toast._t);
  toast._t = setTimeout(() => t.classList.remove("show"), ms);
}

function confirmModal(title, text, okLabel = "OK") {
  return new Promise((resolve) => {
    const m = $("#modal");
    $("#modalTitle").textContent = title;
    $("#modalText").textContent = text;
    $("#modalOk").textContent = okLabel;
    m.hidden = false;
    const done = (v) => { m.hidden = true; $("#modalOk").onclick = $("#modalCancel").onclick = null; resolve(v); };
    $("#modalOk").onclick = () => done(true);
    $("#modalCancel").onclick = () => done(false);
  });
}

function slugify(s) {
  return s.toLowerCase().replace(/[`*_]/g, "").trim()
    .replace(/[\s\-./]+/g, "-").replace(/[^\p{L}\p{N}-]/gu, "").replace(/^-+|-+$/g, "") || "section";
}

const starStr = (n) => (n ? "⭐".repeat(n) : "");
const stIcon = (s) => s === "pass" ? '<span class="st pass">✓</span>' : s === "fail" ? '<span class="st fail">✗</span>' : '<span class="st none">○</span>';
const pctStr = (x) => Math.round(100 * x) + "%";
const shortTitle = (t) => t.replace(/^Глава\s+\d+\.\s*/, "").replace(/^Приложение[.:]?\s*/, "");

function ring(p, size = 44, stroke = 5) {
  const r = (size - stroke) / 2, c = 2 * Math.PI * r;
  return `<svg class="ring" width="${size}" height="${size}" viewBox="0 0 ${size} ${size}">
    <circle cx="${size / 2}" cy="${size / 2}" r="${r}" stroke-width="${stroke}" class="ring-bg"/>
    <circle cx="${size / 2}" cy="${size / 2}" r="${r}" stroke-width="${stroke}" class="ring-fg"
      stroke-dasharray="${c}" stroke-dashoffset="${c * (1 - p)}" transform="rotate(-90 ${size / 2} ${size / 2})"/>
    <text x="50%" y="50%" dominant-baseline="central" text-anchor="middle">${Math.round(p * 100)}</text></svg>`;
}
const bar = (done, total, cls = "") => `<div class="progress ${cls}"><div class="progress-fill" style="width:${total ? (100 * done / total) : 0}%"></div></div>`;

function cm(el, opts = {}) {
  return CodeMirror(el, {
    mode: "go", theme: "material-darker", lineNumbers: true, indentWithTabs: true, indentUnit: 4, tabSize: 4,
    matchBrackets: true, autoCloseBrackets: true, styleActiveLine: true, lineWrapping: false, ...opts,
  });
}

// ================= состояние и прогресс =================
let CFG = { mode: "local", user: null };
let TOC = [];
let EX = [];
let P = { exercises: {}, sections: {}, questions: {}, visited: {} };
let cleanup = null;

const PARTS = [
  [1, "Часть I. Основы языка"], [5, "Часть II. Данные"], [9, "Часть III. Абстракции"],
  [13, "Часть IV. Конкурентность"], [16, "Часть V. Практика"], [21, "Часть VI. Итог"], [22, "Часть VII. Продвинутое"],
];

async function loadTOC() {
  const d = await api("/api/toc");
  TOC = d.chapters;
  EX = TOC.flatMap((c) => c.exercises);
  setProgress(d.progress);
}

function setProgress(p) {
  P = p || P;
  for (const k of ["exercises", "sections", "questions", "visited"]) P[k] = P[k] || {};
  renderProgress();
}

function chapterByKey(key) { return TOC.find((c) => c.key === key); }
function exById(id) { return EX.find((e) => e.id === id); }
const exStatus = (id) => P.exercises[id] || "";

// Статистика главы: разделы, вопросы, упражнения и общий процент.
function chStats(c) {
  const content = (c.sections || []).filter((s) => s.kind === "content");
  const secMap = P.sections[c.slug] || {};
  const qMap = P.questions[c.slug] || {};
  const s = { secDone: content.filter((x) => secMap[x.id]).length, secTotal: content.length,
    qKnow: Object.values(qMap).filter((v) => v === "know").length, qAgain: Object.values(qMap).filter((v) => v === "again").length, qTotal: c.questions || 0,
    exDone: c.exercises.filter((e) => exStatus(e.id) === "pass").length, exTotal: c.exercises.length };
  const parts = [];
  if (s.secTotal) parts.push(s.secDone / s.secTotal);
  if (s.qTotal) parts.push(Math.min(1, s.qKnow / s.qTotal));
  if (s.exTotal) parts.push(s.exDone / s.exTotal);
  s.pct = parts.length ? parts.reduce((a, b) => a + b, 0) / parts.length : 0;
  s.started = s.secDone + s.qKnow + s.qAgain + s.exDone > 0 || !!P.visited[c.slug];
  return s;
}

function totalStats() {
  const t = { secDone: 0, secTotal: 0, qKnow: 0, qTotal: 0, exDone: 0, exTotal: 0, chDone: 0 };
  for (const c of TOC) {
    const s = chStats(c);
    for (const k of ["secDone", "secTotal", "qKnow", "qTotal", "exDone", "exTotal"]) t[k] += s[k];
    if (s.pct >= 0.999) t.chDone++;
  }
  const parts = [t.secDone / (t.secTotal || 1), Math.min(1, t.qKnow / (t.qTotal || 1)), t.exDone / (t.exTotal || 1)];
  t.pct = parts.reduce((a, b) => a + b, 0) / 3;
  return t;
}

function renderProgress() {
  if (!TOC.length) return;
  const t = totalStats();
  $("#totalFill").style.width = pctStr(t.pct);
  $("#totalText").textContent = `${pctStr(t.pct)} курса`;
  $("#totalWrap").title = `Разделы ${t.secDone}/${t.secTotal} · вопросы ${t.qKnow}/${t.qTotal} · упражнения ${t.exDone}/${t.exTotal}`;
}

async function markSection(slug, id, done) {
  setProgress(await post("/api/progress/section", { chapter: slug, section: id, done }));
  renderSidebar();
}
async function markQuestion(slug, q, value) {
  setProgress(await post("/api/progress/question", { chapter: slug, q, value }));
  renderSidebar();
}
function visit(chapter, href, title) {
  P.last = { href, title };
  if (chapter) P.visited[chapter] = Date.now() / 1000;
  post("/api/progress/visit", { chapter, href, title }).catch(() => {});
}

// ================= шапка и сайдбар =================
function renderTopbar() {
  const server = CFG.mode === "server";
  $("#friendsLink").hidden = !server || !CFG.user;
  $("#scanBtn").hidden = server;
  $("#userBox").hidden = !server || !CFG.user;
  if (server && CFG.user) $("#userName").textContent = CFG.user.name;
}

function currentRoute() { return location.hash.replace(/^#\/?/, ""); }

function renderSidebar() {
  if (!TOC.length) return;
  const route = currentRoute();
  let activeCh = "";
  if (route.startsWith("ch/")) activeCh = route.split("/")[1];
  if (route.startsWith("ex/")) { const c = chapterByKey(route.split("/")[1]); activeCh = c ? c.slug : ""; }
  const activeEx = route.startsWith("ex/") ? route.slice(3) : "";

  let html = "", pi = 0, appendix = false;
  for (const c of TOC) {
    while (c.num && pi < PARTS.length && c.num >= PARTS[pi][0]) { html += `<div class="part">${PARTS[pi][1]}</div>`; pi++; }
    if (c.num === 0 && !appendix) { html += `<div class="part">Приложение</div>`; appendix = true; }
    const s = chStats(c);
    html += `<a class="ch-link ${c.slug === activeCh ? "active" : ""} ${s.pct >= 0.999 ? "complete" : ""}" href="#/ch/${c.slug}">
      <span class="ch-num">${c.num || "★"}</span>
      <span class="ch-main"><span class="ch-title">${esc(shortTitle(c.title))}</span>${bar(s.pct, 1, "thin")}</span>
      <span class="ch-count ${s.pct >= 0.999 ? "done" : ""}">${s.pct >= 0.999 ? "✓" : s.started ? pctStr(s.pct) : ""}</span></a>`;
    if (c.slug === activeCh && c.exercises.length) {
      html += `<div class="ex-list">` + c.exercises.map((e) =>
        `<a class="ex-link ${e.id === activeEx ? "active" : ""}" href="#/ex/${e.id}">${stIcon(exStatus(e.id))}<span>${esc(e.title)}</span></a>`).join("") + `</div>`;
    }
  }
  $("#sidebar").innerHTML = html;
  const act = $(".ex-link.active, .ch-link.active", $("#sidebar"));
  if (act) act.scrollIntoView({ block: "nearest" });
}

// ================= вход =================
function showLogin() {
  document.body.classList.add("auth-mode");
  if (cleanup) { try { cleanup(); } catch {} cleanup = null; }
  let mode = "login";
  const draw = () => {
    main.innerHTML = `<div class="auth"><div class="auth-card">
      <div class="auth-logo">🐹</div><h1>Курс Go</h1>
      <p class="muted">Полный курс по Go: главы, примеры, упражнения с автопроверкой и прогресс.</p>
      <div class="seg"><button class="${mode === "login" ? "on" : ""}" data-m="login">Вход</button><button class="${mode === "register" ? "on" : ""}" data-m="register">Регистрация</button></div>
      <form id="authForm">
        <label>Имя<input name="name" autocomplete="username" required minlength="3" maxlength="32"></label>
        <label>Пароль<input name="password" type="password" autocomplete="${mode === "login" ? "current-password" : "new-password"}" required minlength="${mode === "login" ? 1 : 8}"></label>
        ${mode === "register" && CFG.invite ? `<label>Код приглашения<input name="invite" required autocomplete="off"></label>` : ""}
        ${mode === "register" ? `<p class="muted small">Пароль — минимум 8 символов. Прогресс сохраняется в твоём аккаунте.</p>` : ""}
        <div class="auth-err" id="authErr"></div>
        <button class="btn primary wide" type="submit">${mode === "login" ? "Войти" : "Создать аккаунт"}</button>
      </form></div></div>`;
    $$(".seg button").forEach((b) => (b.onclick = () => { mode = b.dataset.m; draw(); }));
    $("#authForm").onsubmit = async (e) => {
      e.preventDefault();
      const f = new FormData(e.target);
      const btn = $("button[type=submit]", e.target);
      btn.disabled = true;
      try {
        const r = await api(mode === "login" ? "/api/login" : "/api/register", { method: "POST", body: JSON.stringify(Object.fromEntries(f)) });
        CFG.user = { name: r.name };
        document.body.classList.remove("auth-mode");
        await start();
      } catch (err) {
        $("#authErr").textContent = err.message;
      } finally { btn.disabled = false; }
    };
    $("input[name=name]").focus();
  };
  draw();
}

// ================= главная =================
function renderHome() {
  const t = totalStats();
  const next = EX.find((e) => exStatus(e.id) !== "pass");
  const again = [];
  for (const c of TOC) {
    for (const [q, v] of Object.entries(P.questions[c.slug] || {})) if (v === "again") again.push({ c, q: +q });
  }
  const resume = TOC.find((c) => { const s = chStats(c); return s.started && s.pct < 0.999; });
  main.innerHTML = `<div class="home">
    <div class="dash">
      <div class="dash-main">
        ${ring(t.pct, 120, 10)}
        <div><h1>${CFG.mode === "server" ? `Привет, ${esc(CFG.user.name)}!` : "🐹 Курс Go"}</h1>
          <p class="muted">Курс пройден на ${pctStr(t.pct)} · завершено глав: ${t.chDone} из ${TOC.length}</p>
          <div class="hero-actions">
            ${P.last ? `<a class="btn primary" href="${esc(P.last.href)}">▶ Продолжить: ${esc(P.last.title)}</a>` : `<a class="btn primary" href="#/ch/${TOC[0]?.slug}">▶ Начать с главы 1</a>`}
            ${next ? `<a class="btn" href="#/ex/${next.id}">📝 ${esc(next.title)}</a>` : ""}
          </div></div>
      </div>
      <div class="stats">
        <div class="stat"><span>📖 Разделы изучены</span><b>${t.secDone} / ${t.secTotal}</b>${bar(t.secDone, t.secTotal)}</div>
        <div class="stat"><span>❓ Вопросы — знаю</span><b>${t.qKnow} / ${t.qTotal}</b>${bar(t.qKnow, t.qTotal)}</div>
        <div class="stat"><span>📝 Упражнения решены</span><b>${t.exDone} / ${t.exTotal}</b>${bar(t.exDone, t.exTotal)}</div>
      </div>
    </div>
    ${again.length ? `<div class="panel"><b>↻ Повторить (${again.length})</b><p class="muted small">Вопросы для самопроверки, на которые ты отметил «Повторить».</p>
      <div class="again">${again.slice(0, 12).map(({ c, q }) => `<a class="chip" href="#/ch/${c.slug}/q-${q}">Гл. ${c.num || "★"} · вопрос ${q}</a>`).join("")}${again.length > 12 ? `<span class="muted small">и ещё ${again.length - 12}</span>` : ""}</div></div>` : ""}
    ${resume && !P.last ? "" : ""}
    <h2 class="cards-title">Главы</h2>
    <div class="cards">${TOC.map((c) => {
      const s = chStats(c);
      return `<a class="card ${s.pct >= 0.999 ? "complete" : ""}" href="#/ch/${c.slug}">
        <div class="card-top"><div><div class="n">${c.num ? "Глава " + c.num : "Приложение"}</div>
        <h3>${esc(shortTitle(c.title))}</h3></div>${ring(s.pct, 40, 4)}</div>
        <div class="mini"><span>📖 ${s.secDone}/${s.secTotal}</span>${s.qTotal ? `<span>❓ ${s.qKnow}/${s.qTotal}</span>` : ""}${s.exTotal ? `<span>📝 ${s.exDone}/${s.exTotal}</span>` : ""}</div>
      </a>`;
    }).join("")}</div>
    <div class="howto"><b>Как заниматься и как считается прогресс</b><ol>
      <li><b>Разделы.</b> Читай главу; в конце каждого раздела нажимай «✓ Раздел изучен». Справа (или вверху на телефоне) — прогресс главы.</li>
      <li><b>Вопросы.</b> В конце главы — вопросы для самопроверки. Ответь мысленно, открой ответ и отметь «Знал» или «Повторить».</li>
      <li><b>Упражнения.</b> Пиши код в редакторе и жми «Проверить» (<kbd>Ctrl</kbd>+<kbd>Enter</kbd>). Решённое засчитывается автоматически.</li>
      <li>Процент главы — среднее из трёх частей: разделы, вопросы, упражнения.</li>
    </ol></div>
  </div>`;
}

// ================= друзья =================
async function renderFriends() {
  main.innerHTML = `<div class="loading">Загрузка…</div>`;
  const d = await api("/api/friends");
  const T = d.totals;
  const ago = (ts) => {
    if (!ts) return "—";
    const s = Date.now() / 1000 - ts;
    if (s < 3600) return Math.max(1, Math.round(s / 60)) + " мин назад";
    if (s < 86400) return Math.round(s / 3600) + " ч назад";
    return Math.round(s / 86400) + " дн назад";
  };
  main.innerHTML = `<div class="home"><h1>👥 Друзья</h1><p class="muted">Прогресс всех участников курса.</p>
    <div class="table-wrap"><table class="lb"><thead><tr><th>#</th><th>Участник</th><th>📝 Упражнения</th><th>📖 Разделы</th><th>❓ Вопросы</th><th>Активность</th></tr></thead><tbody>
    ${d.rows.map((r, i) => `<tr class="${r.me ? "me" : ""}"><td>${i + 1}</td><td>${esc(r.name)}${r.me ? " (ты)" : ""}</td>
      <td>${r.exercises}/${T.exercises}${bar(r.exercises, T.exercises, "thin")}</td>
      <td>${r.sections}/${T.sections}${bar(r.sections, T.sections, "thin")}</td>
      <td>${r.questions}/${T.questions}${bar(r.questions, T.questions, "thin")}</td>
      <td class="muted">${ago(r.updated)}</td></tr>`).join("")}
    </tbody></table></div></div>`;
}

// ================= глава =================
async function renderChapter(slug, anchor) {
  const ch = TOC.find((c) => c.slug === slug);
  if (!ch) { main.innerHTML = `<div class="empty">Глава не найдена</div>`; return; }
  main.innerHTML = `<div class="loading">Загрузка главы…</div>`;
  const data = await api("/api/chapter/" + slug);
  visit(slug, "#/ch/" + slug, ch.title);

  main.innerHTML = `<div class="read-bar"><div></div></div><div class="chapter-wrap">
    <div class="article-col"><div class="ch-progress" id="chProgress"></div><article class="article md" id="article"></article></div>
    <nav class="page-toc" id="pageToc"></nav></div>`;
  const art = $("#article");
  art.innerHTML = marked.parse(data.markdown, { gfm: true });

  // Разделы: сопоставляем верхние h2 с разделами с сервера (по порядку, с проверкой текста).
  const h2s = $$(":scope > h2", art);
  const secs = data.sections;
  const byOrder = h2s.length === secs.length;
  const sectionOf = new Map();
  h2s.forEach((h, i) => {
    let s = byOrder ? secs[i] : secs.find((x) => slugify(x.title) === slugify(h.textContent));
    if (!s) s = { id: slugify(h.textContent), title: h.textContent, kind: "content", untracked: true };
    h.id = s.id;
    sectionOf.set(h, s);
  });
  // Остальные заголовки — тоже с якорями.
  const seen = {};
  for (const h of $$("h3, h4", art)) {
    let id = "h-" + slugify(h.textContent);
    if (seen[id]) id += "-" + seen[id]++; else seen[id] = 1;
    h.id = id;
  }

  // Кнопка «Раздел изучен» в конце каждого содержательного раздела.
  h2s.forEach((h, i) => {
    const s = sectionOf.get(h);
    if (s.kind !== "content" || s.untracked) return;
    const box = document.createElement("div");
    box.className = "sec-done";
    box.dataset.sec = s.id;
    const nextH = h2s[i + 1];
    if (nextH) art.insertBefore(box, nextH); else art.appendChild(box);
    const mark = document.createElement("span");
    mark.className = "sec-mark";
    mark.dataset.sec = s.id;
    h.prepend(mark);
  });

  // Вопросы для самопроверки: «Знал» / «Повторить».
  const qSec = h2s.find((h) => sectionOf.get(h).kind === "questions");
  let qDetails = [];
  if (qSec) {
    let el = qSec.nextElementSibling;
    while (el && el.tagName !== "H2") {
      if (el.tagName === "DETAILS") qDetails.push(el); else qDetails.push(...$$("details", el));
      el = el.nextElementSibling;
    }
    qDetails = qDetails.slice(0, data.questions);
    qDetails.forEach((d, i) => {
      const q = i + 1;
      d.dataset.q = q;
      const li = d.closest("li");
      (li || d).id = "q-" + q;
      const box = document.createElement("div");
      box.className = "q-rate";
      box.innerHTML = `<span class="muted small">Как ответил?</span>
        <button class="btn small q-know" data-v="know">✓ Знал</button><button class="btn small q-again" data-v="again">↻ Повторить</button>`;
      d.appendChild(box);
      $$("button", box).forEach((b) => (b.onclick = async () => {
        const cur = (P.questions[slug] || {})[q];
        await markQuestion(slug, q, cur === b.dataset.v ? "" : b.dataset.v);
        paint();
      }));
    });
  }

  // Ссылки.
  for (const a of $$("a[href]", art)) {
    const href = a.getAttribute("href");
    let m;
    if ((m = href.match(/^(?:\.\.\/)?(?:chapters\/)?(\d\d-[\w-]+|appendix-[\w-]+)\.md(?:#(.*))?$/))) {
      a.setAttribute("href", `#/ch/${m[1]}` + (m[2] ? "/" + m[2] : ""));
    } else if (href.startsWith("#") && !href.startsWith("#/")) {
      a.setAttribute("href", `#/ch/${slug}/${href.slice(1)}`);
    } else if ((m = href.match(/exercises\/(ch\d+\/ex\d+_[a-z0-9_]+)/))) {
      a.setAttribute("href", `#/ex/${m[1]}`);
    } else if (/^https?:/.test(href)) {
      a.target = "_blank"; a.rel = "noopener";
    }
  }
  for (const c of $$("code", art)) {
    if (c.closest("pre")) continue;
    const m = c.textContent.trim().match(/^exercises\/(ch\d+\/ex\d+_[a-z0-9_]+)\/?$/);
    if (m && exById(m[1])) {
      const a = document.createElement("a");
      a.className = "ex-chip"; a.href = "#/ex/" + m[1]; a.dataset.ex = m[1];
      c.replaceWith(a);
    }
  }
  for (const bq of $$("blockquote", art)) {
    const t = bq.textContent.trim();
    if (t.startsWith("⚠")) bq.classList.add("warn");
    else if (t.startsWith("✅")) bq.classList.add("good");
  }
  for (const pre of $$("pre", art)) enhanceCode(pre);

  // Практика и навигация.
  const idx = TOC.indexOf(ch);
  const prev = TOC[idx - 1], next = TOC[idx + 1];
  const extra = document.createElement("div");
  extra.innerHTML = `${ch.exercises.length ? `<div class="chapter-exs"><h2 class="plain-h">📝 Практика главы</h2><div class="ex-cards" id="exCards"></div></div>` : ""}
    <a class="sources-link" href="#/src/${slug}">📚 Источники: на чём основано каждое утверждение этой главы →</a>
    <div class="pager">
      ${prev ? `<a href="#/ch/${prev.slug}"><small>← Назад</small>${esc(prev.title)}</a>` : "<span></span>"}
      ${next ? `<a class="next" href="#/ch/${next.slug}"><small>Дальше →</small>${esc(next.title)}</a>` : "<span></span>"}
    </div>`;
  art.appendChild(extra);

  // Перерисовка всего, что зависит от прогресса.
  function paint() {
    const st = chStats(ch);
    const secMap = P.sections[slug] || {};
    const qMap = P.questions[slug] || {};
    for (const box of $$(".sec-done", art)) {
      const done = !!secMap[box.dataset.sec];
      box.classList.toggle("done", done);
      box.innerHTML = done
        ? `<span class="ok">✓ Раздел изучен</span><button class="btn small ghost">отменить</button>`
        : `<button class="btn primary">✓ Раздел изучен</button><span class="muted small">Отметь, когда разберёшься с материалом и примерами</span>`;
      $("button", box).onclick = async () => {
        await markSection(slug, box.dataset.sec, !done);
        paint();
        if (!done) {
          const nextH = box.nextElementSibling;
          if (nextH && nextH.tagName === "H2") toast("Отлично! Дальше: " + nextH.textContent.replace(/^[✓○]\s*/, ""));
        }
      };
    }
    for (const m of $$(".sec-mark", art)) { const d = !!secMap[m.dataset.sec]; m.textContent = d ? "✓" : ""; m.classList.toggle("on", d); }
    for (const d of qDetails) {
      const v = qMap[d.dataset.q] || "";
      d.classList.toggle("know", v === "know");
      d.classList.toggle("again", v === "again");
      $(".q-know", d).classList.toggle("on", v === "know");
      $(".q-again", d).classList.toggle("on", v === "again");
    }
    for (const a of $$(".ex-chip", art)) a.innerHTML = exStatus(a.dataset.ex) === "pass" ? "✓ Решено" : "📝 Решать";
    const cards = $("#exCards");
    if (cards) cards.innerHTML = ch.exercises.map((e) => `<a class="ex-card" href="#/ex/${e.id}">${stIcon(exStatus(e.id))}<div>${esc(e.title)}<small>${starStr(e.stars)}</small></div></a>`).join("");

    const qId = qSec ? qSec.id : "";
    $("#chProgress").innerHTML = `${ring(st.pct, 46, 5)}<div class="cp-body"><b>Прогресс главы</b>
      <div class="cp-row"><a href="#/ch/${slug}/${secs.find((s) => s.kind === "content" && !secMap[s.id])?.id || ""}">📖 Разделы ${st.secDone}/${st.secTotal}</a>
      ${st.qTotal ? `<a href="#/ch/${slug}/${qId}">❓ Вопросы ${st.qKnow}/${st.qTotal}${st.qAgain ? ` · ↻${st.qAgain}` : ""}</a>` : ""}
      ${st.exTotal ? `<a href="#/ch/${slug}/practice">📝 Упражнения ${st.exDone}/${st.exTotal}</a>` : ""}</div></div>`;

    $("#pageToc").innerHTML = `<div class="toc-head">${ring(st.pct, 36, 4)}<b>Прогресс главы</b></div>
      ${h2s.map((h) => {
        const s = sectionOf.get(h);
        const done = s.kind === "content" ? !!secMap[s.id] : s.kind === "questions" ? st.qTotal && st.qKnow >= st.qTotal : s.kind === "exercises" ? st.exTotal && st.exDone >= st.exTotal : false;
        const icon = s.kind === "content" ? (done ? "✓" : "○") : s.kind === "questions" ? "❓" : s.kind === "exercises" ? "📝" : "·";
        return `<a href="#/ch/${slug}/${encodeURIComponent(s.id)}" data-id="${esc(s.id)}" class="${done ? "done" : ""}"><span class="ti">${icon}</span>${esc(s.title)}</a>`;
      }).join("")}`;
    renderSidebar();
  }
  paint();
  const chExs = $(".chapter-exs", art);
  if (chExs) chExs.id = "practice";

  // Прокрутка: полоса чтения и подсветка текущего раздела.
  const barEl = $(".read-bar div");
  const onScroll = () => {
    const max = document.documentElement.scrollHeight - innerHeight;
    barEl.style.width = (max > 0 ? 100 * scrollY / max : 100) + "%";
    let cur = h2s[0];
    for (const h of h2s) if (h.getBoundingClientRect().top < 140) cur = h;
    $$("#pageToc a").forEach((a) => a.classList.toggle("on", cur && a.dataset.id === cur.id));
  };
  addEventListener("scroll", onScroll, { passive: true });
  cleanup = () => removeEventListener("scroll", onScroll);
  onScroll();

  if (anchor) {
    const el = document.getElementById(decodeURIComponent(anchor));
    if (el) {
      el.scrollIntoView();
      const d = el.tagName === "DETAILS" ? el : $("details", el);
      if (d) d.open = true;
      return;
    }
  }
  scrollTo(0, 0);
}

function enhanceCode(pre) {
  const code = $("code", pre);
  if (!code) return;
  const lang = (code.className.match(/language-(\w+)/) || [])[1] || "";
  const text = code.textContent;
  const wrap = document.createElement("div");
  wrap.className = "code-block";
  pre.replaceWith(wrap);
  const runnable = lang === "go" && /^package main\b/m.test(text) && /\bfunc main\(\)/.test(text);
  const isGo = lang === "go" || (!lang && /^\s*(package|func|import)\b/m.test(text));
  const head = document.createElement("div");
  head.className = "code-head";
  head.innerHTML = `<span class="lang">${esc(lang || "text")}</span>`;
  wrap.append(head, pre);
  if (isGo) { code.classList.add("language-go"); hljs.highlightElement(code); }
  else if (lang && hljs.getLanguage(lang)) hljs.highlightElement(code);
  if (!lang || lang === "text") wrap.classList.add("plain");
  if (!runnable) return;

  let editor = null;
  const getCode = () => (editor ? editor.getValue() : text);
  const out = document.createElement("div");
  out.className = "run-out"; out.hidden = true;
  wrap.appendChild(out);
  const runBtn = button("▶ Запустить", "btn small primary");
  const editBtn = button("✎ Изменить", "btn small");
  const playBtn = button("🧪 В песочницу", "btn small ghost");
  head.append(runBtn, editBtn, playBtn);
  runBtn.onclick = () => runInto(getCode(), "", out, runBtn);
  editBtn.onclick = () => {
    if (editor) { editor.setValue(text); toast("Пример восстановлен"); return; }
    pre.hidden = true;
    const box = document.createElement("div");
    wrap.insertBefore(box, out);
    editor = cm(box, { value: text, viewportMargin: Infinity, extraKeys: { "Ctrl-Enter": () => runBtn.click(), "Cmd-Enter": () => runBtn.click() } });
    editor.focus();
    editBtn.textContent = "↺ Вернуть исходный";
  };
  playBtn.onclick = () => { store.set("play", getCode()); location.hash = "#/play"; };
}

function button(label, cls) {
  const b = document.createElement("button");
  b.className = cls; b.textContent = label;
  return b;
}

async function runInto(code, stdin, out, btn) {
  out.hidden = false;
  out.innerHTML = `<span class="spinner"></span> Компиляция и запуск…`;
  if (btn) btn.disabled = true;
  try {
    const r = await post("/api/run", { code, stdin });
    let html = "";
    if (r.phase === "build") html += `<span class="err">Ошибка компиляции:\n${esc(r.stderr)}</span>`;
    else {
      html += esc(r.stdout);
      if (r.stderr) html += `<span class="err">${esc(r.stderr)}</span>`;
      if (!r.stdout && !r.stderr) html += `<span class="meta">(программа ничего не вывела)</span>`;
    }
    const status = r.timedOut ? "⏱ остановлено по таймауту 10 с" : r.phase === "build" ? "не скомпилировалось" : `код выхода ${r.exit}`;
    html += `<div class="meta">${status} · ${r.duration.toFixed(2)} с</div>`;
    out.innerHTML = html;
  } catch (e) {
    out.innerHTML = `<span class="err">${esc(e.message)}</span>`;
  } finally {
    if (btn) btn.disabled = false;
  }
}

// ================= источники главы =================
async function renderSources(slug) {
  const ch = TOC.find((c) => c.slug === slug);
  main.innerHTML = `<div class="loading">Загрузка…</div>`;
  const d = await api("/api/sources/" + slug);
  main.innerHTML = `<div class="chapter-wrap"><div class="article-col">
    <p><a href="#/ch/${slug}">← ${esc(ch ? ch.title : "К главе")}</a></p>
    <div class="hint">Реестр независимой проверки: каждое проверяемое утверждение главы и его подкрепление —
    ссылка на первоисточник (спецификация, release notes, документация пакета, исходники Go) или реальный запуск.
    ✓ — подтверждено, ✎ — исправлено при проверке, ✗ — удалено.</div>
    <article class="article md sources" id="article"></article></div></div>`;
  const art = $("#article");
  art.innerHTML = marked.parse(d.markdown, { gfm: true });
  for (const a of $$("a[href]", art)) {
    if (/^https?:/.test(a.getAttribute("href"))) { a.target = "_blank"; a.rel = "noopener"; }
  }
  scrollTo(0, 0);
}

// ================= упражнение =================
async function renderExercise(id) {
  main.innerHTML = `<div class="loading">Загрузка упражнения…</div>`;
  const data = await api("/api/exercise/" + id);
  const meta = exById(id) || { title: id, stars: 0 };
  const ch = chapterByKey(id.split("/")[0]);
  visit("", "#/ex/" + id, meta.title);
  const i = EX.findIndex((e) => e.id === id);
  const prev = EX[i - 1], next = EX[i + 1];
  const badgeHTML = (st) => st === "pass" ? "✓ решено" : st === "fail" ? "не решено" : "не начато";

  main.innerHTML = `<div class="ide">
    <div class="ide-head">
      <div><div class="crumbs"><a href="#/ch/${ch?.slug}">${esc(ch?.title || "")}</a></div>
      <h2>${esc(meta.title)} <span class="stars">${starStr(meta.stars)}</span></h2></div>
      <span class="badge ${exStatus(id)}" id="badge">${badgeHTML(exStatus(id))}</span>
      <span class="spacer"></span>
      ${prev ? `<a class="btn small ghost" href="#/ex/${prev.id}" title="${esc(prev.title)}">← Пред.</a>` : ""}
      ${next ? `<a class="btn small ghost" href="#/ex/${next.id}" title="${esc(next.title)}">След. →</a>` : ""}
    </div>
    <div class="ide-body">
      <section class="left">
        <div class="tabs"><button class="tab on" data-p="task">📋 Условие</button><button class="tab" data-p="res">🧪 Результат</button></div>
        <div class="pane" id="paneTask"><div class="task" id="task"></div>
          <div class="hint">Пиши код в редакторе справа. <kbd>Ctrl</kbd>+<kbd>Enter</kbd> — проверить, <kbd>Ctrl</kbd>+<kbd>S</kbd> — сохранить.
          ${CFG.mode === "server" ? "Код сохраняется в твоём аккаунте автоматически." : `Файлы сохраняются в <code>exercises/${esc(id)}/</code> — можно решать и в своём редакторе, а проверять здесь.`}</div></div>
        <div class="pane" id="paneRes" hidden><div class="empty">Нажми «Проверить», чтобы прогнать тесты.</div></div>
      </section>
      <section class="right">
        <div class="tabs" id="fileTabs"></div>
        <div class="toolbar">
          <button class="btn primary" id="checkBtn">▶ Проверить <kbd>Ctrl+Enter</kbd></button>
          <button class="btn small" id="fmtBtn" title="go fmt">Формат</button>
          <button class="btn small ghost" id="resetBtn">↺ Сбросить</button>
          <button class="btn small ghost" id="solBtn">💡 Решение</button>
          <span class="save-state" id="saveState">сохранено</span>
        </div>
        <div class="editor" id="editor"></div>
      </section>
    </div></div>`;

  $("#task").textContent = data.task || "Условие — в комментарии в начале файла.";
  for (const t of $$(".left .tab")) t.onclick = () => leftTab(t.dataset.p);
  function leftTab(p) {
    $$(".left .tab").forEach((x) => x.classList.toggle("on", x.dataset.p === p));
    $("#paneTask").hidden = p !== "task";
    $("#paneRes").hidden = p !== "res";
  }

  const files = data.files.map((f) => ({ ...f, kind: f.readOnly ? "test" : "code" }));
  const editor = cm($("#editor"), { value: "" });
  for (const f of files) f.doc = CodeMirror.Doc(f.content, "go");
  let current = null, dirty = false, saveTimer = null;

  function renderTabs() {
    $("#fileTabs").innerHTML = files.map((f, k) => {
      const label = f.kind === "test" ? "🧪 " + f.name : f.kind === "sol" ? "💡 " + f.name : f.name;
      return `<button class="tab ${f === current ? "on" : ""} ${f.kind !== "code" ? "ro" : ""} ${f.kind === "sol" ? "sol" : ""}" data-k="${k}">${esc(label)}</button>`;
    }).join("");
    $$("#fileTabs .tab").forEach((b) => (b.onclick = () => openFile(files[+b.dataset.k])));
  }
  function openFile(f, line) {
    current = f;
    editor.swapDoc(f.doc);
    editor.setOption("readOnly", f.kind !== "code");
    editor.getWrapperElement().classList.toggle("CodeMirror-readonly", f.kind !== "code");
    renderTabs();
    if (line) {
      editor.setCursor({ line: line - 1, ch: 0 });
      editor.scrollIntoView({ line: line - 1, ch: 0 }, 120);
      editor.addLineClass(line - 1, "background", "cm-errline");
      setTimeout(() => f.doc.removeLineClass(line - 1, "background", "cm-errline"), 2500);
    }
    editor.focus();
  }
  openFile(files[0]);

  const codeFiles = () => files.filter((f) => f.kind === "code");
  const state = (s) => ($("#saveState").textContent = s);
  async function save() {
    clearTimeout(saveTimer);
    if (!dirty) return;
    dirty = false;
    state("сохранение…");
    try {
      await api("/api/exercise/" + id, { method: "PUT", body: JSON.stringify({ files: codeFiles().map((f) => ({ name: f.name, content: f.doc.getValue() })) }) });
      state("сохранено ✓");
    } catch (e) { dirty = true; state("ошибка сохранения: " + e.message); }
  }
  editor.on("change", () => {
    if (current.kind !== "code") return;
    dirty = true; state("изменено…");
    clearTimeout(saveTimer);
    saveTimer = setTimeout(save, 800);
  });

  async function check() {
    const btn = $("#checkBtn");
    btn.disabled = true;
    await save();
    leftTab("res");
    $("#paneRes").innerHTML = `<div class="empty"><span class="spinner"></span> Компиляция и тесты…</div>`;
    try {
      const r = await post(`/api/exercise/${id}/check`);
      renderResult(r);
      if (r.passed || exStatus(id) !== "pass") P.exercises[id] = r.passed ? "pass" : "fail";
      renderProgress(); renderSidebar();
      const badge = $("#badge");
      badge.className = "badge " + exStatus(id);
      badge.textContent = badgeHTML(exStatus(id));
      if (r.passed) toast("🎉 Все тесты пройдены!");
    } catch (e) {
      $("#paneRes").innerHTML = `<div class="build-err">${esc(e.message)}</div>`;
    } finally { btn.disabled = false; }
  }

  function linkify(text) {
    return esc(text).replace(/((?:[\w.-]+[\/\\])*[\w.-]+\.go):(\d+)(?::\d+)?/g, (m, file, line) => {
      const base = file.split(/[\/\\]/).pop();
      const f = files.find((x) => x.name === file || x.name.endsWith("/" + base) || x.name === base);
      return f ? `<span class="loc" data-f="${esc(f.name)}" data-l="${line}">${m}</span>` : m;
    });
  }

  function renderResult(r) {
    const tests = r.tests || [];
    const failed = tests.filter((t) => t.status === "fail");
    let html = "";
    if (r.passed) {
      html += `<div class="result-banner pass">🎉 Решено! Все тесты пройдены<span class="grow"></span>
        ${next ? `<a class="btn small primary" href="#/ex/${next.id}">Следующее →</a>` : ""}</div>
        <div class="hint">Сравни своё решение с эталонным (💡 Решение) — там комментарии, почему сделано именно так.</div><br>`;
    } else {
      const top = tests.filter((t) => !t.name.includes("/"));
      const leafs = tests.filter((t) => !tests.some((o) => o.name.startsWith(t.name + "/")));
      const leafFail = leafs.filter((t) => t.status === "fail").length;
      const reason = !tests.length && r.build ? "Код не компилируется"
        : `Не прошло проверок: ${leafFail} из ${leafs.length} (тестов: ${top.filter((t) => t.status === "fail").length} из ${top.length})`;
      html += `<div class="result-banner fail">✗ ${reason}<span class="grow"></span><small>${r.duration.toFixed(1)} с</small></div>`;
    }
    if (r.build && !r.passed) html += `<div class="build-err">${linkify(r.build)}</div>`;
    for (const t of [...failed, ...tests.filter((t) => t.status !== "fail")]) {
      const out = t.output.split("\n").filter((l) => !/^\s*--- (PASS|FAIL|SKIP)/.test(l)).join("\n").trim();
      html += `<details class="test ${t.name.includes("/") ? "sub" : ""}" ${t.status === "fail" && out ? "open" : ""}>
        <summary>${stIcon(t.status === "skip" ? "" : t.status)}<span>${esc(t.name)}</span><span class="t">${t.elapsed.toFixed(2)} с</span></summary>
        ${out ? `<pre>${linkify(out)}</pre>` : ""}</details>`;
    }
    if (!tests.length && !r.build) html += `<div class="empty">Нет результатов</div>`;
    $("#paneRes").innerHTML = html;
    $$("#paneRes .loc").forEach((el) => (el.onclick = () => {
      const f = files.find((x) => x.name === el.dataset.f);
      if (f) openFile(f, +el.dataset.l);
    }));
  }

  $("#checkBtn").onclick = check;
  $("#fmtBtn").onclick = async () => {
    if (current.kind !== "code") return;
    const r = await post("/api/fmt", { code: current.doc.getValue() });
    if (r.error) toast("Не отформатировать: " + r.error, 4000);
    else if (r.code !== current.doc.getValue()) {
      const c = editor.getCursor();
      current.doc.setValue(r.code); editor.setCursor(c);
      toast("Отформатировано");
    }
  };
  $("#resetBtn").onclick = async () => {
    if (!(await confirmModal("Сбросить упражнение?", "Твой код в этом упражнении будет заменён исходной заготовкой. Это нельзя отменить. Отметка «решено» сохранится.", "Сбросить"))) return;
    dirty = false;
    await post(`/api/exercise/${id}/reset`);
    toast("Заготовка восстановлена");
    renderExercise(id);
  };
  $("#solBtn").onclick = async () => {
    const sol = files.find((f) => f.kind === "sol");
    if (sol) { openFile(sol); return; }
    if (exStatus(id) !== "pass" && !(await confirmModal("Показать решение?", "Лучше сначала честно попробовать: посмотри тесты и подсказки в условии. Решение откроется во вкладке только для чтения.", "Показать"))) return;
    const sols = await api("/api/solution/" + id);
    for (const s of sols) files.push({ name: s.name, content: s.content, kind: "sol", doc: CodeMirror.Doc(s.content, "go") });
    openFile(files.find((f) => f.kind === "sol"));
  };

  const keys = (e) => {
    if ((e.ctrlKey || e.metaKey) && e.key === "Enter") { e.preventDefault(); check(); }
    if ((e.ctrlKey || e.metaKey) && (e.key === "s" || e.key === "ы")) { e.preventDefault(); dirty = true; save(); }
  };
  addEventListener("keydown", keys);
  cleanup = () => { removeEventListener("keydown", keys); save(); };
}

// ================= песочница =================
const PLAY_DEFAULT = `package main

import "fmt"

func main() {
	// Песочница: пиши что угодно и жми Ctrl+Enter
	nums := []int{3, 1, 4, 1, 5, 9, 2, 6}
	sum := 0
	for _, n := range nums {
		sum += n
	}
	fmt.Printf("сумма %v = %d\\n", nums, sum)
}
`;

function renderPlay() {
  main.innerHTML = `<div class="ide">
    <div class="ide-head"><div><div class="crumbs">Свободные эксперименты · код хранится в этом браузере</div><h2>🧪 Песочница</h2></div>
      <span class="spacer"></span>
      <button class="btn primary" id="runBtn">▶ Запустить <kbd>Ctrl+Enter</kbd></button>
      <button class="btn small" id="fmtBtn">Формат</button>
      <button class="btn small ghost" id="clearBtn">↺ Шаблон</button></div>
    <div class="right" style="flex:1;min-height:0">
      <div class="editor" id="editor"></div>
      <div class="play-bottom">
        <div class="stdin"><label>stdin (ввод программы)</label><textarea id="stdin" spellcheck="false" placeholder="Данные для os.Stdin / bufio.Scanner"></textarea></div>
        <div class="out"><label>Вывод</label><div class="run-out" id="out"><span class="meta">Нажми «Запустить»</span></div></div>
      </div>
    </div></div>`;
  const editor = cm($("#editor"), { value: store.get("play", PLAY_DEFAULT) });
  $("#stdin").value = store.get("playStdin", "");
  editor.on("change", () => store.set("play", editor.getValue()));
  $("#stdin").oninput = () => store.set("playStdin", $("#stdin").value);
  const run = () => runInto(editor.getValue(), $("#stdin").value, $("#out"), $("#runBtn"));
  $("#runBtn").onclick = run;
  $("#fmtBtn").onclick = async () => {
    const r = await post("/api/fmt", { code: editor.getValue() });
    if (r.error) toast("Не отформатировать: " + r.error, 4000); else editor.setValue(r.code);
  };
  $("#clearBtn").onclick = () => editor.setValue(PLAY_DEFAULT);
  const keys = (e) => { if ((e.ctrlKey || e.metaKey) && e.key === "Enter") { e.preventDefault(); run(); } };
  addEventListener("keydown", keys);
  cleanup = () => removeEventListener("keydown", keys);
  editor.focus();
}

// ================= роутер =================
async function route() {
  if (cleanup) { try { cleanup(); } catch {} cleanup = null; }
  if (document.body.classList.contains("auth-mode")) return;
  document.body.classList.remove("menu-open");
  const parts = currentRoute().split("/");
  renderSidebar();
  try {
    if (parts[0] === "ch" && parts[1]) await renderChapter(parts[1], parts.slice(2).join("/"));
    else if (parts[0] === "ex" && parts[2]) await renderExercise(parts[1] + "/" + parts[2]);
    else if (parts[0] === "src" && parts[1]) await renderSources(parts[1]);
    else if (parts[0] === "play") renderPlay();
    else if (parts[0] === "friends" && CFG.mode === "server") await renderFriends();
    else { renderHome(); scrollTo(0, 0); }
  } catch (e) {
    if (e instanceof AuthError) return;
    main.innerHTML = `<div class="home"><div class="build-err">Ошибка: ${esc(e.message)}</div>
      ${CFG.mode === "local" ? `<p>Убедись, что сервер курса запущен: <code>go run ./cmd/web</code></p>` : ""}</div>`;
  }
  renderSidebar();
}

// Якоря внутри главы: скроллим без перерисовки.
addEventListener("click", (e) => {
  const a = e.target.closest("a[href^='#/ch/']");
  if (!a) return;
  const [, , slug, ...rest] = a.getAttribute("href").split("/");
  const cur = currentRoute().split("/");
  if (cur[0] === "ch" && cur[1] === slug && rest.length && rest.join("/")) {
    e.preventDefault();
    const el = document.getElementById(decodeURIComponent(rest.join("/")));
    if (el) {
      history.replaceState(null, "", a.getAttribute("href"));
      el.scrollIntoView({ behavior: "smooth" });
      const d = el.tagName === "DETAILS" ? el : $("details", el);
      if (d) d.open = true;
    }
  }
});

$("#menuBtn").onclick = () => document.body.classList.toggle("menu-open");
$("#logoutBtn").onclick = async () => {
  await post("/api/logout").catch(() => {});
  CFG.user = null;
  location.hash = "#/";
  showLogin();
};
$("#scanBtn").onclick = async () => {
  const b = $("#scanBtn");
  b.disabled = true; b.innerHTML = `<span class="spinner"></span> Проверяю…`;
  try {
    setProgress(await post("/api/scan"));
    renderSidebar();
    if (!currentRoute()) renderHome();
    toast("Прогресс упражнений обновлён");
  } catch (e) { toast("Ошибка: " + e.message, 5000); }
  finally { b.disabled = false; b.textContent = "↻ Проверить всё"; }
};

async function start() {
  renderTopbar();
  try { await loadTOC(); }
  catch (e) {
    if (!(e instanceof AuthError)) main.innerHTML = `<div class="home"><div class="build-err">Не удалось загрузить курс: ${esc(e.message)}</div></div>`;
    return;
  }
  route();
}

addEventListener("hashchange", route);
(async () => {
  try { CFG = await api("/api/config"); }
  catch (e) { main.innerHTML = `<div class="home"><div class="build-err">Сервер курса недоступен: ${esc(e.message)}</div></div>`; return; }
  if (CFG.mode === "server" && !CFG.user) { renderTopbar(); showLogin(); return; }
  start();
})();
