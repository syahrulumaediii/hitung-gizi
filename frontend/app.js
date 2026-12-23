const API_BASE = "/api/v1";
const STORAGE = {
  token: "hg_token",
  user: "hg_user",
  favorites: "hg_favorites",
  recent: "hg_recent",
  theme: "hg_theme",
};

const state = {
  calculators: [],
  activeCategory: "",
  searchQuery: "",
  currentCalc: null,
  formValues: {},
  lastResult: null,
  authMode: "login",
  token: localStorage.getItem(STORAGE.token) || "",
  user: JSON.parse(localStorage.getItem(STORAGE.user) || "null"),
  favorites: JSON.parse(localStorage.getItem(STORAGE.favorites) || "[]"),
  recent: JSON.parse(localStorage.getItem(STORAGE.recent) || "[]"),
};

const el = (id) => document.getElementById(id);

function showToast(msg) {
  const t = el("toast");
  t.textContent = msg;
  t.classList.remove("hidden");
  clearTimeout(showToast._timer);
  showToast._timer = setTimeout(() => t.classList.add("hidden"), 2400);
}

function saveStorage(key, value) {
  localStorage.setItem(key, typeof value === "string" ? value : JSON.stringify(value));
}

async function apiFetch(path, options = {}) {
  const headers = { "Content-Type": "application/json", ...(options.headers || {}) };
  if (state.token) headers.Authorization = `Bearer ${state.token}`;
  const res = await fetch(`${API_BASE}${path}`, { ...options, headers });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const err = new Error(data.error || `Request gagal (${res.status})`);
    err.status = res.status;
    throw err;
  }
  return data;
}

// --- Theme ---
function initTheme() {
  const saved = localStorage.getItem(STORAGE.theme);
  if (saved === "dark") document.body.classList.add("dark");
  updateThemeIcon();
  el("themeToggle").addEventListener("click", () => {
    document.body.classList.toggle("dark");
    saveStorage(STORAGE.theme, document.body.classList.contains("dark") ? "dark" : "light");
    updateThemeIcon();
  });
}
function updateThemeIcon() {
  el("themeToggle").textContent = document.body.classList.contains("dark") ? "☀️" : "🌙";
}

// --- Auth ---
function renderAuthArea() {
  const area = el("authArea");
  if (state.user && state.token) {
    const adminBtn = state.user.role === "admin"
      ? `<button class="btn btn-outline btn-sm" id="openAdminBtn">Admin</button>`
      : "";
    area.innerHTML = `
      ${adminBtn}
      <span class="user-pill">${escapeHtml(state.user.full_name)} · ${escapeHtml(state.user.role)}</span>
      <button class="btn btn-outline btn-sm" id="logoutBtn">Keluar</button>
    `;
    if (state.user.role === "admin") {
      el("openAdminBtn").addEventListener("click", () => { location.hash = "#/admin"; });
    }
    el("logoutBtn").addEventListener("click", () => {
      state.token = "";
      state.user = null;
      localStorage.removeItem(STORAGE.token);
      localStorage.removeItem(STORAGE.user);
      renderAuthArea();
      updateGuestNotice();
      if (location.hash === "#/admin") location.hash = "#/";
      showToast("Berhasil keluar");
    });
  } else {
    area.innerHTML = `
      <button class="btn btn-outline btn-sm" id="openLoginBtn">Masuk</button>
      <button class="btn btn-primary btn-sm" id="openRegisterBtn">Daftar</button>
    `;
    el("openLoginBtn").addEventListener("click", () => openAuthModal("login"));
    el("openRegisterBtn").addEventListener("click", () => openAuthModal("register"));
  }
}

function openAuthModal(mode = "login") {
  state.authMode = mode;
  el("authError").classList.add("hidden");
  el("authForm").reset();
  const isReg = mode === "register";
  el("authModalTitle").textContent = isReg ? "Daftar Akun Gratis" : "Masuk";
  el("fullNameGroup").classList.toggle("hidden", !isReg);
  el("authFullName").required = isReg;
  el("authSubmitBtn").textContent = isReg ? "Daftar" : "Masuk";
  el("authSwitchText").textContent = isReg ? "Sudah punya akun?" : "Belum punya akun?";
  el("authSwitchBtn").textContent = isReg ? "Masuk" : "Daftar";
  el("authModal").classList.remove("hidden");
}

function closeAuthModal() {
  el("authModal").classList.add("hidden");
}

async function handleAuthSubmit(e) {
  e.preventDefault();
  const errBox = el("authError");
  errBox.classList.add("hidden");
  const email = el("authEmail").value.trim();
  const password = el("authPassword").value;
  const fullName = el("authFullName").value.trim();

  try {
    const endpoint = state.authMode === "register" ? "/auth/register" : "/auth/login";
    const body = state.authMode === "register" ? { email, password, full_name: fullName } : { email, password };
    const data = await apiFetch(endpoint, { method: "POST", body: JSON.stringify(body) });
    state.token = data.token;
    state.user = data.user;
    saveStorage(STORAGE.token, data.token);
    saveStorage(STORAGE.user, data.user);
    closeAuthModal();
    renderAuthArea();
    updateGuestNotice();
    showToast(state.authMode === "register" ? "Akun berhasil dibuat!" : "Berhasil masuk!");
  } catch (err) {
    errBox.textContent = err.message;
    errBox.classList.remove("hidden");
  }
}

// --- Catalog ---
async function loadCatalog() {
  try {
    const data = await apiFetch("/calculators");
    state.calculators = data.items || [];
    renderRecent();
    renderCatalog();
  } catch (err) {
    el("catalogGrid").innerHTML = "";
    el("catalogEmpty").classList.remove("hidden");
    el("catalogEmpty").innerHTML = `<p>Gagal memuat katalog: ${escapeHtml(err.message)}</p>`;
  }
}

function toggleFavorite(slug) {
  const idx = state.favorites.indexOf(slug);
  if (idx >= 0) state.favorites.splice(idx, 1);
  else state.favorites.push(slug);
  saveStorage(STORAGE.favorites, state.favorites);
  renderCatalog();
  updateDetailFavBtn();
}

function pushRecent(slug) {
  state.recent = [slug, ...state.recent.filter((s) => s !== slug)].slice(0, 6);
  saveStorage(STORAGE.recent, state.recent);
  renderRecent();
}

function buildCalcCard(c, idx, fallbackIcon = "📋") {
  const isFav = state.favorites.includes(c.slug);
  const colorClass = idx % 2 === 0 ? "icon-green" : "icon-purple";
  const icon = SLUG_ICONS[c.slug] || fallbackIcon;
  const card = document.createElement("article");
  card.className = "calc-card";
  card.title = c.short_desc || c.name;
  card.innerHTML = `
    <button type="button" class="star-btn ${isFav ? "active" : ""}" title="Favorit">${isFav ? "★" : "☆"}</button>
    <span class="card-icon ${colorClass}">${icon}</span>
    <h3>${escapeHtml(c.name)}</h3>
  `;
  card.querySelector(".star-btn").addEventListener("click", (e) => {
    e.stopPropagation();
    toggleFavorite(c.slug);
    renderRecent();
  });
  card.addEventListener("click", () => {
    location.hash = `#/${c.slug}`;
  });
  return card;
}

function renderRecent() {
  const sec = el("recentSection");
  const list = el("recentList");
  const items = state.recent
    .map((slug) => state.calculators.find((c) => c.slug === slug))
    .filter(Boolean);
  if (!items.length) {
    sec.classList.add("hidden");
    return;
  }
  sec.classList.remove("hidden");
  list.innerHTML = "";
  items.forEach((c, idx) => {
    const catMeta = CATEGORY_META.find((m) => m.key === c.category);
    list.appendChild(buildCalcCard(c, idx, catMeta?.icon || "📋"));
  });
}

const CATEGORY_META = [
  { key: "antropometri", title: "STATUS GIZI & ANTROPOMETRI", icon: "📏" },
  { key: "kebutuhan", title: "KEBUTUHAN GIZI", icon: "🔥" },
  { key: "skrining", title: "SKRINING & ASESMEN GIZI", icon: "📋" },
  { key: "klinis", title: "KLINIS & DUKUNGAN GIZI", icon: "🩺" },
  { key: "asupan", title: "ASUPAN & BAHAN MAKANAN", icon: "📊" },
  { key: "menu", title: "MENU & MEAL PLAN", icon: "🍽️" },
];

const SLUG_ICONS = {
  "sg-balita": "👶",
  "sg-anak-remaja": "🧑‍🤝‍🧑",
  "usia-tinggi-bbi-anak": "📊",
  "sg-dewasa": "👤",
  "sg-ibu-hamil": "🤰",
  "lila-persen-lemak": "📏",
  "perubahan-bb": "📉",
  "estimasi-tb": "↕️",
  "estimasi-bb": "⚖️",
  "koreksi-edema-asites": "💧",
  "koreksi-amputasi": "🩹",
  "keb-dewasa": "👤",
  "keb-balita": "🍼",
  "keb-anak-remaja": "👧",
  "keb-bumil-busui": "🤰",
  "keb-cairan": "🥛",
  "egfr-kreatinin": "🫘",
  "kalkulator-enteral": "🧪",
  "kalkulator-parenteral": "💉",
  "persen-asupan": "📊",
  "porsi-penukar-dbmp": "🥗",
  "nilai-gizi-bahan": "🍎",
  "meal-plan-otomatis": "🍽️",
  "resep-enteral-blender": "🥤",
};

function renderCatalog() {
  const q = state.searchQuery.toLowerCase();
  const filtered = state.calculators.filter((c) => {
    const matchCat =
      !state.activeCategory ||
      (state.activeCategory === "__fav__"
        ? state.favorites.includes(c.slug)
        : c.category === state.activeCategory);
    const matchQ =
      !q ||
      c.name.toLowerCase().includes(q) ||
      c.slug.toLowerCase().includes(q) ||
      (c.short_desc || "").toLowerCase().includes(q);
    return matchCat && matchQ;
  });

  const container = el("catalogGrid");
  const empty = el("catalogEmpty");
  container.className = "";
  container.innerHTML = "";

  if (!filtered.length) {
    empty.classList.remove("hidden");
    return;
  }
  empty.classList.add("hidden");

  CATEGORY_META.forEach((cat) => {
    const groupItems = filtered.filter((c) => c.category === cat.key);
    if (!groupItems.length) return;

    const section = document.createElement("div");
    section.className = "catalog-section";

    const heading = document.createElement("h2");
    heading.className = "catalog-section-title";
    heading.textContent = cat.title;
    section.appendChild(heading);

    const grid = document.createElement("div");
    grid.className = "calc-grid";

    groupItems.forEach((c, idx) => {
      grid.appendChild(buildCalcCard(c, idx, cat.icon || "📋"));
    });

    section.appendChild(grid);
    container.appendChild(section);
  });
}

// --- Detail & Dynamic Form ---
async function openCalculator(slug) {
  el("catalogView").classList.add("hidden");
  el("detailView").classList.remove("hidden");
  el("resultCard").classList.add("hidden");
  el("formError").classList.add("hidden");
  state.lastResult = null;

  try {
    const calc = await apiFetch(`/calculators/${encodeURIComponent(slug)}`);
    state.currentCalc = calc;
    pushRecent(calc.slug);

    const catMeta = CATEGORY_META.find((m) => m.key === calc.category);
    const iconEl = el("detailIcon");
    if (iconEl) {
      iconEl.textContent = SLUG_ICONS[calc.slug] || catMeta?.icon || "📋";
    }
    el("detailTitle").textContent = calc.name;
    el("detailDesc").textContent = calc.short_desc || "";
    updateDetailFavBtn();
    updateGuestNotice();
    renderDynamicForm(calc.fields || []);
    renderReferences(calc.references || []);
  } catch (err) {
    el("detailTitle").textContent = "Kalkulator tidak ditemukan";
    el("detailDesc").textContent = err.message;
    el("dynamicForm").innerHTML = "";
  }
}

function updateDetailFavBtn() {
  if (!state.currentCalc) return;
  const isFav = state.favorites.includes(state.currentCalc.slug);
  const btn = el("detailFavBtn");
  btn.textContent = isFav ? "★" : "☆";
  btn.classList.toggle("active", isFav);
}

function updateGuestNotice() {
  const loggedIn = Boolean(state.token && state.user);
  el("guestNotice").classList.toggle("hidden", loggedIn);
}

function updateFieldVisibility(fields) {
  fields.forEach((f) => {
    const elWrap = document.querySelector(`[data-field-name="${f.name}"]`);
    if (!elWrap || !f.show_if) return;
    const rules = Array.isArray(f.show_if) ? f.show_if : [f.show_if];
    const visible = rules.some((rule) =>
      Object.entries(rule).every(([k, v]) => String(state.formValues[k]) === String(v))
    );
    elWrap.classList.toggle("hidden", !visible);
    elWrap.querySelectorAll("input, select").forEach((inp) => {
      if (f.required) inp.required = visible;
    });
  });
}

function renderDynamicForm(fields) {
  const form = el("dynamicForm");
  form.innerHTML = "";
  state.formValues = {};

  fields.forEach((f, idx) => {
    const defaultVal = f.default !== undefined ? f.default : "";
    state.formValues[f.name] = defaultVal;

    const isCompact = (field) => field && (field.type === "number" || field.type === "date") && !field.info;
    const prevCompact = isCompact(fields[idx - 1]);
    const nextCompact = isCompact(fields[idx + 1]);
    const canPair = isCompact(f) && (prevCompact || nextCompact);

    const wrap = document.createElement("div");
    wrap.className = "field" + (canPair ? "" : " full");
    wrap.dataset.fieldName = f.name;

    const label = document.createElement("label");
    label.innerHTML = `<span>${escapeHtml(f.label)}${f.required ? " *" : ""}</span>` +
      (f.unit ? `<span class="label-unit">${escapeHtml(f.unit)}</span>` : "");
    wrap.appendChild(label);

    if (f.type === "checkbox_group") {
      state.formValues[f.name] = Array.isArray(defaultVal) ? [...defaultVal] : [];
      const cg = document.createElement("div");
      cg.className = "checkbox-grid";
      (f.options || []).forEach((opt) => {
        const item = document.createElement("label");
        item.className = "checkbox-card";
        const cb = document.createElement("input");
        cb.type = "checkbox";
        cb.value = opt.value;
        cb.checked = state.formValues[f.name].includes(opt.value);
        if (cb.checked) item.classList.add("active");
        cb.addEventListener("change", () => {
          const arr = state.formValues[f.name];
          if (cb.checked) {
            if (!arr.includes(opt.value)) arr.push(opt.value);
          } else {
            const pos = arr.indexOf(opt.value);
            if (pos >= 0) arr.splice(pos, 1);
          }
          item.classList.toggle("active", cb.checked);
        });
        const span = document.createElement("span");
        span.textContent = opt.label;
        item.appendChild(cb);
        item.appendChild(span);
        cg.appendChild(item);
      });
      wrap.appendChild(cg);
    } else if (f.type === "segmented" || f.type === "radio_cards") {
      const seg = document.createElement("div");
      seg.className = f.type === "radio_cards" ? "radio-cards" : "segmented";
      (f.options || []).forEach((opt) => {
        const b = document.createElement("button");
        b.type = "button";
        const cls = f.type === "radio_cards" ? "radio-card-btn" : "seg-btn";
        b.className = cls + (String(opt.value) === String(defaultVal) ? " active" : "");
        b.textContent = opt.label;
        b.addEventListener("click", () => {
          state.formValues[f.name] = opt.value;
          seg.querySelectorAll(`.${cls}`).forEach((x) => x.classList.remove("active"));
          b.classList.add("active");
          updateFieldVisibility(fields);
        });
        seg.appendChild(b);
      });
      wrap.appendChild(seg);
    } else if (f.type === "select") {
      const sel = document.createElement("select");
      const groups = new Map();
      (f.options || []).forEach((opt) => {
        const o = document.createElement("option");
        o.value = opt.value;
        o.textContent = opt.label;
        if (String(opt.value) === String(defaultVal)) o.selected = true;
        if (opt.group) {
          if (!groups.has(opt.group)) {
            const og = document.createElement("optgroup");
            og.label = opt.group;
            groups.set(opt.group, og);
            sel.appendChild(og);
          }
          groups.get(opt.group).appendChild(o);
        } else {
          sel.appendChild(o);
        }
      });
      sel.addEventListener("change", () => {
        const raw = sel.value;
        const asNum = Number(raw);
        state.formValues[f.name] = raw !== "" && !Number.isNaN(asNum) && f.options.some((x) => typeof x.value === "number")
          ? asNum
          : raw;
        updateFieldVisibility(fields);
      });
      wrap.appendChild(sel);
    } else if (f.type === "date") {
      const inp = document.createElement("input");
      inp.type = "date";
      inp.value = defaultVal;
      inp.required = Boolean(f.required);
      inp.addEventListener("input", () => { state.formValues[f.name] = inp.value; });
      wrap.appendChild(inp);
    } else if (f.type === "text") {
      const inp = document.createElement("input");
      inp.type = "text";
      inp.value = defaultVal;
      inp.required = Boolean(f.required);
      inp.placeholder = f.placeholder || "";
      inp.autocomplete = "off";
      if (f.name === "food_query") {
        const listId = "tkpi-datalist";
        inp.setAttribute("list", listId);
        const dl = document.createElement("datalist");
        dl.id = listId;
        wrap.appendChild(dl);
        let timer;
        inp.addEventListener("input", () => {
          state.formValues[f.name] = inp.value;
          clearTimeout(timer);
          timer = setTimeout(async () => {
            try {
              const res = await apiFetch(`/foods?q=${encodeURIComponent(inp.value.trim())}`);
              dl.innerHTML = "";
              (res.items || []).forEach((it) => {
                const opt = document.createElement("option");
                opt.value = it.kode;
                opt.label = `${it.nama_bahan} (${it.energi ?? 0} kkal/100g)`;
                dl.appendChild(opt);
              });
            } catch { /* ignore autocomplete errors */ }
          }, 200);
        });
      } else {
        inp.addEventListener("input", () => { state.formValues[f.name] = inp.value; });
      }
      wrap.appendChild(inp);
    } else {
      const inp = document.createElement("input");
      inp.type = "number";
      if (f.min !== undefined) inp.min = f.min;
      if (f.max !== undefined) inp.max = f.max;
      if (f.step !== undefined) inp.step = f.step;
      inp.value = defaultVal;
      inp.required = Boolean(f.required);
      inp.placeholder = f.placeholder || "";
      inp.addEventListener("input", () => {
        state.formValues[f.name] = inp.value === "" ? "" : Number(inp.value);
      });
      wrap.appendChild(inp);
    }

    if (f.hint) {
      const hintEl = document.createElement("div");
      hintEl.className = "field-hint";
      hintEl.textContent = f.hint;
      wrap.appendChild(hintEl);
    }

    if (f.info || f.info_columns) {
      const infoDet = document.createElement("details");
      infoDet.className = "field-info";
      const infoTitle = f.info_label || "Keterangan";
      let bodyHtml = "";
      if (Array.isArray(f.info_columns) && f.info_columns.length) {
        const cols = f.info_columns.map((col) => {
          const lis = (col.items || []).map((it) => `<li>${escapeHtml(it)}</li>`).join("");
          return `<div class="info-col-card"><div class="info-col-title">${escapeHtml(col.title || "")}</div><ul>${lis}</ul></div>`;
        }).join("");
        bodyHtml += `<div class="info-cols-grid">${cols}</div>`;
      }
      if (f.info) {
        bodyHtml += `<p>${escapeHtml(f.info)}</p>`;
      }
      if (f.info_footer) {
        bodyHtml += `<div class="info-footer">${escapeHtml(f.info_footer)}</div>`;
      }
      infoDet.innerHTML = `<summary>ⓘ ${escapeHtml(infoTitle)}</summary>${bodyHtml}`;
      wrap.appendChild(infoDet);
    }

    form.appendChild(wrap);
  });

  updateFieldVisibility(fields);
}

function renderReferences(refs) {
  const list = el("referencesList");
  list.innerHTML = "";
  if (!refs.length) {
    list.innerHTML = "<li>Belum ada referensi tercantum.</li>";
    return;
  }
  refs.forEach((r) => {
    const li = document.createElement("li");
    if (typeof r === "string") {
      li.textContent = r;
    } else {
      li.innerHTML = `<strong>${escapeHtml(r.title || "")}</strong>${r.note ? ` — ${escapeHtml(r.note)}` : ""}`;
    }
    list.appendChild(li);
  });
}

async function handleCalculate(e) {
  e.preventDefault();
  if (!state.currentCalc) return;
  if (!state.token || !state.user) {
    openAuthModal("login");
    return;
  }

  const errBox = el("formError");
  errBox.classList.add("hidden");
  const btn = el("submitCalcBtn");
  btn.disabled = true;
  btn.textContent = "Menghitung...";

  try {
    const payload = { inputs: { ...state.formValues } };
    const res = await apiFetch(`/calculators/${encodeURIComponent(state.currentCalc.slug)}/calculate`, {
      method: "POST",
      body: JSON.stringify(payload),
    });
    state.lastResult = res;
    renderResult(res);
  } catch (err) {
    if (err.status === 401) {
      openAuthModal("login");
    } else {
      errBox.textContent = err.message;
      errBox.classList.remove("hidden");
    }
  } finally {
    btn.disabled = false;
    btn.textContent = "Hitung";
  }
}

function renderResult(res) {
  const card = el("resultCard");
  card.classList.remove("hidden");
  card.classList.toggle("result-card-rich", Boolean(res.hero_value));

  const headline = el("resultHeadline");
  if (res.hero_value) {
    headline.className = "result-hero-row";
    headline.innerHTML = `
      <div>
        <div class="hero-res-label">${escapeHtml(res.hero_label || res.summary?.headline || "")}</div>
        ${res.hero_sub ? `<div class="hero-res-sub">${escapeHtml(res.hero_sub)}</div>` : ""}
      </div>
      <div class="hero-res-value">${escapeHtml(res.hero_value)}</div>
    `;
  } else {
    headline.textContent = res.summary?.headline || "Hasil Perhitungan";
    headline.className = `result-headline ${res.summary?.status || "info"}`;
  }

  // Warnings + Comparison table (e.g. Estimasi BB)
  let extra = card.querySelector(".result-extra");
  if (extra) extra.remove();

  const hasExtra = (res.warnings && res.warnings.length) || res.comparison;
  if (hasExtra) {
    extra = document.createElement("div");
    extra.className = "result-extra";

    (res.warnings || []).forEach((w) => {
      const box = document.createElement("div");
      box.className = "res-warning";
      box.textContent = `⚠ ${w}`;
      extra.appendChild(box);
    });

    if (res.comparison && (res.comparison.rows || []).length) {
      const compWrap = document.createElement("div");
      compWrap.className = "comp-section";
      compWrap.innerHTML = `
        <h4 class="comp-title">${escapeHtml(res.comparison.title)}</h4>
        <div class="res-warning comp-summary">${escapeHtml(res.comparison.summary)}</div>
        <div class="comp-table-head">
          <span>RUMUS · ASAL POPULASI</span>
          <span>HASIL</span>
        </div>
      `;
      res.comparison.rows.forEach((row) => {
        const div = document.createElement("div");
        div.className = "comp-row" + (row.is_selected ? " selected" : "");
        div.innerHTML = `
          <div>
            <div class="comp-name">
              ${escapeHtml(row.name)}
              ${row.badge ? `<span class="comp-badge">${escapeHtml(row.badge)}</span>` : ""}
            </div>
            <div class="comp-pop">${escapeHtml(row.population)}</div>
            ${row.note ? `<div class="comp-note">⚠ ${escapeHtml(row.note)}</div>` : ""}
          </div>
          <div class="comp-val">${escapeHtml(row.result)}</div>
        `;
        compWrap.appendChild(div);
      });
      extra.appendChild(compWrap);
    }

    headline.insertAdjacentElement("afterend", extra);
  }

  const grid = el("metricsGrid");
  grid.classList.toggle("hidden", Boolean(res.comparison));
  grid.innerHTML = "";
  (res.metrics || []).forEach((m) => {
    const box = document.createElement("div");
    box.className = "metric-box";
    box.innerHTML = `
      <div class="metric-label">${escapeHtml(m.label)}</div>
      <div class="metric-val">${escapeHtml(String(m.value))}${m.unit ? ` ${escapeHtml(m.unit)}` : ""}</div>
      ${m.interpretation ? `<div class="metric-note">${escapeHtml(m.interpretation)}</div>` : ""}
    `;
    grid.appendChild(box);
  });

  const steps = el("stepsList");
  steps.innerHTML = "";
  (res.steps || []).forEach((s) => {
    const li = document.createElement("li");
    li.textContent = s;
    steps.appendChild(li);
  });
}

// --- Admin Panel ---
async function openAdminPanel() {
  if (!state.user || state.user.role !== "admin") {
    showToast("Akses khusus admin");
    location.hash = "#/";
    return;
  }
  el("catalogView").classList.add("hidden");
  el("detailView").classList.add("hidden");
  el("adminView").classList.remove("hidden");
  await Promise.all([loadAdminCalculators(), loadAdminUsers()]);
}

async function loadAdminCalculators() {
  const errBox = el("adminError");
  errBox.classList.add("hidden");
  try {
    const data = await apiFetch("/admin/calculators");
    const tbody = el("adminCalcsBody");
    tbody.innerHTML = "";
    (data.items || []).forEach((c) => {
      const tr = document.createElement("tr");
      tr.innerHTML = `
        <td><strong>${escapeHtml(c.name)}</strong></td>
        <td><code>${escapeHtml(c.slug)}</code></td>
        <td>${escapeHtml(c.category)}</td>
        <td><span class="status-pill ${c.is_active ? "on" : "off"}">${c.is_active ? "Aktif" : "Nonaktif"}</span></td>
        <td><button type="button" class="btn btn-outline btn-sm">${c.is_active ? "Nonaktifkan" : "Aktifkan"}</button></td>
      `;
      tr.querySelector("button").addEventListener("click", async () => {
        try {
          await apiFetch(`/admin/calculators/${encodeURIComponent(c.slug)}`, {
            method: "PATCH",
            body: JSON.stringify({ is_active: !c.is_active }),
          });
          showToast(`Status ${c.slug} diperbarui`);
          await Promise.all([loadAdminCalculators(), loadCatalog()]);
        } catch (err) {
          errBox.textContent = err.message;
          errBox.classList.remove("hidden");
        }
      });
      tbody.appendChild(tr);
    });
  } catch (err) {
    errBox.textContent = err.message;
    errBox.classList.remove("hidden");
  }
}

async function loadAdminUsers() {
  const errBox = el("adminError");
  try {
    const data = await apiFetch("/admin/users");
    const tbody = el("adminUsersBody");
    tbody.innerHTML = "";
    (data.items || []).forEach((u) => {
      const nextRole = u.role === "admin" ? "user" : "admin";
      const tr = document.createElement("tr");
      tr.innerHTML = `
        <td><strong>${escapeHtml(u.full_name)}</strong></td>
        <td>${escapeHtml(u.email)}</td>
        <td><code>${escapeHtml(u.role)}</code></td>
        <td><span class="status-pill ${u.is_active ? "on" : "off"}">${u.is_active ? "Aktif" : "Nonaktif"}</span></td>
        <td style="display:flex;gap:6px;flex-wrap:wrap;">
          <button type="button" class="btn btn-outline btn-sm btn-role">Jadikan ${nextRole}</button>
          <button type="button" class="btn btn-outline btn-sm btn-status">${u.is_active ? "Nonaktifkan" : "Aktifkan"}</button>
        </td>
      `;
      tr.querySelector(".btn-role").addEventListener("click", async () => {
        try {
          await apiFetch(`/admin/users/${u.id}`, {
            method: "PATCH",
            body: JSON.stringify({ role: nextRole, is_active: u.is_active }),
          });
          showToast(`Role ${u.email} diubah ke ${nextRole}`);
          loadAdminUsers();
        } catch (err) {
          errBox.textContent = err.message;
          errBox.classList.remove("hidden");
        }
      });
      tr.querySelector(".btn-status").addEventListener("click", async () => {
        try {
          await apiFetch(`/admin/users/${u.id}`, {
            method: "PATCH",
            body: JSON.stringify({ role: u.role, is_active: !u.is_active }),
          });
          showToast(`Status ${u.email} diperbarui`);
          loadAdminUsers();
        } catch (err) {
          errBox.textContent = err.message;
          errBox.classList.remove("hidden");
        }
      });
      tbody.appendChild(tr);
    });
  } catch (err) {
    errBox.textContent = err.message;
    errBox.classList.remove("hidden");
  }
}

function handleRoute() {
  const hash = location.hash || "#/";
  el("adminView").classList.add("hidden");
  if (hash === "#/admin") {
    openAdminPanel();
  } else if (hash.startsWith("#/") && hash.length > 2) {
    openCalculator(decodeURIComponent(hash.slice(2)));
  } else {
    el("detailView").classList.add("hidden");
    el("catalogView").classList.remove("hidden");
  }
}

function escapeHtml(str) {
  return String(str)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

// --- Boot ---
function init() {
  initTheme();
  renderAuthArea();

  el("searchInput").addEventListener("input", (e) => {
    state.searchQuery = e.target.value;
    renderCatalog();
  });

  function setActiveCategory(cat) {
    state.activeCategory = cat;
    el("categoryTabs").querySelectorAll(".tab").forEach((t) => {
      t.classList.toggle("active", t.dataset.category === cat);
    });
    const sel = el("categorySelect");
    if (sel && sel.value !== cat) sel.value = cat;
    renderCatalog();
  }

  el("categoryTabs").addEventListener("click", (e) => {
    const btn = e.target.closest(".tab");
    if (!btn) return;
    setActiveCategory(btn.dataset.category);
  });

  if (el("categorySelect")) {
    el("categorySelect").addEventListener("change", (e) => {
      setActiveCategory(e.target.value);
    });
  }

  el("backToCatalog").addEventListener("click", () => { location.hash = "#/"; });
  el("adminBackBtn").addEventListener("click", () => { location.hash = "#/"; });
  el("adminTabs").addEventListener("click", (e) => {
    const btn = e.target.closest(".tab");
    if (!btn) return;
    el("adminTabs").querySelectorAll(".tab").forEach((t) => t.classList.remove("active"));
    btn.classList.add("active");
    const isUsers = btn.dataset.tab === "users";
    el("adminCalcsPane").classList.toggle("hidden", isUsers);
    el("adminUsersPane").classList.toggle("hidden", !isUsers);
  });
  el("detailFavBtn").addEventListener("click", () => {
    if (state.currentCalc) toggleFavorite(state.currentCalc.slug);
  });
  el("noticeLoginBtn").addEventListener("click", () => openAuthModal("login"));
  el("dynamicForm").addEventListener("submit", handleCalculate);
  el("resetCalcBtn").addEventListener("click", () => {
    if (state.currentCalc) renderDynamicForm(state.currentCalc.fields || []);
    el("resultCard").classList.add("hidden");
    el("formError").classList.add("hidden");
  });
  el("copyResultBtn").addEventListener("click", async () => {
    if (!state.lastResult?.copy_text) return;
    try {
      await navigator.clipboard.writeText(state.lastResult.copy_text);
      showToast("Hasil berhasil disalin!");
    } catch {
      showToast("Gagal menyalin hasil");
    }
  });

  el("closeAuthModal").addEventListener("click", closeAuthModal);
  el("authModal").addEventListener("click", (e) => {
    if (e.target === el("authModal")) closeAuthModal();
  });
  el("authForm").addEventListener("submit", handleAuthSubmit);
  el("authSwitchBtn").addEventListener("click", () => {
    openAuthModal(state.authMode === "login" ? "register" : "login");
  });

  window.addEventListener("hashchange", handleRoute);
  loadCatalog().then(handleRoute);
}

init();
