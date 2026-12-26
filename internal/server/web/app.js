let STATE = null;
let selectedSection = 0; // -1 = metadata
let activeView = "editor";
let scannedPdfFiles = [];
let localPdfBlobs = {}; // refIndex -> objectURL (para PDFs subidos directo)
let currentProjectDir = "";
let currentProjectFilename = "proyecto_cientifico.ce.json";
let pendingSaveTarget = null;
let globalZoom = 100;
let prismaZoom = 100;
let netCam = { zoom: 1, panX: 0, panY: 0, selected: -1, draggingNode: -1, panning: false, lastX: 0, lastY: 0 };
let excCam = { zoom: 1, panX: 0, panY: 0, selected: -1, draggingEl: -1, panning: false, lastX: 0, lastY: 0 };
let chatHistory = [
  { role: "Gemini", text: "Hola, soy tu asistente científico con Gemini. Configura GEMINI_API_KEY arriba (o expórtala en tu entorno) y consulta sobre redacción, protocolo SLR/PRISMA o cadenas booleanas." }
];

const CITATION_STYLES = ["IEEE", "APA 7", "Vancouver", "Chicago", "ACM", "Springer LNCS"];
const PROTOCOL_METHODS = ["SLR (Kitchenham)", "SMS (Petersen)", "PRISMA 2020 (Doctoral)"];

window.addEventListener("DOMContentLoaded", async () => {
  initTheme();
  document.getElementById("btn-toggle-menu").onclick = () => {
    document.getElementById("workspace").classList.toggle("collapsed");
  };
  window.addEventListener("click", (e) => {
    if (!e.target.closest("#file-menu-dropdown")) closeFileMenu();
  });
  window.addEventListener("keydown", (e) => {
    if (e.ctrlKey && (e.key === "+" || e.key === "=")) { e.preventDefault(); adjustGlobalZoom(10); }
    if (e.ctrlKey && e.key === "-") { e.preventDefault(); adjustGlobalZoom(-10); }
    if (e.ctrlKey && e.key === "0") { e.preventDefault(); setGlobalZoom(100); }
    if (e.ctrlKey && e.key.toLowerCase() === "s") { e.preventDefault(); saveProjectJSON(); }
  });

  const resp = await fetch("/api/init");
  STATE = await resp.json();
  if (STATE.defaultSaveDir) currentProjectDir = STATE.defaultSaveDir;
  setupCanvases();
  renderAll();
});

function setStatus(msg) {
  document.getElementById("status-msg").textContent = msg;
}

/* ==================== TEMAS (DARK / WHITE / SISTEMA) ==================== */
function initTheme() {
  setTheme(localStorage.getItem("ce_theme") || "system");
}
function setTheme(mode) {
  localStorage.setItem("ce_theme", mode);
  document.querySelectorAll("[data-theme-btn]").forEach(b => b.classList.toggle("active", b.dataset.themeBtn === mode));
  const prefersDark = window.matchMedia("(prefers-color-scheme: dark)").matches;
  const resolved = mode === "system" ? (prefersDark ? "dark" : "light") : mode;
  document.documentElement.setAttribute("data-theme", resolved);
}

/* ==================== ZOOM GLOBAL ==================== */
function setGlobalZoom(val) {
  globalZoom = Math.max(70, Math.min(180, parseInt(val, 10) || 100));
  document.documentElement.style.setProperty("--ui-zoom", (globalZoom / 100).toString());
  document.getElementById("global-zoom-slider").value = globalZoom;
  document.getElementById("global-zoom-label").textContent = globalZoom + "%";
  document.getElementById("status-right").textContent = `Estilo: ${STATE ? STATE.citationStyle : "IEEE"} · Zoom: ${globalZoom}%`;
}
function adjustGlobalZoom(delta) { setGlobalZoom(globalZoom + delta); }

function toggleFileMenu(e) {
  e.stopPropagation();
  document.getElementById("file-menu-dropdown").classList.toggle("open");
}
function closeFileMenu() {
  const el = document.getElementById("file-menu-dropdown");
  if (el) el.classList.remove("open");
}

async function createNewDocument(template) {
  const label = template === "research"
    ? "Artículo de Investigación (Nivel Doctoral)"
    : "Revisión Sistemática (SLR / PRISMA 2020)";
  if (!confirm(`¿Crear un nuevo documento con la plantilla "${label}"? Los cambios no guardados se reemplazarán.`)) {
    return;
  }
  const resp = await fetch(`/api/new?template=${encodeURIComponent(template)}`);
  if (!resp.ok) return setStatus("Error creando nuevo documento.");
  STATE = await resp.json();
  selectedSection = 0;
  currentProjectFilename = template === "research" ? "articulo_investigacion.ce.json" : "revision_sistematica.ce.json";
  renderAll();
  switchView("editor");
  setStatus(`✨ Nueva plantilla cargada: ${label}.`);
}

function togglePreviewMode() {
  if (activeView === "preview") {
    switchView("editor");
  } else {
    switchView("preview");
  }
}

function switchView(name) {
  activeView = name;
  document.querySelectorAll(".view").forEach(v => v.classList.remove("active"));
  document.getElementById("view-" + name).classList.add("active");
  document.querySelectorAll(".nav-item").forEach(b => b.classList.toggle("active", b.dataset.view === name));
  const previewBtn = document.getElementById("btn-toggle-preview");
  if (previewBtn) {
    if (name === "preview") {
      previewBtn.textContent = "✏ Modo Edición";
      previewBtn.classList.add("btn-primary");
    } else {
      previewBtn.textContent = "👁 Vista Previa";
      previewBtn.classList.remove("btn-primary");
    }
  }
  if (name === "preview") renderArticlePreview();
  if (name === "network") drawNeuralCanvas();
  if (name === "excalidraw") drawExcalidrawCanvas();
}

function renderAll() {
  renderEditor();
  renderProtocol();
  renderReferences();
  renderKanban();
  renderGeminiChat();
  drawNeuralCanvas();
  drawExcalidrawCanvas();
  setGlobalZoom(globalZoom);
}

/* ==================== EDITOR CIENTÍFICO ==================== */
async function refreshAnalysis() {
  const resp = await fetch("/api/analyze", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ document: STATE.document, totalRefs: STATE.references.length })
  });
  const data = await resp.json();
  STATE.suggestions = data.suggestions || [];
  STATE.stats = data.stats;
  renderStatsAndLinter();
}

function renderEditor() {
  const outline = document.getElementById("outline-list");
  let html = `<button class="outline-btn ${selectedSection === -1 ? "active" : ""}" onclick="selectSection(-1)">📋 Metadatos, Autores y Resumen</button>`;
  STATE.document.sections.forEach((sec, idx) => {
    const wc = (sec.body.trim().match(/\S+/g) || []).length;
    html += `<button class="outline-btn ${selectedSection === idx ? "active" : ""}" onclick="selectSection(${idx})">${sec.code}. ${sec.title} (${wc} p.)</button>`;
  });
  outline.innerHTML = html;

  const main = document.getElementById("editor-main-area");
  if (selectedSection === -1) {
    const d = STATE.document;
    main.innerHTML = `
      <h3>📋 Metadatos del Artículo Científico</h3>
      <label style="font-size:12px;">Título:</label>
      <textarea rows="2" oninput="STATE.document.title=this.value; refreshAnalysis()">${esc(d.title)}</textarea>
      <div style="display:flex; gap:8px; margin:8px 0;">
        <input type="text" value="${esc(d.journal)}" placeholder="Revista" style="flex:1" oninput="STATE.document.journal=this.value" />
        <input type="text" value="${esc(d.doi)}" placeholder="DOI" style="flex:1" oninput="STATE.document.doi=this.value" />
      </div>
      <label style="font-size:12px;">Resumen (150–250 palabras recomendadas):</label>
      <textarea rows="6" oninput="STATE.document.abstractText=this.value; refreshAnalysis()">${esc(d.abstractText)}</textarea>
      <div style="margin-top:8px;">
        <label style="font-size:12px;">Términos del Índice (separados por coma):</label>
        <input type="text" style="width:100%" value="${esc(d.keywords.join(', '))}" oninput="STATE.document.keywords=this.value.split(',').map(s=>s.trim()).filter(Boolean); refreshAnalysis()" />
      </div>
      <h3 style="margin-top:14px;">👤 Autores y Biografías</h3>
      ${d.authors.map((a, i) => `
        <div style="border:1px solid var(--border); border-radius:9px; padding:8px; margin-bottom:8px;">
          <div style="display:flex; gap:6px; margin-bottom:6px;">
            <input type="text" value="${esc(a.name)}" placeholder="Nombre" style="flex:1" oninput="STATE.document.authors[${i}].name=this.value" />
            <input type="text" value="${esc(a.affiliation)}" placeholder="Afiliación" style="flex:1" oninput="STATE.document.authors[${i}].affiliation=this.value" />
          </div>
          <textarea rows="2" placeholder="Biografía..." oninput="STATE.document.authors[${i}].biography=this.value">${esc(a.biography)}</textarea>
        </div>
      `).join("")}
      <button class="btn btn-sm" onclick="addAuthor()">➕ Añadir autor</button>
    `;
  } else {
    const sec = STATE.document.sections[selectedSection];
    const refOpts = STATE.references.map((r, i) => `<option value="${i}">[${i+1}] ${esc(r.authors[0] || r.citeKey)} (${r.year})</option>`).join("");
    main.innerHTML = `
      <h3 style="margin-bottom:6px;">${esc(sec.code)}. ${esc(sec.title)}</h3>
      <div class="hint-box">📘 <strong>Guía de etapa:</strong> ${esc(sec.guidanceHint)}</div>
      <div class="ribbon">
        <button class="btn btn-sm" onclick="appendText(' **negrita**')"><b>B</b></button>
        <button class="btn btn-sm" onclick="appendText(' *cursiva*')"><i>I</i></button>
        <button class="btn btn-sm" onclick="appendText('\\n\\n### A. Subsección\\n')">H3</button>
        <button class="btn btn-sm" onclick="appendText('\\n- Viñeta')">• Viñeta</button>
        <button class="btn btn-sm" onclick="appendText('\\n1. Paso numerado')">1. Lista</button>
        <select id="cite-select" style="max-width:170px">${refOpts}</select>
        <button class="btn btn-sm" onclick="insertSelectedCitation()">📎 Citar</button>
        <button class="btn btn-sm" onclick="addTableToSection()">➕ Tabla</button>
        <button class="btn btn-sm" onclick="addFigureToSection()">🖼 Imagen</button>
      </div>
      <textarea id="sec-body-editor" rows="7" oninput="STATE.document.sections[selectedSection].body=this.value; refreshAnalysis()">${esc(sec.body)}</textarea>
      ${renderSectionTables(sec, -1)}
      ${renderSectionFigures(sec, -1)}
      ${renderSubBlocks(sec)}
      <div style="margin-top:14px; display:flex; gap:6px; flex-wrap:wrap;">
        ${sec.code === "V" ? `<button class="btn btn-sm btn-primary" onclick="syncRQResultSections(true)">🔄 Sincronizar respuestas con TABLA 2</button>` : ""}
        ${sec.code === "VI" ? `<button class="btn btn-sm btn-primary" onclick="syncRQDiscussionSections(true)">🔄 Sincronizar hallazgos con TABLA 2</button>` : ""}
        <input type="text" id="new-sub-code" placeholder="C." style="width:52px" />
        <input type="text" id="new-sub-title" placeholder="Título de nueva sub-área..." style="flex:1; min-width:180px;" />
        <button class="btn btn-sm" onclick="addSubSection()">➕ Añadir Sub-área</button>
      </div>
    `;
  }
  renderStatsAndLinter();
}

function validateCitationsBadge(text) {
  const matches = [...String(text || "").matchAll(/\[(\d+)\]/g)].map(m => parseInt(m[1], 10));
  if (matches.length === 0) return `<span style="font-size:11px; color:var(--text-muted);">Sin citas [#]</span>`;
  const invalid = matches.filter(n => n < 1 || n > STATE.references.length);
  if (invalid.length > 0) {
    return `<span class="cite-bad">⚠ Citas inexistentes: [${invalid.join("], [")}] (máx [${STATE.references.length}])</span>`;
  }
  return `<span class="cite-ok">✔ ${matches.length} cita(s) [#] verificadas</span>`;
}

function renderSubBlocks(sec) {
  const subs = sec.subSections || [];
  if (subs.length === 0) return "";
  const refOpts = STATE.references.map((r, i) => `<option value="${i}">[${i+1}] ${esc(r.authors[0] || r.citeKey)} (${r.year})</option>`).join("");
  return subs.map((sub, si) => `
    <div class="subblock-card">
      <div class="subblock-header">
        <div style="display:flex; align-items:center; gap:8px;">
          <span class="subblock-badge">${esc(sub.code)}</span>
          <strong>${esc(sub.title)}</strong>
        </div>
        <div style="display:flex; align-items:center; gap:6px; flex-wrap:wrap;">
          ${validateCitationsBadge(sub.body)}
          <select id="sub-cite-${si}" style="max-width:145px; font-size:11px; padding:3px 6px;">${refOpts}</select>
          <button class="btn btn-sm" onclick="insertSubCitation(${si})">📎 Citar [#]</button>
          <button class="btn btn-sm" onclick="addTableToSub(${si})">➕ Tabla</button>
        </div>
      </div>
      ${sub.guidanceHint ? `<div class="hint-box" style="margin-bottom:8px;">💡 ${esc(sub.guidanceHint)}</div>` : ""}
      <textarea rows="6" oninput="STATE.document.sections[selectedSection].subSections[${si}].body=this.value; refreshAnalysis();">${esc(sub.body)}</textarea>
      ${sub.searchStrategy ? renderSearchStrategyBlock(sub, si) : ""}
      ${sub.hasDataSources ? renderDataSourcesEditor(si) : ""}
      ${sub.hasSlrDiagram ? renderSLRDiagramGenerator(sub, si) : ""}
      ${sub.exclusionDesign ? renderExclusionChartDesigner(sub, si) : ""}
      ${sub.slrExecutionSummary ? renderSLRExecutionDesigner(sub, si) : ""}
      ${sub.chartBlock ? renderChartBlockDesigner(sub, si) : ""}
      ${renderSectionTables(sub, si)}
      ${renderSectionFigures(sub, si)}
    </div>
  `).join("");
}

function renderSearchStrategyBlock(sub, si) {
  const ss = sub.searchStrategy;
  const isMaster = ss.mode !== "per_rq";
  return `
    <div style="margin-top:10px; padding:10px; border:1px dashed var(--accent); border-radius:9px; background:var(--bg-card);">
      <div style="display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:6px; margin-bottom:8px;">
        <strong style="font-size:12.5px;">🔍 Cadenas de Búsqueda (Maestra o por Pregunta RQ)</strong>
        <div class="pill-group">
          <button class="pill-btn ${isMaster ? "active" : ""}" onclick="setSearchMode(${si}, 'master')">Cadena Maestra</button>
          <button class="pill-btn ${!isMaster ? "active" : ""}" onclick="setSearchMode(${si}, 'per_rq')">Tabla por Preguntas (RQ#)</button>
        </div>
      </div>
      ${isMaster ? `
        <textarea rows="3" style="font-family:monospace; font-size:12px;" oninput="STATE.document.sections[selectedSection].subSections[${si}].searchStrategy.masterQuery=this.value; STATE.protocol.booleanQuery=this.value; updateSLRDiagramLive()">${esc(ss.masterQuery)}</textarea>
      ` : `
        <table class="data-table">
          <tr><th style="width:70px">RQ#</th><th style="width:160px">Base de Datos</th><th>Cadena de Búsqueda</th></tr>
          ${(ss.perRqRows || []).map((row, ri) => `
            <tr>
              <td><input type="text" value="${esc(row.rqCode)}" style="width:100%" oninput="STATE.document.sections[selectedSection].subSections[${si}].searchStrategy.perRqRows[${ri}].rqCode=this.value; updateSLRDiagramLive()"/></td>
              <td><input type="text" value="${esc(row.database)}" style="width:100%" oninput="STATE.document.sections[selectedSection].subSections[${si}].searchStrategy.perRqRows[${ri}].database=this.value; updateSLRDiagramLive()"/></td>
              <td><input type="text" value="${esc(row.query)}" style="width:100%; font-family:monospace;" oninput="STATE.document.sections[selectedSection].subSections[${si}].searchStrategy.perRqRows[${ri}].query=this.value; updateSLRDiagramLive()"/></td>
            </tr>
          `).join("")}
        </table>
        <button class="btn btn-sm" style="margin-top:6px" onclick="addSearchRQRow(${si})">➕ Añadir fila RQ</button>
      `}
    </div>
  `;
}

function renderDataSourcesEditor(si) {
  const dbs = STATE.protocol.databases || [];
  return `
    <div style="margin-top:10px; padding:10px; border:1px dashed var(--accent); border-radius:9px; background:var(--bg-card);">
      <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:6px;">
        <strong style="font-size:12.5px;">🗄 Bases de Datos Científicas (alimentan automáticamente FIGURA 1, FIGURA 2 y FIGURA 3)</strong>
        <button class="btn btn-sm" onclick="addDatabaseSource()">➕ Añadir Base de Datos</button>
      </div>
      <div style="display:flex; flex-wrap:wrap; gap:6px;">
        ${dbs.map((db, i) => `
          <div style="display:flex; align-items:center; gap:4px; background:var(--bg); border:1px solid var(--border); border-radius:8px; padding:4px 6px;">
            <input type="text" value="${esc(db.name)}" style="width:115px; padding:3px 6px; font-size:12px;" oninput="STATE.protocol.databases[${i}].name=this.value; updateSLRDiagramLive(); updateExclusionChartLive()" />
            <button class="btn btn-sm" onclick="removeDatabaseSource(${i})">✖</button>
          </div>
        `).join("")}
      </div>
    </div>
  `;
}
function addDatabaseSource() {
  STATE.protocol.databases.push({ name: "Nueva BD", identified: 0, selected: 0 });
  renderEditor();
}
function removeDatabaseSource(i) {
  STATE.protocol.databases.splice(i, 1);
  renderEditor();
}

function renderExclusionChartDesigner(sub, si) {
  const d = sub.exclusionDesign;
  const p = `STATE.document.sections[selectedSection].subSections[${si}].exclusionDesign`;
  return `
    <div style="margin-top:12px; padding:12px; border:1px solid var(--accent-2); border-radius:10px; background:var(--bg-card);">
      <div style="display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:6px; margin-bottom:8px;">
        <strong style="font-size:12.5px;">📊 Diseñador de Gráfica de Totales y Exclusiones (FIGURA 2 — Pre-filtering &amp; Full-Text)</strong>
        <div style="display:flex; gap:6px; align-items:center;">
          <input type="color" value="${esc(d.accentColor || '#2563eb')}" title="Color principal" oninput="${p}.accentColor=this.value; updateExclusionChartLive()" />
          <button class="btn btn-sm btn-primary" onclick="downloadExclusionSVG(${si})">⬇ SVG</button>
          <button class="btn btn-sm btn-primary" onclick="downloadExclusionPNG(${si})">⬇ PNG</button>
        </div>
      </div>
      <div style="display:flex; flex-wrap:wrap; gap:8px; font-size:11.5px; margin-bottom:8px;">
        <label>Total Identificados <input type="number" style="width:72px" value="${d.totalIdentified}" oninput="${p}.totalIdentified=+this.value; updateExclusionChartLive()"/></label>
        <label>Pre E1 <input type="number" style="width:62px" value="${d.preExclE1}" oninput="${p}.preExclE1=+this.value; updateExclusionChartLive()"/></label>
        <label>Pre E2 <input type="number" style="width:62px" value="${d.preExclE2}" oninput="${p}.preExclE2=+this.value; updateExclusionChartLive()"/></label>
        <label>Pre E3 <input type="number" style="width:62px" value="${d.preExclE3}" oninput="${p}.preExclE3=+this.value; updateExclusionChartLive()"/></label>
        <label>Pre E4 <input type="number" style="width:62px" value="${d.preExclE4}" oninput="${p}.preExclE4=+this.value; updateExclusionChartLive()"/></label>
        <label>Full-Text E2 <input type="number" style="width:54px" value="${d.fullExclE2}" oninput="${p}.fullExclE2=+this.value; updateExclusionChartLive()"/></label>
        <label>Full-Text E3 <input type="number" style="width:54px" value="${d.fullExclE3}" oninput="${p}.fullExclE3=+this.value; updateExclusionChartLive()"/></label>
        <label>Full-Text E4 <input type="number" style="width:54px" value="${d.fullExclE4}" oninput="${p}.fullExclE4=+this.value; updateExclusionChartLive()"/></label>
      </div>
      <div class="slr-diagram-box" id="exclusion-chart-live-host">${generateExclusionChartSVG(d)}</div>
    </div>
  `;
}

function generateExclusionChartSVG(d) {
  const afterE1 = Math.max(0, d.totalIdentified - d.preExclE1);
  const afterE2 = Math.max(0, afterE1 - d.preExclE2);
  const afterE3 = Math.max(0, afterE2 - d.preExclE3);
  const afterE4 = Math.max(0, afterE3 - d.preExclE4);
  const fullExclTotal = d.fullExclE2 + d.fullExclE3 + d.fullExclE4;
  const finalRel = Math.max(0, afterE4 - fullExclTotal);
  const accent = d.accentColor || "#2563eb";
  const dbs = (STATE.protocol.databases || []).map(x => x.name).slice(0, 7);

  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 545" style="width:100%; height:auto; display:block; max-width:760px; margin:0 auto;">
    <rect width="760" height="545" fill="#ffffff"/>
    <defs><marker id="arr2" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path d="M 0 1 L 10 5 L 0 9 z" fill="#334155"/></marker></defs>
    <!-- Bases de datos arriba -->
    ${dbs.map((name, i) => `<rect x="${32 + i * 100}" y="12" width="92" height="26" rx="10" fill="#f8fafc" stroke="#334155" stroke-width="1.2"/><text x="${78 + i * 100}" y="29" text-anchor="middle" font-size="10" font-family="Inter, sans-serif" fill="#0f172a">${esc(name)}</text>`).join("")}

    <!-- Pre-filtering Phase -->
    <rect x="20" y="52" width="720" height="314" rx="10" fill="#f8fafc" stroke="#94a3b8" stroke-dasharray="5,4"/>
    <text x="42" y="210" transform="rotate(-90 42 210)" text-anchor="middle" font-size="12" font-family="Inter, sans-serif" font-weight="bold" fill="#334155">Pre-filtering Phase (Title &amp; Abstract)</text>

    <rect x="130" y="68" width="230" height="44" rx="7" fill="${accent}"/><text x="245" y="87" text-anchor="middle" font-size="13" font-family="Inter, sans-serif" font-weight="bold" fill="#fff">${d.totalIdentified}</text><text x="245" y="103" text-anchor="middle" font-size="10" font-family="Inter, sans-serif" fill="#e0f2fe">Artículos identificados en bases de datos</text>
    <line x1="245" y1="112" x2="245" y2="128" stroke="#334155" stroke-width="1.5" marker-end="url(#arr2)"/>
    <line x1="360" y1="90" x2="438" y2="90" stroke="#b91c1c" stroke-width="1.4" marker-end="url(#arr2)"/>
    <rect x="442" y="70" width="270" height="38" rx="6" fill="#fee2e2" stroke="#dc2626"/><text x="577" y="93" text-anchor="middle" font-size="11" font-family="Inter, sans-serif" fill="#991b1b"><tspan font-weight="bold">${d.preExclE1}</tspan> excluidos por E1</text>

    <rect x="130" y="130" width="230" height="40" rx="7" fill="#dbeafe" stroke="${accent}"/><text x="245" y="147" text-anchor="middle" font-size="12" font-family="Inter, sans-serif" font-weight="bold" fill="#0f172a">${afterE1}</text><text x="245" y="162" text-anchor="middle" font-size="10" font-family="Inter, sans-serif" fill="#334155">Relevantes tras aplicar E1</text>
    <line x1="245" y1="170" x2="245" y2="186" stroke="#334155" stroke-width="1.5" marker-end="url(#arr2)"/>
    <line x1="360" y1="150" x2="438" y2="150" stroke="#b91c1c" stroke-width="1.4" marker-end="url(#arr2)"/>
    <rect x="442" y="131" width="270" height="38" rx="6" fill="#fee2e2" stroke="#dc2626"/><text x="577" y="154" text-anchor="middle" font-size="11" font-family="Inter, sans-serif" fill="#991b1b"><tspan font-weight="bold">${d.preExclE2}</tspan> excluidos por E2</text>

    <rect x="130" y="188" width="230" height="40" rx="7" fill="#dbeafe" stroke="${accent}"/><text x="245" y="205" text-anchor="middle" font-size="12" font-family="Inter, sans-serif" font-weight="bold" fill="#0f172a">${afterE2}</text><text x="245" y="220" text-anchor="middle" font-size="10" font-family="Inter, sans-serif" fill="#334155">Relevantes tras aplicar E2</text>
    <line x1="245" y1="228" x2="245" y2="244" stroke="#334155" stroke-width="1.5" marker-end="url(#arr2)"/>
    <line x1="360" y1="208" x2="438" y2="208" stroke="#b91c1c" stroke-width="1.4" marker-end="url(#arr2)"/>
    <rect x="442" y="189" width="270" height="38" rx="6" fill="#fee2e2" stroke="#dc2626"/><text x="577" y="212" text-anchor="middle" font-size="11" font-family="Inter, sans-serif" fill="#991b1b"><tspan font-weight="bold">${d.preExclE3}</tspan> excluidos por E3</text>

    <rect x="130" y="246" width="230" height="40" rx="7" fill="#dbeafe" stroke="${accent}"/><text x="245" y="263" text-anchor="middle" font-size="12" font-family="Inter, sans-serif" font-weight="bold" fill="#0f172a">${afterE3}</text><text x="245" y="278" text-anchor="middle" font-size="10" font-family="Inter, sans-serif" fill="#334155">Relevantes tras aplicar E3</text>
    <line x1="245" y1="286" x2="245" y2="302" stroke="#334155" stroke-width="1.5" marker-end="url(#arr2)"/>
    <line x1="360" y1="266" x2="438" y2="266" stroke="#b91c1c" stroke-width="1.4" marker-end="url(#arr2)"/>
    <rect x="442" y="247" width="270" height="38" rx="6" fill="#fee2e2" stroke="#dc2626"/><text x="577" y="270" text-anchor="middle" font-size="11" font-family="Inter, sans-serif" fill="#991b1b"><tspan font-weight="bold">${d.preExclE4}</tspan> excluidos por E4</text>

    <rect x="130" y="304" width="230" height="42" rx="7" fill="#e0f2fe" stroke="${accent}" stroke-width="1.6"/><text x="245" y="322" text-anchor="middle" font-size="12.5" font-family="Inter, sans-serif" font-weight="bold" fill="#0c4a6e">${afterE4}</text><text x="245" y="338" text-anchor="middle" font-size="10" font-family="Inter, sans-serif" fill="#0c4a6e">Relevantes tras aplicar E4</text>
    <line x1="245" y1="346" x2="245" y2="386" stroke="#334155" stroke-width="1.6" marker-end="url(#arr2)"/>

    <!-- Filter Phase (Full Text) -->
    <rect x="20" y="378" width="720" height="150" rx="10" fill="#f0fdf4" stroke="#16a34a" stroke-dasharray="5,4"/>
    <text x="42" y="454" transform="rotate(-90 42 454)" text-anchor="middle" font-size="12" font-family="Inter, sans-serif" font-weight="bold" fill="#166534">Filter Phase (Full Text)</text>

    <rect x="130" y="392" width="230" height="42" rx="7" fill="#fef3c7" stroke="#d97706"/><text x="245" y="410" text-anchor="middle" font-size="12.5" font-family="Inter, sans-serif" font-weight="bold" fill="#78350f">${afterE4}</text><text x="245" y="426" text-anchor="middle" font-size="10" font-family="Inter, sans-serif" fill="#78350f">Artículos para revisión de texto completo</text>
    <line x1="245" y1="434" x2="245" y2="460" stroke="#334155" stroke-width="1.6" marker-end="url(#arr2)"/>
    <line x1="360" y1="413" x2="438" y2="413" stroke="#b91c1c" stroke-width="1.4" marker-end="url(#arr2)"/>
    <rect x="442" y="392" width="270" height="72" rx="6" fill="#fee2e2" stroke="#dc2626"/>
    <text x="577" y="416" text-anchor="middle" font-size="11.5" font-family="Inter, sans-serif" font-weight="bold" fill="#991b1b">${fullExclTotal} artículos excluidos:</text>
    <text x="577" y="438" text-anchor="middle" font-size="10.5" font-family="Inter, sans-serif" fill="#7f1d1d">${d.fullExclE2} por E2 · ${d.fullExclE3} por E3 · ${d.fullExclE4} por E4</text>

    <rect x="130" y="466" width="230" height="46" rx="8" fill="#059669"/><text x="245" y="487" text-anchor="middle" font-size="14" font-family="Inter, sans-serif" font-weight="bold" fill="#fff">${finalRel}</text><text x="245" y="503" text-anchor="middle" font-size="10.5" font-family="Inter, sans-serif" fill="#d1fae5">Artículos relevantes incluidos para análisis</text>
  </svg>`;
}

function updateExclusionChartLive() {
  const host = document.getElementById("exclusion-chart-live-host");
  const sec = STATE.document.sections[selectedSection];
  if (!host || !sec) return;
  const sub = (sec.subSections || []).find(s => s.exclusionDesign);
  if (sub) host.innerHTML = generateExclusionChartSVG(sub.exclusionDesign);
}
function downloadExclusionSVG(si) {
  const d = STATE.document.sections[selectedSection].subSections[si].exclusionDesign;
  downloadBlob(new Blob([generateExclusionChartSVG(d)], { type: "image/svg+xml" }), "figura2_totales_exclusiones.svg");
  setStatus("✔ Descargado figura2_totales_exclusiones.svg");
}
function downloadExclusionPNG(si) {
  const d = STATE.document.sections[selectedSection].subSections[si].exclusionDesign;
  const img = new Image();
  const url = URL.createObjectURL(new Blob([generateExclusionChartSVG(d)], { type: "image/svg+xml;charset=utf-8" }));
  img.onload = () => {
    const c = document.createElement("canvas"); c.width = 1520; c.height = 1090;
    const ctx = c.getContext("2d"); ctx.fillStyle = "#ffffff"; ctx.fillRect(0, 0, c.width, c.height);
    ctx.drawImage(img, 0, 0, c.width, c.height); URL.revokeObjectURL(url);
    c.toBlob(b => { downloadBlob(b, "figura2_totales_exclusiones.png"); setStatus("✔ Descargado figura2_totales_exclusiones.png"); }, "image/png");
  };
  img.src = url;
}

/* ==================== DISEÑADOR FIGURA 3 (RESUMEN DE EJECUCIÓN SLR — FASE 1 Y FASE 2) ==================== */
function syncSLRExecutionDatabases(s) {
  if (!s) return;
  const protoDbs = (STATE && STATE.protocol && Array.isArray(STATE.protocol.databases)) ? STATE.protocol.databases : [];
  if (protoDbs.length === 0) return;
  const oldByName = {};
  for (const r of (s.rows || [])) {
    oldByName[String(r.database || "").trim().toLowerCase()] = r;
  }
  s.rows = protoDbs.map((db, idx) => {
    const name = String(db.name || `BD ${idx + 1}`).trim();
    const prev = oldByName[name.toLowerCase()];
    if (prev) {
      return {
        database: name,
        searchQuery: Number(prev.searchQuery) || 0,
        filterExcluded: Number(prev.filterExcluded) || 0,
        relevantPapers: Number(prev.relevantPapers) || 0
      };
    }
    const sq = Number(db.identified) || 0;
    const rel = Number(db.selected) || 0;
    return {
      database: name,
      searchQuery: sq,
      filterExcluded: Math.max(0, sq - rel),
      relevantPapers: rel
    };
  });
}

function renderSLRExecutionDesigner(sub, si) {
  const s = sub.slrExecutionSummary;
  syncSLRExecutionDatabases(s);
  const p = `STATE.document.sections[selectedSection].subSections[${si}].slrExecutionSummary`;
  const totSQ = (s.rows || []).reduce((a, r) => a + (Number(r.searchQuery) || 0), 0);
  const totFilt = (s.rows || []).reduce((a, r) => a + (Number(r.filterExcluded) || 0), 0);
  const totRel1 = (s.rows || []).reduce((a, r) => a + (Number(r.relevantPapers) || 0), 0);
  const finalTotal = totRel1 + (Number(s.secondPhaseRelevant) || 0);

  return `
    <div style="margin-top:12px; padding:12px; border:1px solid var(--accent-2); border-radius:10px; background:var(--bg-card);">
      <div style="display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:6px; margin-bottom:8px;">
        <strong style="font-size:12.5px;">📈 Diseñador FIGURA 3 — Resumen de la Ejecución de la SLR (Fase 1 + Snowballing)</strong>
        <div style="display:flex; gap:6px; align-items:center;">
          <input type="color" value="${esc(s.accentColor || '#2563eb')}" title="Color principal" oninput="${p}.accentColor=this.value; updateSLRExecutionLive(${si})" />
          <button class="btn btn-sm" onclick="renderEditor()">🔄 Sincronizar BDs</button>
          <button class="btn btn-sm btn-primary" onclick="downloadSLRExecutionSVG(${si})">⬇ SVG</button>
          <button class="btn btn-sm btn-primary" onclick="downloadSLRExecutionPNG(${si})">⬇ PNG</button>
        </div>
      </div>
      <div style="font-size:11px; color:var(--text-muted); margin-bottom:8px;">
        💡 Las bases de datos se cargan automáticamente desde <strong>Bases de Datos Científicas</strong> (III. Metodología). Ingresa los valores numéricos en ambas tablas para actualizar la gráfica en vivo (en el documento solo aparece la gráfica).
      </div>
      <div style="margin-bottom:8px;">
        <label style="display:block; font-size:11px; font-weight:700; color:var(--text-muted); margin-bottom:3px;">🖼 Título de la figura</label>
        <input type="text" value="${esc(s.title)}" style="width:100%; font-size:12px;" oninput="${p}.title=this.value" />
      </div>

      <div style="font-size:11.5px; font-weight:700; margin:6px 0 4px 0;">Tabla 1: Primera Fase — Resultados por Base de Datos</div>
      <table class="data-table" style="margin-bottom:10px;">
        <tr>
          <th>BASE DATOS</th>
          <th style="width:130px">Search Query</th>
          <th style="width:175px">Filter (Exclusion Criteria)</th>
          <th style="width:130px">Relevant Papers</th>
        </tr>
        ${(s.rows || []).map((r, ri) => `
          <tr>
            <td><strong>${esc(r.database)}</strong></td>
            <td><input type="number" min="0" value="${r.searchQuery}" style="width:100%" oninput="${p}.rows[${ri}].searchQuery=Math.max(0,+this.value||0); updateSLRExecutionLive(${si})" /></td>
            <td><input type="number" min="0" value="${r.filterExcluded}" style="width:100%" oninput="${p}.rows[${ri}].filterExcluded=Math.max(0,+this.value||0); updateSLRExecutionLive(${si})" /></td>
            <td><input type="number" min="0" value="${r.relevantPapers}" style="width:100%" oninput="${p}.rows[${ri}].relevantPapers=Math.max(0,+this.value||0); updateSLRExecutionLive(${si})" /></td>
          </tr>
        `).join("")}
        <tr style="background:var(--bg); font-weight:700;">
          <td>Total Primera Fase</td>
          <td id="slr-exec-tot-sq-${si}">${totSQ}</td>
          <td id="slr-exec-tot-filt-${si}">${totFilt}</td>
          <td id="slr-exec-tot-rel1-${si}">${totRel1}</td>
        </tr>
      </table>

      <div style="font-size:11.5px; font-weight:700; margin:6px 0 4px 0;">Tabla 2: Segunda Fase — Revisión de Referencias (Snowballing)</div>
      <table class="data-table" style="margin-bottom:10px;">
        <tr>
          <th>Reference Review</th>
          <th>Relevant Papers</th>
          <th style="width:160px">Total Final Papers</th>
        </tr>
        <tr>
          <td><input type="number" min="0" value="${s.referenceReview}" style="width:100%" oninput="${p}.referenceReview=Math.max(0,+this.value||0); updateSLRExecutionLive(${si})" /></td>
          <td><input type="number" min="0" value="${s.secondPhaseRelevant}" style="width:100%" oninput="${p}.secondPhaseRelevant=Math.max(0,+this.value||0); updateSLRExecutionLive(${si})" /></td>
          <td style="font-weight:700; color:var(--success);" id="slr-exec-tot-final-${si}">${finalTotal}</td>
        </tr>
      </table>

      <div class="slr-diagram-box" id="slr-exec-live-${si}">${generateSLRExecutionSVG(s)}</div>
    </div>
  `;
}

function updateSLRExecutionLive(si) {
  const sub = STATE.document.sections[selectedSection].subSections[si];
  if (!sub || !sub.slrExecutionSummary) return;
  const s = sub.slrExecutionSummary;
  const totSQ = (s.rows || []).reduce((a, r) => a + (Number(r.searchQuery) || 0), 0);
  const totFilt = (s.rows || []).reduce((a, r) => a + (Number(r.filterExcluded) || 0), 0);
  const totRel1 = (s.rows || []).reduce((a, r) => a + (Number(r.relevantPapers) || 0), 0);
  const finalTotal = totRel1 + (Number(s.secondPhaseRelevant) || 0);
  const elSQ = document.getElementById(`slr-exec-tot-sq-${si}`);
  const elF = document.getElementById(`slr-exec-tot-filt-${si}`);
  const elR1 = document.getElementById(`slr-exec-tot-rel1-${si}`);
  const elFin = document.getElementById(`slr-exec-tot-final-${si}`);
  if (elSQ) elSQ.textContent = totSQ;
  if (elF) elF.textContent = totFilt;
  if (elR1) elR1.textContent = totRel1;
  if (elFin) elFin.textContent = finalTotal;
  const host = document.getElementById(`slr-exec-live-${si}`);
  if (host) host.innerHTML = generateSLRExecutionSVG(s);
}

function generateSLRExecutionSVG(s) {
  syncSLRExecutionDatabases(s);
  const rows = s.rows || [];
  const accent = s.accentColor || "#2563eb";
  const totSQ = rows.reduce((a, r) => a + (Number(r.searchQuery) || 0), 0);
  const totFilt = rows.reduce((a, r) => a + (Number(r.filterExcluded) || 0), 0);
  const totRel1 = rows.reduce((a, r) => a + (Number(r.relevantPapers) || 0), 0);
  const refRev = Number(s.referenceReview) || 0;
  const rel2 = Number(s.secondPhaseRelevant) || 0;
  const finalTotal = totRel1 + rel2;

  const rowH = 38;
  const topY = 74;
  const rowsH = Math.max(1, rows.length) * rowH;
  const totalY = topY + rowsH + 10;
  const phase1H = rowsH + 108;
  const W = 880;
  const H = Math.max(380, totalY + 62);

  const rowsSvg = rows.map((r, i) => {
    const y = topY + i * rowH;
    const cy = y + 14;
    return `
      <rect x="28" y="${y}" width="126" height="28" rx="8" fill="#f8fafc" stroke="#334155" stroke-width="1.2"/>
      <text x="91" y="${y + 18}" text-anchor="middle" font-size="10.5" font-family="Inter, sans-serif" font-weight="bold" fill="#0f172a">${esc(r.database)}</text>
      <line x1="154" y1="${cy}" x2="180" y2="${cy}" stroke="#64748b" stroke-width="1.2" marker-end="url(#arr3)"/>

      <rect x="184" y="${y}" width="102" height="28" rx="6" fill="#dbeafe" stroke="${accent}" stroke-width="1.1"/>
      <text x="235" y="${y + 18}" text-anchor="middle" font-size="11" font-family="Inter, sans-serif" font-weight="bold" fill="#1e3a8a">${Number(r.searchQuery) || 0}</text>
      <line x1="286" y1="${cy}" x2="314" y2="${cy}" stroke="#64748b" stroke-width="1.2" marker-end="url(#arr3)"/>

      <rect x="318" y="${y}" width="136" height="28" rx="6" fill="#fee2e2" stroke="#dc2626" stroke-width="1.1"/>
      <text x="386" y="${y + 18}" text-anchor="middle" font-size="11" font-family="Inter, sans-serif" font-weight="bold" fill="#991b1b">${Number(r.filterExcluded) || 0}</text>
      <line x1="454" y1="${cy}" x2="482" y2="${cy}" stroke="#64748b" stroke-width="1.2" marker-end="url(#arr3)"/>

      <rect x="486" y="${y}" width="104" height="28" rx="6" fill="#dcfce7" stroke="#16a34a" stroke-width="1.1"/>
      <text x="538" y="${y + 18}" text-anchor="middle" font-size="11" font-family="Inter, sans-serif" font-weight="bold" fill="#166534">${Number(r.relevantPapers) || 0}</text>
    `;
  }).join("");

  const p2X = 636;
  const p2W = 224;
  const p2Center = p2X + p2W / 2;

  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" style="width:100%; height:auto; display:block; max-width:${W}px; margin:0 auto;">
    <rect width="${W}" height="${H}" fill="#ffffff"/>
    <defs><marker id="arr3" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path d="M 0 1 L 10 5 L 0 9 z" fill="#334155"/></marker></defs>

    <!-- Primera Fase -->
    <rect x="14" y="14" width="592" height="${phase1H}" rx="12" fill="#f8fafc" stroke="#94a3b8" stroke-dasharray="5,4"/>
    <text x="310" y="34" text-anchor="middle" font-size="12" font-family="Inter, sans-serif" font-weight="bold" fill="#1e3a8a">First Phase — Database Search &amp; Filtering</text>

    <!-- Encabezados Fase 1 -->
    <text x="91" y="58" text-anchor="middle" font-size="10.5" font-family="Inter, sans-serif" font-weight="bold" fill="#334155">Database</text>
    <text x="235" y="58" text-anchor="middle" font-size="10.5" font-family="Inter, sans-serif" font-weight="bold" fill="#1e40af">Search Query</text>
    <text x="386" y="58" text-anchor="middle" font-size="10.5" font-family="Inter, sans-serif" font-weight="bold" fill="#991b1b">Filter (Exclusion Criteria)</text>
    <text x="538" y="58" text-anchor="middle" font-size="10.5" font-family="Inter, sans-serif" font-weight="bold" fill="#166534">Relevant Papers</text>

    ${rowsSvg}

    <!-- Fila de Totales Fase 1 -->
    <line x1="28" y1="${totalY - 6}" x2="590" y2="${totalY - 6}" stroke="#cbd5e1" stroke-width="1.2"/>
    <rect x="28" y="${totalY}" width="126" height="32" rx="7" fill="#334155"/>
    <text x="91" y="${totalY + 20}" text-anchor="middle" font-size="11.5" font-family="Inter, sans-serif" font-weight="bold" fill="#ffffff">TOTAL</text>

    <rect x="184" y="${totalY}" width="102" height="32" rx="7" fill="${accent}"/>
    <text x="235" y="${totalY + 20}" text-anchor="middle" font-size="12" font-family="Inter, sans-serif" font-weight="bold" fill="#ffffff">${totSQ}</text>

    <rect x="318" y="${totalY}" width="136" height="32" rx="7" fill="#dc2626"/>
    <text x="386" y="${totalY + 20}" text-anchor="middle" font-size="12" font-family="Inter, sans-serif" font-weight="bold" fill="#ffffff">${totFilt}</text>

    <rect x="486" y="${totalY}" width="104" height="32" rx="7" fill="#16a34a"/>
    <text x="538" y="${totalY + 20}" text-anchor="middle" font-size="12.5" font-family="Inter, sans-serif" font-weight="bold" fill="#ffffff">${totRel1}</text>

    <!-- Flecha de Fase 1 a Fase 2 -->
    <path d="M 590 ${totalY + 16} L 616 ${totalY + 16} L 616 112 L ${p2X + 14} 112" fill="none" stroke="#334155" stroke-width="1.6" marker-end="url(#arr3)"/>

    <!-- Segunda Fase (Snowballing) -->
    <rect x="${p2X}" y="14" width="${p2W}" height="${phase1H}" rx="12" fill="#f0fdf4" stroke="#16a34a" stroke-dasharray="5,4"/>
    <text x="${p2Center}" y="34" text-anchor="middle" font-size="12" font-family="Inter, sans-serif" font-weight="bold" fill="#166534">Second Phase (Snowballing)</text>

    <rect x="${p2X + 18}" y="82" width="${p2W - 36}" height="58" rx="9" fill="#dbeafe" stroke="${accent}" stroke-width="1.4"/>
    <text x="${p2Center}" y="106" text-anchor="middle" font-size="11" font-family="Inter, sans-serif" font-weight="bold" fill="#1e3a8a">Reference Review</text>
    <text x="${p2Center}" y="128" text-anchor="middle" font-size="15" font-family="Inter, sans-serif" font-weight="bold" fill="#0f172a">${refRev}</text>

    <line x1="${p2Center}" y1="140" x2="${p2Center}" y2="176" stroke="#334155" stroke-width="1.6" marker-end="url(#arr3)"/>

    <rect x="${p2X + 18}" y="180" width="${p2W - 36}" height="58" rx="9" fill="#fef3c7" stroke="#d97706" stroke-width="1.4"/>
    <text x="${p2Center}" y="204" text-anchor="middle" font-size="11" font-family="Inter, sans-serif" font-weight="bold" fill="#78350f">Relevant Papers (Fase 2)</text>
    <text x="${p2Center}" y="226" text-anchor="middle" font-size="15" font-family="Inter, sans-serif" font-weight="bold" fill="#78350f">+${rel2}</text>

    <line x1="${p2Center}" y1="238" x2="${p2Center}" y2="274" stroke="#334155" stroke-width="1.6" marker-end="url(#arr3)"/>

    <rect x="${p2X + 14}" y="278" width="${p2W - 28}" height="68" rx="10" fill="#059669" stroke="#065f46" stroke-width="1.5"/>
    <text x="${p2Center}" y="302" text-anchor="middle" font-size="11.5" font-family="Inter, sans-serif" font-weight="bold" fill="#d1fae5">Final Relevant Papers</text>
    <text x="${p2Center}" y="328" text-anchor="middle" font-size="19" font-family="Inter, sans-serif" font-weight="bold" fill="#ffffff">${finalTotal}</text>
    <text x="${p2Center}" y="341" text-anchor="middle" font-size="9.5" font-family="Inter, sans-serif" fill="#d1fae5">(${totRel1} Fase 1 + ${rel2} Fase 2)</text>
  </svg>`;
}

function downloadSLRExecutionSVG(si) {
  const sub = STATE.document.sections[selectedSection].subSections[si];
  if (!sub || !sub.slrExecutionSummary) return;
  downloadBlob(new Blob([generateSLRExecutionSVG(sub.slrExecutionSummary)], { type: "image/svg+xml" }), "figura3_resumen_ejecucion_slr.svg");
  setStatus("✔ Descargado figura3_resumen_ejecucion_slr.svg");
}

function downloadSLRExecutionPNG(si) {
  const sub = STATE.document.sections[selectedSection].subSections[si];
  if (!sub || !sub.slrExecutionSummary) return;
  const svgStr = generateSLRExecutionSVG(sub.slrExecutionSummary);
  const vb = svgStr.match(/viewBox="0 0 (\d+) (\d+)"/);
  const vw = vb ? parseInt(vb[1], 10) : 880;
  const vh = vb ? parseInt(vb[2], 10) : 410;
  const img = new Image();
  const url = URL.createObjectURL(new Blob([svgStr], { type: "image/svg+xml;charset=utf-8" }));
  img.onload = () => {
    const c = document.createElement("canvas"); c.width = vw * 2; c.height = vh * 2;
    const ctx = c.getContext("2d"); ctx.fillStyle = "#ffffff"; ctx.fillRect(0, 0, c.width, c.height);
    ctx.drawImage(img, 0, 0, c.width, c.height); URL.revokeObjectURL(url);
    c.toBlob(b => { downloadBlob(b, "figura3_resumen_ejecucion_slr.png"); setStatus("✔ Descargado figura3_resumen_ejecucion_slr.png"); }, "image/png");
  };
  img.src = url;
}

/* ==================== GRÁFICAS DE BARRAS (POR AÑO) Y PASTEL (POR TIPO) ==================== */
const PIE_PALETTE = ["#2563eb", "#0ea5e9", "#10b981", "#f59e0b", "#8b5cf6", "#ef4444", "#14b8a6", "#f97316", "#ec4899"];

function renderChartBlockDesigner(sub, si) {
  const cb = sub.chartBlock;
  const p = `STATE.document.sections[selectedSection].subSections[${si}].chartBlock`;
  const isBar = cb.type !== "pie";
  const icon = isBar ? "📊" : "🥧";
  const kindLabel = isBar ? "Gráfica de Barras (Artículos por Año)" : "Gráfica de Pastel (Artículos por Tipo de Publicación)";
  return `
    <div style="margin-top:12px; padding:12px; border:1px solid var(--accent-2); border-radius:10px; background:var(--bg-card);">
      <div style="display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:6px; margin-bottom:8px;">
        <strong style="font-size:12.5px;">${icon} Sub-sección: ${kindLabel}</strong>
        <div style="display:flex; gap:6px; align-items:center;">
          ${isBar ? `<input type="color" value="${esc(cb.accentColor || '#2563eb')}" title="Color de barras" oninput="${p}.accentColor=this.value; updateChartBlockLive(${si})" />` : ""}
          <button class="btn btn-sm" onclick="addChartBlockRow(${si})">➕ Fila</button>
          <button class="btn btn-sm btn-primary" onclick="downloadChartBlockSVG(${si})">⬇ SVG</button>
          <button class="btn btn-sm btn-primary" onclick="downloadChartBlockPNG(${si})">⬇ PNG</button>
        </div>
      </div>
      <div style="font-size:11px; color:var(--text-muted); margin-bottom:8px;">
        💡 Edita los valores en esta tabla de dos columnas para actualizar la gráfica en vivo. <strong>Esta tabla no se muestra en el documento final (Vista Previa, PDF, Word y Markdown); en su lugar solo aparece la gráfica.</strong>
      </div>
      <div style="margin-bottom:8px;">
        <label style="display:block; font-size:11px; font-weight:700; color:var(--text-muted); margin-bottom:3px;">📋 Título de la tabla de datos (solo editor)</label>
        <input type="text" value="${esc(cb.tableTitle || (isBar ? 'Tabla de datos: Trabajos relevantes por año' : 'Tabla de datos: Trabajos relevantes por tipo de publicación'))}" style="width:100%; font-size:12px;" placeholder="Título de la tabla..." oninput="${p}.tableTitle=this.value" />
      </div>
      <table class="data-table" style="margin-bottom:10px;">
        <tr>
          <th><input type="text" value="${esc(cb.labelHeader || (isBar ? 'Año' : 'Tipo de publicación'))}" style="width:100%; font-weight:700;" oninput="${p}.labelHeader=this.value; updateChartBlockLive(${si})" /></th>
          <th style="width:160px"><input type="text" value="${esc(cb.valueHeader || (isBar ? 'Número de artículos' : 'Total'))}" style="width:100%; font-weight:700;" oninput="${p}.valueHeader=this.value; updateChartBlockLive(${si})" /></th>
          <th style="width:44px"></th>
        </tr>
        ${(cb.items || []).map((item, ri) => `
          <tr>
            <td><input type="text" value="${esc(item.label)}" style="width:100%" oninput="${p}.items[${ri}].label=this.value; updateChartBlockLive(${si})" /></td>
            <td><input type="number" min="0" value="${item.value}" style="width:100%" oninput="${p}.items[${ri}].value=Math.max(0, +this.value || 0); updateChartBlockLive(${si})" /></td>
            <td style="text-align:center;"><button class="btn btn-sm" title="Eliminar fila" onclick="removeChartBlockRow(${si}, ${ri})">🗑</button></td>
          </tr>
        `).join("")}
      </table>
      <div style="margin-bottom:6px;">
        <label style="display:block; font-size:11px; font-weight:700; color:var(--text-muted); margin-bottom:3px;">🖼 Título de la gráfica en el documento</label>
        <input type="text" value="${esc(cb.title)}" style="width:100%; font-size:12px;" placeholder="Título de la figura..." oninput="${p}.title=this.value" />
      </div>
      <div class="slr-diagram-box" id="chart-block-live-${si}">${generateChartBlockSVG(cb)}</div>
    </div>
  `;
}

function addChartBlockRow(si) {
  const cb = STATE.document.sections[selectedSection].subSections[si].chartBlock;
  cb.items = cb.items || [];
  const nextLabel = cb.type === "pie" ? "Nuevo tipo" : String(2020 + cb.items.length);
  cb.items.push({ label: nextLabel, value: 0 });
  renderEditor();
}

function removeChartBlockRow(si, ri) {
  const cb = STATE.document.sections[selectedSection].subSections[si].chartBlock;
  if (!cb || !cb.items) return;
  cb.items.splice(ri, 1);
  renderEditor();
}

function updateChartBlockLive(si) {
  const host = document.getElementById(`chart-block-live-${si}`);
  const sub = STATE.document.sections[selectedSection].subSections[si];
  if (host && sub && sub.chartBlock) {
    host.innerHTML = generateChartBlockSVG(sub.chartBlock);
  }
}

function generateChartBlockSVG(cb) {
  if (!cb) return "";
  return cb.type === "pie" ? generatePieChartSVG(cb) : generateBarChartSVG(cb);
}

function generateBarChartSVG(cb) {
  const items = (cb.items || []).filter(x => String(x.label || "").trim() !== "");
  const W = 720, H = 340;
  const padL = 62, padR = 26, padT = 34, padB = 62;
  const plotW = W - padL - padR;
  const plotH = H - padT - padB;
  const maxVal = Math.max(1, ...items.map(x => Number(x.value) || 0));
  const niceMax = Math.ceil(maxVal / 5) * 5 || maxVal;
  const accent = cb.accentColor || "#2563eb";

  const gridLines = [0, 0.25, 0.5, 0.75, 1].map(f => {
    const val = Math.round(niceMax * f);
    const y = padT + plotH - f * plotH;
    return `
      <line x1="${padL}" y1="${y.toFixed(1)}" x2="${W - padR}" y2="${y.toFixed(1)}" stroke="${f === 0 ? "#334155" : "#e2e8f0"}" stroke-width="${f === 0 ? 1.4 : 1}" ${f > 0 ? 'stroke-dasharray="4,3"' : ""}/>
      <text x="${padL - 8}" y="${(y + 4).toFixed(1)}" text-anchor="end" font-size="10.5" font-family="Inter, sans-serif" fill="#475569">${val}</text>
    `;
  }).join("");

  const slot = items.length > 0 ? plotW / items.length : plotW;
  const barW = Math.min(54, Math.max(18, slot * 0.58));
  const bars = items.map((it, i) => {
    const v = Math.max(0, Number(it.value) || 0);
    const bh = (v / niceMax) * plotH;
    const cx = padL + slot * i + slot / 2;
    const x = cx - barW / 2;
    const y = padT + plotH - bh;
    return `
      <rect x="${x.toFixed(1)}" y="${y.toFixed(1)}" width="${barW.toFixed(1)}" height="${bh.toFixed(1)}" rx="4" fill="${accent}"/>
      <text x="${cx.toFixed(1)}" y="${(y - 6).toFixed(1)}" text-anchor="middle" font-size="11" font-family="Inter, sans-serif" font-weight="bold" fill="#0f172a">${v}</text>
      <text x="${cx.toFixed(1)}" y="${(padT + plotH + 18).toFixed(1)}" text-anchor="middle" font-size="11" font-family="Inter, sans-serif" fill="#334155">${esc(it.label)}</text>
    `;
  }).join("");

  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" style="width:100%; height:auto; display:block; max-width:${W}px; margin:0 auto;">
    <rect width="${W}" height="${H}" fill="#ffffff"/>
    <line x1="${padL}" y1="${padT}" x2="${padL}" y2="${padT + plotH}" stroke="#334155" stroke-width="1.4"/>
    ${gridLines}
    ${bars}
    <text x="${padL + plotW / 2}" y="${H - 14}" text-anchor="middle" font-size="11.5" font-family="Inter, sans-serif" font-weight="bold" fill="#334155">${esc(cb.labelHeader || "Año")}</text>
    <text x="18" y="${padT + plotH / 2}" transform="rotate(-90 18 ${padT + plotH / 2})" text-anchor="middle" font-size="11.5" font-family="Inter, sans-serif" font-weight="bold" fill="#334155">${esc(cb.valueHeader || "Número de artículos")}</text>
  </svg>`;
}

function generatePieChartSVG(cb) {
  const items = (cb.items || []).filter(x => String(x.label || "").trim() !== "" && (Number(x.value) || 0) > 0);
  const W = 720, H = 340;
  const cx = 200, cy = 172, r = 122;
  const total = items.reduce((acc, x) => acc + (Number(x.value) || 0), 0);

  let slicesSvg = "";
  if (total <= 0 || items.length === 0) {
    slicesSvg = `<circle cx="${cx}" cy="${cy}" r="${r}" fill="#e2e8f0" stroke="#94a3b8"/><text x="${cx}" y="${cy + 4}" text-anchor="middle" font-size="12" font-family="Inter, sans-serif" fill="#475569">Sin datos</text>`;
  } else if (items.length === 1) {
    slicesSvg = `<circle cx="${cx}" cy="${cy}" r="${r}" fill="${PIE_PALETTE[0]}" stroke="#ffffff" stroke-width="2"/><text x="${cx}" y="${cy + 5}" text-anchor="middle" font-size="14" font-family="Inter, sans-serif" font-weight="bold" fill="#ffffff">100%</text>`;
  } else {
    let angle = -Math.PI / 2;
    slicesSvg = items.map((it, i) => {
      const val = Number(it.value) || 0;
      const frac = val / total;
      const sweep = frac * Math.PI * 2;
      const endAngle = angle + sweep;
      const x1 = cx + r * Math.cos(angle);
      const y1 = cy + r * Math.sin(angle);
      const x2 = cx + r * Math.cos(endAngle);
      const y2 = cy + r * Math.sin(endAngle);
      const largeArc = sweep > Math.PI ? 1 : 0;
      const mid = angle + sweep / 2;
      const lx = cx + r * 0.65 * Math.cos(mid);
      const ly = cy + r * 0.65 * Math.sin(mid);
      const color = PIE_PALETTE[i % PIE_PALETTE.length];
      const pct = Math.round(frac * 100);
      angle = endAngle;
      return `
        <path d="M ${cx} ${cy} L ${x1.toFixed(2)} ${y1.toFixed(2)} A ${r} ${r} 0 ${largeArc} 1 ${x2.toFixed(2)} ${y2.toFixed(2)} Z" fill="${color}" stroke="#ffffff" stroke-width="2"/>
        ${pct >= 6 ? `<text x="${lx.toFixed(1)}" y="${(ly + 4).toFixed(1)}" text-anchor="middle" font-size="11.5" font-family="Inter, sans-serif" font-weight="bold" fill="#ffffff">${pct}%</text>` : ""}
      `;
    }).join("");
  }

  const legendStartY = Math.max(46, cy - (items.length * 30) / 2);
  const legendSvg = items.map((it, i) => {
    const val = Number(it.value) || 0;
    const pct = total > 0 ? ((val / total) * 100).toFixed(1) : "0.0";
    const y = legendStartY + i * 30;
    const color = PIE_PALETTE[i % PIE_PALETTE.length];
    return `
      <rect x="374" y="${y - 11}" width="14" height="14" rx="3" fill="${color}"/>
      <text x="396" y="${y}" font-size="12" font-family="Inter, sans-serif" fill="#0f172a">
        <tspan font-weight="bold">${esc(it.label)}</tspan>: ${val} (${pct}%)
      </text>
    `;
  }).join("");

  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}" style="width:100%; height:auto; display:block; max-width:${W}px; margin:0 auto;">
    <rect width="${W}" height="${H}" fill="#ffffff"/>
    ${slicesSvg}
    ${legendSvg}
    <text x="374" y="${Math.min(H - 18, legendStartY + items.length * 30 + 14)}" font-size="11.5" font-family="Inter, sans-serif" font-weight="bold" fill="#334155">Total: ${total} artículos</text>
  </svg>`;
}

function downloadChartBlockSVG(si) {
  const sub = STATE.document.sections[selectedSection].subSections[si];
  if (!sub || !sub.chartBlock) return;
  const fname = `grafica_${sub.id}_${sub.chartBlock.type}.svg`;
  downloadBlob(new Blob([generateChartBlockSVG(sub.chartBlock)], { type: "image/svg+xml" }), fname);
  setStatus(`✔ Descargado ${fname}`);
}

function downloadChartBlockPNG(si) {
  const sub = STATE.document.sections[selectedSection].subSections[si];
  if (!sub || !sub.chartBlock) return;
  const fname = `grafica_${sub.id}_${sub.chartBlock.type}.png`;
  const img = new Image();
  const url = URL.createObjectURL(new Blob([generateChartBlockSVG(sub.chartBlock)], { type: "image/svg+xml;charset=utf-8" }));
  img.onload = () => {
    const c = document.createElement("canvas"); c.width = 1440; c.height = 680;
    const ctx = c.getContext("2d"); ctx.fillStyle = "#ffffff"; ctx.fillRect(0, 0, c.width, c.height);
    ctx.drawImage(img, 0, 0, c.width, c.height); URL.revokeObjectURL(url);
    c.toBlob(b => { downloadBlob(b, fname); setStatus(`✔ Descargado ${fname}`); }, "image/png");
  };
  img.src = url;
}

/* ==================== SINCRONIZACIÓN DE RESPUESTAS EN SECCIÓN V CON TABLA 2 ==================== */
function getResearchQuestionsFromTable2() {
  const sections = (STATE && STATE.document && STATE.document.sections) ? STATE.document.sections : [];
  let rqTable = null;
  for (const sec of sections) {
    for (const t of (sec.tables || [])) {
      if (t.id === "tbl-2" || /tabla\s*2|preguntas\s+de\s+investigaci/i.test(t.caption || "")) {
        rqTable = t; break;
      }
    }
    if (rqTable) break;
    for (const sub of (sec.subSections || [])) {
      for (const t of (sub.tables || [])) {
        if (t.id === "tbl-2" || /tabla\s*2|preguntas\s+de\s+investigaci/i.test(t.caption || "")) {
          rqTable = t; break;
        }
      }
      if (rqTable) break;
    }
    if (rqTable) break;
  }
  if (!rqTable || !Array.isArray(rqTable.rows)) return [];
  return rqTable.rows
    .map((row, idx) => ({
      code: String((row && row[0]) || "").trim() || `RQ${idx + 1}`,
      description: String((row && row[1]) || "").trim()
    }))
    .filter(q => q.code || q.description);
}

function upgradeLegacySectionIV() {
  if (!STATE || !STATE.document || !Array.isArray(STATE.document.sections)) return;
  const secIV = STATE.document.sections.find(s => s.code === "IV" || s.id === "sec-4");
  if (!secIV || !Array.isArray(secIV.subSections)) return;
  const sub4b = secIV.subSections.find(s => s.id === "sub-4b" || /SNOWBALLING|SEGUNDA\s+FASE/i.test(s.title || ""));
  if (sub4b && !sub4b.slrExecutionSummary) {
    sub4b.slrExecutionSummary = {
      title: "FIGURA 3. Resumen de la ejecución de la SLR, mostrando el número de artículos obtenidos en cada fase.",
      accentColor: "#2563eb",
      rows: [],
      referenceReview: 245,
      secondPhaseRelevant: 15
    };
    syncSLRExecutionDatabases(sub4b.slrExecutionSummary);
  }
}

function upgradeLegacySectionV() {
  upgradeLegacySectionIV();
  if (!STATE || !STATE.document || !Array.isArray(STATE.document.sections)) return;
  const secV = STATE.document.sections.find(s => s.code === "V" || s.id === "sec-5");
  if (!secV || !Array.isArray(secV.subSections)) return;
  const combinedIdx = secV.subSections.findIndex(s => /AÑO\s+Y\s+TIPO\s+DE\s+PUBLICACI/i.test(s.title || ""));
  if (combinedIdx >= 0) {
    const oldSub = secV.subSections[combinedIdx];
    const subYear = {
      id: "sub-5a",
      code: "A.",
      title: "TRABAJOS RELEVANTES POR AÑO",
      guidanceHint: "Redacta el análisis temporal y edita la tabla de datos inferior para generar la gráfica de barras (la tabla no se muestra en el documento).",
      body: oldSub.body || "",
      tables: oldSub.tables || [],
      figures: oldSub.figures || [],
      chartBlock: {
        type: "bar",
        tableTitle: "Tabla de datos: Trabajos relevantes por año de publicación (no visible en el documento)",
        title: "FIGURA 3. Número de artículos relevantes por año de publicación.",
        labelHeader: "Año",
        valueHeader: "Número de artículos",
        accentColor: "#2563eb",
        items: [
          { label: "2014", value: 6 }, { label: "2015", value: 9 }, { label: "2016", value: 12 },
          { label: "2017", value: 15 }, { label: "2018", value: 19 }, { label: "2019", value: 17 }, { label: "2020", value: 19 }
        ]
      }
    };
    const subType = {
      id: "sub-5b",
      code: "B.",
      title: "TRABAJOS RELEVANTES TIPO DE PUBLICACIÓN",
      guidanceHint: "Describe la distribución por tipo de publicación y edita la tabla | Tipo de publicación | Total | para generar la gráfica de pastel (la tabla no se muestra en el documento).",
      body: "En cuanto al tipo de publicación, predominan los artículos de revista, seguidos por actas de congresos y capítulos de libro.",
      tables: [],
      figures: [],
      chartBlock: {
        type: "pie",
        tableTitle: "Tabla de datos: Trabajos relevantes por tipo de publicación (no visible en el documento)",
        title: "FIGURA 4. Distribución de artículos relevantes por tipo de publicación.",
        labelHeader: "Tipo de publicación",
        valueHeader: "Total",
        accentColor: "#2563eb",
        items: [
          { label: "Revista científica", value: 57 }, { label: "Congreso internacional", value: 24 },
          { label: "Libro / Capítulo", value: 13 }, { label: "Otros / Reportes", value: 3 }
        ]
      }
    };
    secV.subSections.splice(combinedIdx, 1, subYear, subType);
  }
}

function syncRQResultSections(rerender = false) {
  upgradeLegacySectionV();
  if (!STATE || !STATE.document || !Array.isArray(STATE.document.sections)) return;
  const rqs = getResearchQuestionsFromTable2();
  if (rqs.length === 0) return;
  const secV = STATE.document.sections.find(s => s.code === "V" || s.id === "sec-5");
  if (!secV) return;

  const existing = secV.subSections || [];
  const baseSubs = existing.filter(s => !s.rqCode && !/^RESPUESTAS?\s+A\s+RQ/i.test(s.title || ""));
  const oldByCode = {};
  for (const s of existing) {
    if (s.rqCode) oldByCode[s.rqCode.toUpperCase()] = s;
  }

  const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
  const rqSubs = rqs.map((q, idx) => {
    const key = q.code.toUpperCase();
    const prev = oldByCode[key];
    const letterIdx = baseSubs.length + idx;
    const codeLabel = letterIdx < letters.length ? `${letters[letterIdx]}.` : `${letterIdx + 1}.`;
    return {
      id: prev ? prev.id : `sub-5-${q.code.toLowerCase().replace(/[^a-z0-9]/g, "")}-${idx + 1}`,
      code: codeLabel,
      title: `RESPUESTA A ${q.code}`,
      guidanceHint: q.description ? `${q.code}: ${q.description}` : `Redacta los hallazgos y evidencia que responden a ${q.code}.`,
      body: prev ? prev.body : "",
      tables: prev ? (prev.tables || []) : [],
      figures: prev ? (prev.figures || []) : [],
      rqCode: q.code
    };
  });

  secV.subSections = [...baseSubs, ...rqSubs];
  syncRQDiscussionSections(false);
  if (rerender) {
    renderEditor();
    setStatus(`✔ Sección V sincronizada con ${rqs.length} pregunta(s) de TABLA 2.`);
  }
}

function syncRQDiscussionSections(rerender = false) {
  if (!STATE || !STATE.document || !Array.isArray(STATE.document.sections)) return;
  const rqs = getResearchQuestionsFromTable2();
  const secVI = STATE.document.sections.find(s => s.code === "VI" || s.id === "sec-6");
  if (!secVI) return;

  if (/^DISCUSI[ÓO]N\s+Y\s+AMENAZAS/i.test(secVI.title || "")) {
    secVI.title = "DISCUSIÓN DE LOS HALLAZGOS DEL ESTADO DEL ARTE";
  }

  const existing = secVI.subSections || [];
  const oldByCode = {};
  for (const s of existing) {
    if (s.rqCode) oldByCode[s.rqCode.toUpperCase()] = s;
  }

  const findSub = (id, titleRe) => existing.find(s => s.id === id || titleRe.test(s.title || ""));
  const oldThreats = findSub("sub-6-threats", /^AMENAZAS\s+A\s+LA\s+VALIDEZ$/i) || findSub("sub-6a", /^AMENAZAS\s+A\s+LA\s+VALIDEZ$/i);
  const oldT1 = findSub("sub-6-threats-1", /^ESTRATEGIA\s+DE\s+B[ÚU]SQUEDA$/i);
  const oldT2 = findSub("sub-6-threats-2", /^SELECCI[ÓO]N\s+DE\s+ESTUDIOS$/i);
  const oldT3 = findSub("sub-6-threats-3", /^EXTRACCI[ÓO]N\s+DE\s+DATOS$/i);

  const reservedIds = new Set([
    oldThreats && oldThreats.id,
    oldT1 && oldT1.id,
    oldT2 && oldT2.id,
    oldT3 && oldT3.id
  ].filter(Boolean));
  const customSubs = existing.filter(s => !s.rqCode && !reservedIds.has(s.id) && !/^HALLAZGOS\s+RELACIONADOS\s+CON\s+RQ/i.test(s.title || ""));

  const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
  const rqSubs = rqs.map((q, idx) => {
    const key = q.code.toUpperCase();
    const prev = oldByCode[key];
    const codeLabel = idx < letters.length ? `${letters[idx]}.` : `${idx + 1}.`;
    return {
      id: prev ? prev.id : `sub-6-${q.code.toLowerCase().replace(/[^a-z0-9]/g, "")}-${idx + 1}`,
      code: codeLabel,
      title: `HALLAZGOS RELACIONADOS CON ${q.code}`,
      guidanceHint: q.description ? `${q.code}: ${q.description}` : `Discute los hallazgos del estado del arte relacionados con ${q.code}.`,
      body: prev ? prev.body : "",
      tables: prev ? (prev.tables || []) : [],
      figures: prev ? (prev.figures || []) : [],
      rqCode: q.code
    };
  });

  const threatsIdx = rqSubs.length;
  const threatsCode = threatsIdx < letters.length ? `${letters[threatsIdx]}.` : `${threatsIdx + 1}.`;

  const threatsMain = {
    id: "sub-6-threats",
    code: threatsCode,
    title: "AMENAZAS A LA VALIDEZ",
    guidanceHint: "Introduce las amenazas a la validez de la revisión y detalla cada una en las subsecciones 1), 2) y 3).",
    body: oldThreats ? oldThreats.body : "Con el fin de garantizar el rigor metodológico, se identificaron y mitigaron las amenazas a la validez en la estrategia de búsqueda, selección de estudios y extracción de datos.",
    tables: oldThreats ? (oldThreats.tables || []) : [],
    figures: oldThreats ? (oldThreats.figures || []) : []
  };
  const threat1 = {
    id: "sub-6-threats-1",
    code: "1)",
    title: "ESTRATEGIA DE BÚSQUEDA",
    guidanceHint: "Amenazas y mitigación respecto a palabras clave, cadena booleana y bases de datos.",
    body: oldT1 ? oldT1.body : "",
    tables: oldT1 ? (oldT1.tables || []) : [],
    figures: oldT1 ? (oldT1.figures || []) : []
  };
  const threat2 = {
    id: "sub-6-threats-2",
    code: "2)",
    title: "SELECCIÓN DE ESTUDIOS",
    guidanceHint: "Amenazas y mitigación respecto a criterios de exclusión (E1–E4), revisión por pares y Kappa de Cohen.",
    body: oldT2 ? oldT2.body : "",
    tables: oldT2 ? (oldT2.tables || []) : [],
    figures: oldT2 ? (oldT2.figures || []) : []
  };
  const threat3 = {
    id: "sub-6-threats-3",
    code: "3)",
    title: "EXTRACCIÓN DE DATOS",
    guidanceHint: "Amenazas y mitigación respecto al formulario de extracción y verificación cruzada entre autores.",
    body: oldT3 ? oldT3.body : "",
    tables: oldT3 ? (oldT3.tables || []) : [],
    figures: oldT3 ? (oldT3.figures || []) : []
  };

  secVI.subSections = [...rqSubs, threatsMain, threat1, threat2, threat3, ...customSubs];
  if (rerender) {
    renderEditor();
    setStatus(`✔ Sección VI sincronizada con ${rqs.length} pregunta(s) de TABLA 2 (Amenazas: ${threatsCode}).`);
  }
}

function renderSLRDiagramGenerator(sub, si) {
  return `
    <div style="margin-top:12px; padding:10px; border:1px solid var(--accent); border-radius:10px; background:var(--bg-card);">
      <div style="display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:6px;">
        <strong style="font-size:12.5px;">🖼 Generador Automático FIGURA 1 (Procedimiento de Búsqueda SLR — estilo plantilla)</strong>
        <div style="display:flex; gap:6px;">
          <button class="btn btn-sm" onclick="updateSLRDiagramLive()">🔄 Actualizar desde Protocolo</button>
          <button class="btn btn-sm btn-primary" onclick="downloadSLRDiagramSVG()">⬇ SVG</button>
          <button class="btn btn-sm btn-primary" onclick="downloadSLRDiagramPNG()">⬇ PNG</button>
        </div>
      </div>
      <div style="font-size:11px; color:var(--text-muted); margin-top:4px;">Generado automáticamente a partir de tus Bases de Datos, Cadena de Búsqueda y la <strong>TABLA 3 (Criterios de exclusión)</strong>.</div>
      <div class="slr-diagram-box" id="slr-diagram-live-host">${generateSLRDiagramSVG()}</div>
    </div>
  `;
}

function getExclusionCriteriaFromTable3() {
  const sections = (STATE && STATE.document && STATE.document.sections) ? STATE.document.sections : [];
  let exclTable = null;
  for (const sec of sections) {
    for (const t of (sec.tables || [])) {
      if (t.id === "tbl-excl" || /tabla\s*3|criterios\s+de\s+exclusi/i.test(t.caption || "")) {
        exclTable = t; break;
      }
    }
    if (exclTable) break;
    for (const sub of (sec.subSections || [])) {
      for (const t of (sub.tables || [])) {
        if (t.id === "tbl-excl" || /tabla\s*3|criterios\s+de\s+exclusi/i.test(t.caption || "")) {
          exclTable = t; break;
        }
      }
      if (exclTable) break;
    }
    if (exclTable) break;
  }
  if (exclTable && Array.isArray(exclTable.rows)) {
    const parsed = exclTable.rows
      .map((row, idx) => ({
        code: String((row && row[0]) || "").trim() || `E${idx + 1}`,
        description: String((row && row[1]) || "").trim(),
        phase: String((row && row[2]) || "").trim()
      }))
      .filter(c => c.code || c.description);
    if (parsed.length > 0) return parsed;
  }
  return (STATE.protocol.criteria || []).filter(c => !c.isInclusion);
}

function generateSLRDiagramSVG() {
  const dbs = (STATE.protocol.databases || []).map(d => d.name).slice(0, 7);
  const excl = getExclusionCriteriaFromTable3();
  let queryText = STATE.protocol.booleanQuery || "";
  const meth = STATE.document.sections.find(s => s.code === "III");
  if (meth) {
    const b1 = (meth.subSections || []).find(s => s.searchStrategy);
    if (b1 && b1.searchStrategy) {
      if (b1.searchStrategy.mode === "per_rq" && b1.searchStrategy.perRqRows.length > 0) {
        queryText = b1.searchStrategy.perRqRows.map(r => `${r.rqCode}: ${r.query}`).join(" | ");
      } else if (b1.searchStrategy.masterQuery) {
        queryText = b1.searchStrategy.masterQuery;
      }
    }
  }
  const qLines = wrapSvgText(queryText, 30).slice(0, 8);
  const dbSvg = dbs.map((name, i) => {
    const y = 26 + i * 33;
    return `
      <ellipse cx="64" cy="${y + 22}" rx="46" ry="7" fill="#ffffff" stroke="#334155" stroke-width="1.3"/>
      <rect x="18" y="${y + 6}" width="92" height="16" fill="#ffffff"/>
      <line x1="18" y1="${y + 6}" x2="18" y2="${y + 22}" stroke="#334155" stroke-width="1.3"/>
      <line x1="110" y1="${y + 6}" x2="110" y2="${y + 22}" stroke="#334155" stroke-width="1.3"/>
      <ellipse cx="64" cy="${y + 6}" rx="46" ry="7" fill="#f8fafc" stroke="#334155" stroke-width="1.3"/>
      <text x="64" y="${y + 20}" text-anchor="middle" font-size="10.5" font-family="Inter, sans-serif" fill="#0f172a">${esc(name)}</text>
    `;
  }).join("");

  let curY = 114;
  const exclSvg = excl.map((c) => {
    const desc = wrapSvgText(c.description, 44).slice(0, 2);
    const y = curY;
    curY += (desc.length > 1 ? 34 : 22);
    const codeLabel = c.code.endsWith(".") ? c.code : `${c.code}.`;
    return `
      <text x="392" y="${y}" font-size="10.5" font-family="Inter, sans-serif" fill="#0f172a">
        <tspan font-weight="bold">${esc(codeLabel)}</tspan> ${esc(desc[0] || "")}
      </text>
      ${desc[1] ? `<text x="412" y="${y + 13}" font-size="10.5" font-family="Inter, sans-serif" fill="#0f172a">${esc(desc[1])}</text>` : ""}
    `;
  }).join("");

  const exclBoxH = Math.max(172, (curY - 88) + 12);
  const svgH = Math.max(278, 88 + exclBoxH + 18);

  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 ${svgH}" style="width:100%; height:auto; display:block; max-width:900px; margin:0 auto;">
    <rect width="900" height="${svgH}" fill="#ffffff"/>
    <!-- Cilindros de Bases de Datos -->
    ${dbSvg}
    <!-- Llave derecha de bases de datos -->
    <path d="M118 28 Q130 28 130 44 L130 124 Q130 138 142 138 Q130 138 130 152 L130 232 Q130 248 118 248" fill="none" stroke="#334155" stroke-width="1.5"/>
    <line x1="142" y1="138" x2="152" y2="138" stroke="#334155" stroke-width="1.5"/>
    <line x1="152" y1="44" x2="152" y2="138" stroke="#334155" stroke-width="1.5"/>
    <line x1="152" y1="44" x2="164" y2="44" stroke="#334155" stroke-width="1.5" marker-end="url(#arr)"/>
    <defs><marker id="arr" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path d="M 0 1 L 10 5 L 0 9 z" fill="#334155"/></marker></defs>

    <!-- Paso 1: Search Query -->
    <rect x="166" y="22" width="166" height="44" rx="14" fill="#dbeafe" stroke="#1e40af" stroke-width="1.5"/>
    <circle cx="188" cy="44" r="11" fill="#ffffff" stroke="#1e40af" stroke-width="1.5"/>
    <text x="188" y="48" text-anchor="middle" font-size="11" font-weight="bold" fill="#1e40af">1</text>
    <text x="255" y="48" text-anchor="middle" font-size="12" font-weight="bold" fill="#0f172a">Search Query</text>
    <line x1="332" y1="44" x2="364" y2="44" stroke="#334155" stroke-width="1.5" marker-end="url(#arr)"/>

    <!-- Caja Cadena Booleana -->
    <rect x="166" y="88" width="194" height="${exclBoxH}" rx="10" fill="#ffffff" stroke="#475569" stroke-width="1.3"/>
    <text x="342" y="106" text-anchor="middle" font-size="13">🔍</text>
    <line x1="248" y1="66" x2="248" y2="86" stroke="#334155" stroke-width="1.3" marker-end="url(#arr)"/>
    ${qLines.map((ln, idx) => `<text x="260" y="${124 + idx * 16}" text-anchor="middle" font-size="9.5" font-family="monospace" fill="#1e293b">${esc(ln)}</text>`).join("")}

    <!-- Paso 2: Title & Abstract -->
    <rect x="368" y="22" width="162" height="44" rx="14" fill="#dbeafe" stroke="#1e40af" stroke-width="1.5"/>
    <circle cx="388" cy="44" r="11" fill="#ffffff" stroke="#1e40af" stroke-width="1.5"/>
    <text x="388" y="48" text-anchor="middle" font-size="11" font-weight="bold" fill="#1e40af">2</text>
    <text x="458" y="48" text-anchor="middle" font-size="11.5" font-weight="bold" fill="#0f172a">Title &amp; Abstract</text>
    <line x1="530" y1="44" x2="558" y2="44" stroke="#334155" stroke-width="1.5" marker-end="url(#arr)"/>

    <!-- Paso 3: Full Text Review -->
    <rect x="562" y="22" width="154" height="44" rx="14" fill="#dbeafe" stroke="#1e40af" stroke-width="1.5"/>
    <circle cx="582" cy="44" r="11" fill="#ffffff" stroke="#1e40af" stroke-width="1.5"/>
    <text x="582" y="48" text-anchor="middle" font-size="11" font-weight="bold" fill="#1e40af">3</text>
    <text x="649" y="48" text-anchor="middle" font-size="11.5" font-weight="bold" fill="#0f172a">Full Text Review</text>
    <line x1="716" y1="44" x2="736" y2="44" stroke="#334155" stroke-width="1.5" marker-end="url(#arr)"/>

    <!-- Caja Criterios de Exclusión (sincronizada con TABLA 3) -->
    <rect x="378" y="88" width="338" height="${exclBoxH}" rx="10" fill="#ffffff" stroke="#475569" stroke-width="1.3"/>
    <text x="700" y="106" text-anchor="middle" font-size="13" fill="#b91c1c">⊘</text>
    <line x1="450" y1="66" x2="450" y2="86" stroke="#334155" stroke-width="1.3" marker-end="url(#arr)"/>
    <line x1="638" y1="66" x2="638" y2="86" stroke="#334155" stroke-width="1.3" marker-end="url(#arr)"/>
    ${exclSvg}

    <!-- Derecha: Relevant Papers -> Reference Review -> Final Papers -->
    <rect x="748" y="18" width="136" height="44" rx="6" fill="#f8fafc" stroke="#334155" stroke-width="1.4"/>
    <rect x="742" y="24" width="136" height="44" rx="6" fill="#ffffff" stroke="#334155" stroke-width="1.4"/>
    <text x="810" y="50" text-anchor="middle" font-size="11.5" font-weight="bold" fill="#0f172a">Relevant Papers</text>
    <line x1="810" y1="68" x2="810" y2="112" stroke="#334155" stroke-width="1.5" marker-end="url(#arr)"/>

    <rect x="742" y="116" width="140" height="48" rx="14" fill="#dbeafe" stroke="#1e40af" stroke-width="1.5"/>
    <circle cx="762" cy="140" r="11" fill="#ffffff" stroke="#1e40af" stroke-width="1.5"/>
    <text x="762" y="144" text-anchor="middle" font-size="11" font-weight="bold" fill="#1e40af">4</text>
    <text x="826" y="144" text-anchor="middle" font-size="11" font-weight="bold" fill="#0f172a">Reference Review</text>
    <line x1="810" y1="164" x2="810" y2="206" stroke="#334155" stroke-width="1.5" marker-end="url(#arr)"/>

    <rect x="748" y="210" width="136" height="44" rx="6" fill="#f8fafc" stroke="#334155" stroke-width="1.4"/>
    <rect x="742" y="216" width="136" height="44" rx="6" fill="#d1fae5" stroke="#059669" stroke-width="1.5"/>
    <text x="810" y="242" text-anchor="middle" font-size="12" font-weight="bold" fill="#065f46">Final Papers</text>
  </svg>`;
}

function wrapSvgText(str, maxLen) {
  const words = String(str || "").split(/\s+/);
  const lines = [];
  let cur = "";
  for (const w of words) {
    if ((cur + " " + w).trim().length > maxLen && cur) { lines.push(cur); cur = w; }
    else { cur = (cur + " " + w).trim(); }
  }
  if (cur) lines.push(cur);
  return lines;
}
function updateSLRDiagramLive() {
  const host = document.getElementById("slr-diagram-live-host");
  if (host) host.innerHTML = generateSLRDiagramSVG();
}
function downloadSLRDiagramSVG() {
  downloadBlob(new Blob([generateSLRDiagramSVG()], { type: "image/svg+xml" }), "figura1_procedimiento_slr.svg");
  setStatus("✔ Descargado figura1_procedimiento_slr.svg");
}
function downloadSLRDiagramPNG() {
  const svgStr = generateSLRDiagramSVG();
  const vb = svgStr.match(/viewBox="0 0 (\d+) (\d+)"/);
  const vw = vb ? parseInt(vb[1], 10) : 900;
  const vh = vb ? parseInt(vb[2], 10) : 278;
  const img = new Image();
  const blob = new Blob([svgStr], { type: "image/svg+xml;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  img.onload = () => {
    const c = document.createElement("canvas");
    c.width = vw * 2; c.height = vh * 2;
    const ctx = c.getContext("2d");
    ctx.fillStyle = "#ffffff"; ctx.fillRect(0, 0, c.width, c.height);
    ctx.drawImage(img, 0, 0, c.width, c.height);
    URL.revokeObjectURL(url);
    c.toBlob(b => { downloadBlob(b, "figura1_procedimiento_slr.png"); setStatus("✔ Descargado figura1_procedimiento_slr.png"); }, "image/png");
  };
  img.src = url;
}

function setSearchMode(si, mode) {
  STATE.document.sections[selectedSection].subSections[si].searchStrategy.mode = mode;
  renderEditor();
}
function addSearchRQRow(si) {
  const rows = STATE.document.sections[selectedSection].subSections[si].searchStrategy.perRqRows;
  rows.push({ rqCode: `RQ${rows.length + 1}`, database: "Scopus / IEEE", query: "" });
  renderEditor();
}
function insertSubCitation(si) {
  const idx = parseInt(document.getElementById(`sub-cite-${si}`).value, 10);
  const r = STATE.references[idx]; if (!r) return;
  const tok = STATE.citationStyle === "APA 7" || STATE.citationStyle === "Chicago"
    ? ` (${(r.authors[0] || "Anon").split(" ").pop()}, ${r.year})`
    : STATE.citationStyle === "Vancouver" ? ` (${idx + 1})` : ` [${idx + 1}]`;
  STATE.document.sections[selectedSection].subSections[si].body += tok;
  renderEditor(); refreshAnalysis();
}
function addTableToSub(si) {
  const sub = STATE.document.sections[selectedSection].subSections[si];
  sub.tables = sub.tables || [];
  sub.tables.push({ id: "st-" + Date.now(), caption: `TABLA ${sub.tables.length + 1}. Nueva tabla.`, headers: ["Columna 1", "Columna 2"], rows: [["", ""]] });
  renderEditor(); refreshAnalysis();
}
function addSubSection() {
  const code = document.getElementById("new-sub-code").value.trim() || "X.";
  const title = document.getElementById("new-sub-title").value.trim();
  if (!title) return;
  const sec = STATE.document.sections[selectedSection];
  sec.subSections = sec.subSections || [];
  sec.subSections.push({ id: "sub-" + Date.now(), code, title: title.toUpperCase(), guidanceHint: "", body: "", tables: [], figures: [] });
  renderEditor();
}

function renderSectionTables(container, subIdx) {
  if (!container.tables || container.tables.length === 0) return "";
  const targetExpr = subIdx < 0 ? `STATE.document.sections[selectedSection]` : `STATE.document.sections[selectedSection].subSections[${subIdx}]`;
  return `<h3 style="margin-top:12px;">📊 Tablas (${container.tables.length})</h3>` + container.tables.map((t, ti) => `
    <div style="border:1px solid var(--border); border-radius:9px; padding:8px; margin-bottom:8px; background:var(--bg-card);">
      <div style="display:flex; gap:6px; align-items:center; margin-bottom:6px;">
        <input type="text" value="${esc(t.caption)}" style="flex:1" oninput="${targetExpr}.tables[${ti}].caption=this.value" />
        <button class="btn btn-sm" onclick="addTableRowAt(${subIdx}, ${ti})">+ Fila</button>
        <button class="btn btn-sm" onclick="addTableColAt(${subIdx}, ${ti})">+ Col</button>
      </div>
      <table class="data-table">
        <tr>${t.headers.map((h, ci) => `<th><input type="text" value="${esc(h)}" style="width:100%" oninput="${targetExpr}.tables[${ti}].headers[${ci}]=this.value" /></th>`).join("")}</tr>
        ${t.rows.map((row, ri) => `<tr>${row.map((cell, ci) => `<td><input type="text" value="${esc(cell)}" style="width:100%" oninput="${targetExpr}.tables[${ti}].rows[${ri}][${ci}]=this.value; updateSLRDiagramLive(); syncRQResultSections(false); refreshAnalysis()" /></td>`).join("")}</tr>`).join("")}
      </table>
    </div>
  `).join("");
}

function renderSectionFigures(container, subIdx) {
  if (!container.figures || container.figures.length === 0) return "";
  const targetExpr = subIdx < 0 ? `STATE.document.sections[selectedSection]` : `STATE.document.sections[selectedSection].subSections[${subIdx}]`;
  return `<h3 style="margin-top:10px;">🖼 Figuras (${container.figures.length})</h3>` + container.figures.map((f, fi) => `
    <div style="display:flex; gap:6px; margin-bottom:6px; align-items:center; flex-wrap:wrap;">
      <span class="badge badge-Baja">${f.isSlrDiagram ? "SLR Auto" : f.isExcalidraw ? "Excalidraw" : "Imagen"}</span>
      <input type="text" value="${esc(f.caption)}" style="flex:2; min-width:160px;" oninput="${targetExpr}.figures[${fi}].caption=this.value" />
      <input type="text" value="${esc(f.filePath)}" style="flex:1; min-width:130px;" oninput="${targetExpr}.figures[${fi}].filePath=this.value" />
      <label class="btn btn-sm" style="cursor:pointer;">📎 Subir imagen<input type="file" accept="image/png,image/jpeg,image/webp" style="display:none" onchange="uploadFigureImage(${subIdx}, ${fi}, event)"/></label>
      ${f.dataUrl ? `<span class="cite-ok">✔ Lista</span>` : ""}
    </div>
  `).join("");
}

function uploadFigureImage(subIdx, fi, ev) {
  const file = ev.target.files[0]; if (!file) return;
  const reader = new FileReader();
  reader.onload = () => {
    const host = subIdx < 0 ? STATE.document.sections[selectedSection] : STATE.document.sections[selectedSection].subSections[subIdx];
    host.figures[fi].dataUrl = reader.result;
    host.figures[fi].filePath = "images/" + file.name;
    renderEditor();
    setStatus(`✔ Imagen '${file.name}' cargada para exportación (PDF/Word/Markdown).`);
  };
  reader.readAsDataURL(file);
}

function renderStatsAndLinter() {
  const s = STATE.stats;
  document.getElementById("stats-box").innerHTML = `
    Palabras totales: <strong>${s.totalWords}</strong><br/>
    Resumen: <strong>${s.abstractWords}</strong> palabras<br/>
    Citas en texto: <strong>${s.inlineCitations}</strong><br/>
    Tablas: <strong>${s.totalTables}</strong> · Figuras: <strong>${s.totalFigures}</strong>
  `;
  const sugs = STATE.suggestions || [];
  document.getElementById("sug-count").textContent = sugs.length;
  const host = document.getElementById("suggestions-list");
  if (sugs.length === 0) {
    host.innerHTML = `<div style="color:var(--success); font-size:12px;">✔ Sin observaciones críticas en el manuscrito.</div>`;
    return;
  }
  host.innerHTML = sugs.map((sg, idx) => `
    <div class="sug-item sug-${sg.severity}">
      <div style="display:flex; justify-content:space-between; margin-bottom:4px;">
        <strong>${esc(sg.sectionLabel)}</strong>
        ${sg.sectionIndex >= 0 ? `<button class="btn btn-sm" onclick="selectSection(${sg.sectionIndex})">Ir</button>` : ""}
      </div>
      <div>${esc(sg.message)}</div>
      ${sg.quickFixFrom ? `<button class="btn btn-sm btn-primary" style="margin-top:6px" onclick="applyQuickFix(${idx})">✨ Corregir → "${esc(sg.quickFixTo)}"</button>` : ""}
    </div>
  `).join("");
}

function selectSection(idx) {
  selectedSection = idx;
  const sec = STATE && STATE.document && STATE.document.sections[idx];
  if (sec && sec.code === "IV") upgradeLegacySectionIV();
  if (sec && sec.code === "V") syncRQResultSections(false);
  if (sec && sec.code === "VI") syncRQDiscussionSections(false);
  renderEditor();
}
function appendText(txt) {
  const sec = STATE.document.sections[selectedSection];
  sec.body += txt;
  renderEditor();
  refreshAnalysis();
}
function insertSelectedCitation() {
  const idx = parseInt(document.getElementById("cite-select").value, 10);
  const r = STATE.references[idx];
  if (!r) return;
  const token = STATE.citationStyle === "APA 7" || STATE.citationStyle === "Chicago"
    ? ` (${(r.authors[0] || "Anon").split(" ").pop()}, ${r.year})`
    : STATE.citationStyle === "Vancouver" ? ` (${idx + 1})` : ` [${idx + 1}]`;
  appendText(token);
}
function addTableToSection() {
  const sec = STATE.document.sections[selectedSection];
  sec.tables.push({ id: "t-" + Date.now(), caption: `TABLA ${sec.tables.length + 1}. Resumen comparativo.`, headers: ["Estudio", "Enfoque", "Hallazgo"], rows: [["", "", ""]] });
  renderEditor(); refreshAnalysis();
}
function addTableRowAt(subIdx, ti) {
  const host = subIdx < 0 ? STATE.document.sections[selectedSection] : STATE.document.sections[selectedSection].subSections[subIdx];
  const t = host.tables[ti];
  t.rows.push(t.headers.map(() => ""));
  syncRQResultSections(false);
  renderEditor();
}
function addTableColAt(subIdx, ti) {
  const host = subIdx < 0 ? STATE.document.sections[selectedSection] : STATE.document.sections[selectedSection].subSections[subIdx];
  const t = host.tables[ti];
  t.headers.push("Columna");
  t.rows.forEach(r => r.push(""));
  renderEditor();
}
function addFigureToSection() {
  const sec = STATE.document.sections[selectedSection];
  sec.figures.push({ id: "f-" + Date.now(), caption: `FIGURA ${sec.figures.length + 1}. Nueva figura.`, filePath: "imagenes/figura.png", isExcalidraw: false });
  renderEditor(); refreshAnalysis();
}
function addAuthor() {
  STATE.document.authors.push({ id: "a-" + Date.now(), name: "Nuevo Coautor", affiliation: "Universidad", email: "", orcid: "", isCorresponding: false, biography: "" });
  renderEditor();
}
function addSection() {
  const code = document.getElementById("new-sec-code").value.trim() || `${STATE.document.sections.length + 1}`;
  const title = document.getElementById("new-sec-title").value.trim();
  if (!title) return;
  STATE.document.sections.push({ id: "s-" + Date.now(), code, title: title.toUpperCase(), guidanceHint: "Sección personalizada.", body: "", tables: [], figures: [] });
  document.getElementById("new-sec-code").value = "";
  document.getElementById("new-sec-title").value = "";
  selectedSection = STATE.document.sections.length - 1;
  renderEditor();
}
function applyQuickFix(i) {
  const sg = STATE.suggestions[i];
  if (!sg || sg.sectionIndex < 0) return;
  const sec = STATE.document.sections[sg.sectionIndex];
  const re = new RegExp(sg.quickFixFrom.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"), "i");
  sec.body = sec.body.replace(re, sg.quickFixTo);
  renderEditor(); refreshAnalysis();
}
function replaceAllDocument() {
  const needle = document.getElementById("find-input").value;
  const repl = document.getElementById("replace-input").value;
  if (!needle) return;
  let count = 0;
  const re = new RegExp(needle.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"), "gi");
  const sub = (s) => { const m = s.match(re); if (m) count += m.length; return s.replace(re, repl); };
  STATE.document.title = sub(STATE.document.title);
  STATE.document.abstractText = sub(STATE.document.abstractText);
  STATE.document.sections.forEach(sec => sec.body = sub(sec.body));
  document.getElementById("find-feedback").textContent = `${count} reemplazo(s).`;
  renderEditor(); refreshAnalysis();
}

/* ==================== PROTOCOLO DOCTORAL + PRISMA ZOOM ==================== */
function setPrismaZoom(v) {
  prismaZoom = Math.max(60, Math.min(200, v));
  document.getElementById("prisma-zoom-label").textContent = prismaZoom + "%";
  document.getElementById("prisma-svg-host").style.transform = `scale(${prismaZoom / 100})`;
}
function adjustPrismaZoom(d) { setPrismaZoom(prismaZoom + d); }

function renderProtocol() {
  const p = STATE.protocol;
  document.getElementById("proto-method-pills").innerHTML = PROTOCOL_METHODS.map(m =>
    `<button class="pill-btn ${p.methodology === m ? "active" : ""}" onclick="STATE.protocol.methodology='${m}'; renderProtocol()">${m}</button>`
  ).join("");

  document.getElementById("protocol-left").innerHTML = `
    <h3>1. Marco PICOC y Preguntas RQ</h3>
    <div style="display:grid; gap:6px; margin-bottom:10px;">
      <input type="text" value="${esc(p.picoc.population)}" placeholder="Población" oninput="STATE.protocol.picoc.population=this.value" />
      <input type="text" value="${esc(p.picoc.intervention)}" placeholder="Intervención" oninput="STATE.protocol.picoc.intervention=this.value" />
      <input type="text" value="${esc(p.picoc.comparison)}" placeholder="Comparación" oninput="STATE.protocol.picoc.comparison=this.value" />
      <input type="text" value="${esc(p.picoc.outcome)}" placeholder="Resultados" oninput="STATE.protocol.picoc.outcome=this.value" />
    </div>
    ${p.researchQuestions.map((rq, i) => `
      <div style="display:flex; gap:6px; margin-bottom:5px; align-items:center;">
        <strong>${rq.code}</strong>
        <input type="text" value="${esc(rq.question)}" style="flex:1" oninput="STATE.protocol.researchQuestions[${i}].question=this.value" />
      </div>
    `).join("")}
    <h3 style="margin-top:12px;">2. Cadena Booleana y Bases de Datos</h3>
    <textarea rows="3" oninput="STATE.protocol.booleanQuery=this.value">${esc(p.booleanQuery)}</textarea>
    <table class="data-table">
      <tr><th>Base de Datos</th><th>Identificados</th><th>Seleccionados</th></tr>
      ${p.databases.map((db, i) => `<tr><td>${db.name}</td><td><input type="number" style="width:80px" value="${db.identified}" oninput="STATE.protocol.databases[${i}].identified=+this.value" /></td><td><input type="number" style="width:70px" value="${db.selected}" oninput="STATE.protocol.databases[${i}].selected=+this.value" /></td></tr>`).join("")}
    </table>
    <h3 style="margin-top:12px;">3. Criterios de Inclusión / Exclusión</h3>
    ${p.criteria.map((c, i) => `<div style="font-size:12px; margin-bottom:4px;">${c.isInclusion ? "✅" : "⛔"} <strong>${c.code}:</strong> ${esc(c.description)} ${!c.isInclusion ? `(Excl: ${c.excludedCount})` : ""}</div>`).join("")}
  `;

  const pr = p.prisma;
  const afterDup = Math.max(0, pr.identifiedDatabases - pr.duplicatesRemoved);
  const fullText = Math.max(0, afterDup - pr.excludedTitleAbstract);
  const inc1 = Math.max(0, fullText - pr.excludedFullText);
  const finalTotal = inc1 + pr.addedBySnowballing;

  document.getElementById("prisma-inputs").innerHTML = `
    <label>Identificados <input type="number" style="width:72px" value="${pr.identifiedDatabases}" oninput="STATE.protocol.prisma.identifiedDatabases=+this.value; renderProtocol()"/></label>
    <label>Duplicados/E1 <input type="number" style="width:68px" value="${pr.duplicatesRemoved}" oninput="STATE.protocol.prisma.duplicatesRemoved=+this.value; renderProtocol()"/></label>
    <label>Excl. Título/Res <input type="number" style="width:72px" value="${pr.excludedTitleAbstract}" oninput="STATE.protocol.prisma.excludedTitleAbstract=+this.value; renderProtocol()"/></label>
    <label>Excl. Texto Comp <input type="number" style="width:68px" value="${pr.excludedFullText}" oninput="STATE.protocol.prisma.excludedFullText=+this.value; renderProtocol()"/></label>
    <label>+ Snowballing <input type="number" style="width:60px" value="${pr.addedBySnowballing}" oninput="STATE.protocol.prisma.addedBySnowballing=+this.value; renderProtocol()"/></label>
  `;

  document.getElementById("prisma-svg-host").innerHTML = `
    <svg width="500" height="295" viewBox="0 0 500 295">
      <rect x="20" y="12" width="235" height="44" rx="8" fill="#2563eb"/><text x="137" y="39" fill="#fff" text-anchor="middle" font-size="12" font-weight="bold">Identificación: n = ${pr.identifiedDatabases}</text>
      <line x1="137" y1="56" x2="137" y2="82" stroke="#94a3b8" stroke-width="2"/>
      <rect x="20" y="82" width="235" height="44" rx="8" fill="#0e7490"/><text x="137" y="109" fill="#fff" text-anchor="middle" font-size="12" font-weight="bold">Cribado: n = ${afterDup}</text>
      <line x1="137" y1="126" x2="137" y2="152" stroke="#94a3b8" stroke-width="2"/>
      <rect x="20" y="152" width="235" height="44" rx="8" fill="#d97706"/><text x="137" y="179" fill="#fff" text-anchor="middle" font-size="12" font-weight="bold">Elegibilidad: n = ${fullText}</text>
      <line x1="137" y1="196" x2="137" y2="224" stroke="#94a3b8" stroke-width="2"/>
      <rect x="20" y="224" width="235" height="50" rx="8" fill="#059669"/><text x="137" y="254" fill="#fff" text-anchor="middle" font-size="12" font-weight="bold">Incluidos: ${inc1} + ${pr.addedBySnowballing} = ${finalTotal}</text>
      <rect x="295" y="45" width="185" height="34" rx="6" fill="#b91c1c"/><text x="387" y="67" fill="#fff" text-anchor="middle" font-size="11">Duplicados/E1: -${pr.duplicatesRemoved}</text>
      <rect x="295" y="115" width="185" height="34" rx="6" fill="#b91c1c"/><text x="387" y="137" fill="#fff" text-anchor="middle" font-size="11">Excl. Título/Res: -${pr.excludedTitleAbstract}</text>
      <rect x="295" y="185" width="185" height="34" rx="6" fill="#b91c1c"/><text x="387" y="207" fill="#fff" text-anchor="middle" font-size="11">Excl. Texto Comp: -${pr.excludedFullText}</text>
    </svg>
  `;

  const qSum = p.qualityChecklist.reduce((acc, q) => acc + q.score, 0);
  const qPct = p.qualityChecklist.length ? (qSum / p.qualityChecklist.length) * 100 : 0;
  const [a, b, c, d] = p.kappaMatrix;
  const tot = a + b + c + d || 1;
  const po = (a + d) / tot;
  const pe = (((a + b) * (a + c)) + ((c + d) * (b + d))) / (tot * tot);
  const kappa = Math.abs(1 - pe) < 1e-9 ? 1 : (po - pe) / (1 - pe);

  document.getElementById("protocol-quality").innerHTML = `
    <h3>5. Calidad Doctoral (${qPct.toFixed(1)}%) · Kappa de Cohen κ = ${kappa.toFixed(3)}</h3>
    ${p.qualityChecklist.map((qa, i) => `
      <div style="display:flex; justify-content:space-between; align-items:center; font-size:12px; margin-bottom:4px; gap:8px;">
        <span><strong>${qa.code}:</strong> ${esc(qa.question)}</span>
        <select onchange="STATE.protocol.qualityChecklist[${i}].score=+this.value; renderProtocol()">
          <option value="0" ${qa.score === 0 ? "selected" : ""}>0</option>
          <option value="0.5" ${qa.score === 0.5 ? "selected" : ""}>0.5</option>
          <option value="1" ${qa.score === 1 ? "selected" : ""}>1.0</option>
        </select>
      </div>
    `).join("")}
  `;
}

/* ==================== REFERENCIAS Y ZOTERO ==================== */
function renderReferences() {
  document.getElementById("ref-total").textContent = STATE.references.length;
  const folderInp = document.getElementById("pdf-folder-input");
  if (folderInp && STATE.pdfFolder && !folderInp.value) folderInp.value = STATE.pdfFolder;

  document.getElementById("cite-style-pills").innerHTML = CITATION_STYLES.map(s =>
    `<button class="pill-btn ${STATE.citationStyle === s ? "active" : ""}" onclick="STATE.citationStyle='${s}'; renderReferences(); setGlobalZoom(globalZoom)">${s}</button>`
  ).join("");

  document.getElementById("references-list").innerHTML = STATE.references.map((r, i) => {
    const pdfOpts = [`<option value="">-- Asociar PDF de carpeta --</option>`]
      .concat(scannedPdfFiles.map(f => `<option value="${esc(f)}" ${r.pdfFile === f ? "selected" : ""}>${esc(f)}</option>`))
      .join("");
    const hasPdf = Boolean(r.pdfFile || localPdfBlobs[i]);
    return `
      <div class="card" style="margin-bottom:8px; padding:10px 14px;">
        <div style="font-size:13px;">${esc(formatRefClient(r, i + 1, STATE.citationStyle))}</div>
        <div style="margin-top:8px; display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:6px; font-size:11px; color:var(--text-muted);">
          <span>Clave: ${esc(r.citeKey)} · PDF: <strong>${esc(r.pdfFile || (localPdfBlobs[i] ? "PDF cargado" : "Sin asociar"))}</strong></span>
          <div style="display:flex; gap:6px; align-items:center; flex-wrap:wrap;">
            ${scannedPdfFiles.length > 0 ? `<select style="max-width:190px; font-size:11px; padding:3px 6px;" onchange="associateRefPdf(${i}, this.value)">${pdfOpts}</select>` : ""}
            <label class="btn btn-sm" style="cursor:pointer;">📎 Subir PDF<input type="file" accept=".pdf" style="display:none" onchange="uploadLocalRefPdf(${i}, event)"/></label>
            <button class="btn btn-sm ${hasPdf ? "btn-primary" : ""}" ${hasPdf ? "" : "disabled"} onclick="viewRefPdf(${i})">📄 Ver PDF</button>
            <button class="btn btn-sm" onclick="deleteReference(${i})">🗑</button>
          </div>
        </div>
      </div>
    `;
  }).join("");
}

async function scanPdfFolder() {
  const folder = document.getElementById("pdf-folder-input").value.trim();
  if (!folder) return setStatus("Indica la ruta de la carpeta con los PDFs.");
  const resp = await fetch("/api/pdfs/scan", {
    method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ folder })
  });
  if (!resp.ok) {
    document.getElementById("pdf-scan-status").textContent = "⚠ " + await resp.text();
    return;
  }
  const data = await resp.json();
  STATE.pdfFolder = data.folder;
  scannedPdfFiles = data.files || [];
  document.getElementById("pdf-scan-status").textContent = `✔ ${scannedPdfFiles.length} PDF(s) encontrados en ${data.folder}`;
  renderReferences();
}
function associateRefPdf(idx, filename) {
  STATE.references[idx].pdfFile = filename;
  renderReferences();
}
function uploadLocalRefPdf(idx, ev) {
  const file = ev.target.files[0]; if (!file) return;
  localPdfBlobs[idx] = URL.createObjectURL(file);
  STATE.references[idx].pdfFile = file.name;
  renderReferences();
  setStatus(`✔ PDF '${file.name}' asociado a [${idx + 1}].`);
}
function viewRefPdf(idx) {
  const r = STATE.references[idx];
  let url = localPdfBlobs[idx];
  if (!url && r.pdfFile && STATE.pdfFolder) {
    url = `/api/pdfs/view?folder=${encodeURIComponent(STATE.pdfFolder)}&file=${encodeURIComponent(r.pdfFile)}`;
  }
  if (!url) return setStatus("Asocia primero un archivo PDF a esta referencia.");
  document.getElementById("pdf-modal-title").textContent = `📄 [${idx + 1}] ${r.title} (${r.pdfFile || "PDF"})`;
  document.getElementById("pdf-modal-frame").src = url;
  document.getElementById("pdf-viewer-modal").classList.add("open");
}
function closePdfViewer() {
  document.getElementById("pdf-viewer-modal").classList.remove("open");
  document.getElementById("pdf-modal-frame").src = "";
}

function formatRefClient(r, idx, style) {
  const auth = (r.authors || []).join(", ") || "Autor desconocido";
  const doi = r.doi ? ` doi: ${r.doi}.` : "";
  if (style === "APA 7") return `${auth} (${r.year}). ${r.title}. ${r.venue}.${doi}`;
  if (style === "Vancouver") return `${idx}. ${auth}. ${r.title}. ${r.venue}. ${r.year}.${doi}`;
  if (style === "Chicago") return `${auth}. "${r.title}." ${r.venue} (${r.year}).${doi}`;
  if (style === "ACM") return `[${idx}] ${auth}. ${r.year}. ${r.title}. ${r.venue}.${doi}`;
  if (style === "Springer LNCS") return `${idx}. ${auth}: ${r.title}. ${r.venue} (${r.year}).${doi}`;
  return `[${idx}] ${auth}, "${r.title}", ${r.venue}, ${r.year}.${doi}`;
}

async function importRefFile(ev) {
  const file = ev.target.files[0];
  if (!file) return;
  const content = await file.text();
  const name = file.name.toLowerCase();
  const format = name.endsWith(".bib") ? "bib" : name.endsWith(".ris") ? "ris" : name.endsWith(".csv") ? "csv" : "zotero_json";
  await sendRefImport({ format, content });
}
async function importPastedRefs(format) {
  const content = document.getElementById("ref-paste-area").value;
  if (!content.trim()) return;
  await sendRefImport({ format, content });
  document.getElementById("ref-paste-area").value = "";
}
async function importFromZoteroAPI() {
  const userId = document.getElementById("zotero-uid").value.trim();
  const apiKey = document.getElementById("zotero-key").value.trim();
  if (!userId) return setStatus("Ingresa tu Zotero User ID.");
  setStatus("Consultando Zotero Web API...");
  await sendRefImport({ format: "zotero_api", userId, apiKey });
}
async function sendRefImport(payload) {
  const resp = await fetch("/api/refs/import", {
    method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(payload)
  });
  if (!resp.ok) return setStatus("Error importando: " + await resp.text());
  const data = await resp.json();
  STATE.references.push(...(data.entries || []));
  await rebuildNetwork();
  renderReferences();
  renderEditor();
  setStatus(`✔ Importadas ${(data.entries || []).length} referencias.`);
}
async function deleteReference(i) {
  STATE.references.splice(i, 1);
  await rebuildNetwork();
  renderReferences();
}

/* ==================== RED NEURONAL + EXCALIDRAW (CON ZOOM & PAN) ==================== */
async function rebuildNetwork() {
  const resp = await fetch("/api/refs/network", {
    method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ references: STATE.references })
  });
  STATE.network = await resp.json();
  drawNeuralCanvas();
}
function zoomNet(f) { netCam.zoom = Math.max(0.35, Math.min(3.5, netCam.zoom * f)); document.getElementById("net-zoom-label").textContent = Math.round(netCam.zoom * 100) + "%"; drawNeuralCanvas(); }
function resetNetView() { netCam.zoom = 1; netCam.panX = 0; netCam.panY = 0; document.getElementById("net-zoom-label").textContent = "100%"; drawNeuralCanvas(); }
function zoomExc(f) { excCam.zoom = Math.max(0.35, Math.min(3.5, excCam.zoom * f)); document.getElementById("exc-zoom-label").textContent = Math.round(excCam.zoom * 100) + "%"; drawExcalidrawCanvas(); }
function resetExcView() { excCam.zoom = 1; excCam.panX = 0; excCam.panY = 0; document.getElementById("exc-zoom-label").textContent = "100%"; drawExcalidrawCanvas(); }

function setupCanvases() {
  const nc = document.getElementById("neural-canvas");
  nc.addEventListener("wheel", (e) => { e.preventDefault(); zoomNet(e.deltaY < 0 ? 1.12 : 0.89); });
  nc.addEventListener("mousedown", (e) => {
    const pt = canvasCoords(nc, e, netCam, true);
    const hit = STATE.network.nodes.findIndex(n => Math.hypot(n.x - pt.x, n.y - pt.y) < 26);
    if (hit >= 0) { netCam.selected = hit; netCam.draggingNode = hit; renderNetInspector(); drawNeuralCanvas(); }
    else { netCam.panning = true; netCam.lastX = e.clientX; netCam.lastY = e.clientY; }
  });
  window.addEventListener("mousemove", (e) => {
    if (netCam.draggingNode >= 0) {
      const pt = canvasCoords(nc, e, netCam, true);
      STATE.network.nodes[netCam.draggingNode].x = pt.x;
      STATE.network.nodes[netCam.draggingNode].y = pt.y;
      drawNeuralCanvas();
    } else if (netCam.panning) {
      netCam.panX += e.clientX - netCam.lastX; netCam.panY += e.clientY - netCam.lastY;
      netCam.lastX = e.clientX; netCam.lastY = e.clientY;
      drawNeuralCanvas();
    }
  });
  window.addEventListener("mouseup", () => { netCam.draggingNode = -1; netCam.panning = false; excCam.draggingEl = -1; excCam.panning = false; });

  const ec = document.getElementById("excalidraw-canvas");
  ec.addEventListener("wheel", (e) => { e.preventDefault(); zoomExc(e.deltaY < 0 ? 1.12 : 0.89); });
  ec.addEventListener("mousedown", (e) => {
    const pt = canvasCoords(ec, e, excCam, false);
    const hit = [...STATE.excalidraw.elements].reverse().findIndex(el =>
      pt.x >= el.x && pt.x <= el.x + Math.max(40, el.width) && pt.y >= el.y - 12 && pt.y <= el.y + Math.max(28, el.height)
    );
    if (hit >= 0) { excCam.selected = STATE.excalidraw.elements.length - 1 - hit; excCam.draggingEl = excCam.selected; excCam.lastX = pt.x; excCam.lastY = pt.y; drawExcalidrawCanvas(); }
    else { excCam.panning = true; excCam.lastX = e.clientX; excCam.lastY = e.clientY; }
  });
  window.addEventListener("mousemove", (e) => {
    if (excCam.draggingEl >= 0) {
      const pt = canvasCoords(ec, e, excCam, false);
      const el = STATE.excalidraw.elements[excCam.draggingEl];
      el.x += pt.x - excCam.lastX; el.y += pt.y - excCam.lastY;
      excCam.lastX = pt.x; excCam.lastY = pt.y;
      drawExcalidrawCanvas();
    } else if (excCam.panning) {
      excCam.panX += e.clientX - excCam.lastX; excCam.panY += e.clientY - excCam.lastY;
      excCam.lastX = e.clientX; excCam.lastY = e.clientY;
      drawExcalidrawCanvas();
    }
  });
}

function canvasCoords(canvas, e, cam, centered) {
  const r = canvas.getBoundingClientRect();
  const sx = (e.clientX - r.left) * (canvas.width / r.width);
  const sy = (e.clientY - r.top) * (canvas.height / r.height);
  const ox = centered ? canvas.width / 2 + cam.panX : cam.panX;
  const oy = centered ? canvas.height / 2 + cam.panY : cam.panY;
  return { x: (sx - ox) / cam.zoom, y: (sy - oy) / cam.zoom };
}

function drawNeuralCanvas() {
  const c = document.getElementById("neural-canvas");
  if (!c || !STATE) return;
  const ctx = c.getContext("2d");
  ctx.clearRect(0, 0, c.width, c.height);
  ctx.save();
  ctx.translate(c.width / 2 + netCam.panX, c.height / 2 + netCam.panY);
  ctx.scale(netCam.zoom, netCam.zoom);

  for (const e of STATE.network.edges) {
    const a = STATE.network.nodes[e.from], b = STATE.network.nodes[e.to];
    const hi = netCam.selected === e.from || netCam.selected === e.to;
    ctx.beginPath(); ctx.moveTo(a.x, a.y); ctx.lineTo(b.x, b.y);
    ctx.strokeStyle = hi ? "#38bdf8" : `rgba(148,163,184,${0.25 + e.weight * 0.55})`;
    ctx.lineWidth = 1 + e.weight * 3.2;
    ctx.stroke();
  }
  const palette = ["#3b82f6", "#10b981", "#f59e0b", "#a855f7"];
  STATE.network.nodes.forEach((n, i) => {
    const rad = 16 + Math.min(14, n.degree * 2.2);
    const col = palette[n.cluster % palette.length];
    ctx.beginPath(); ctx.arc(n.x, n.y, rad + 6, 0, Math.PI * 2);
    ctx.fillStyle = col + "33"; ctx.fill();
    ctx.beginPath(); ctx.arc(n.x, n.y, rad, 0, Math.PI * 2);
    ctx.fillStyle = col; ctx.fill();
    if (netCam.selected === i) { ctx.strokeStyle = "#fff"; ctx.lineWidth = 2.5; ctx.stroke(); }
    ctx.fillStyle = "#f8fafc"; ctx.font = "12px Inter, sans-serif"; ctx.textAlign = "center";
    ctx.fillText(n.label, n.x, n.y + rad + 14);
  });
  ctx.restore();
}

function renderNetInspector() {
  const host = document.getElementById("network-inspector");
  const r = STATE.references[netCam.selected];
  if (!r) return;
  const conns = STATE.network.edges.filter(e => e.from === netCam.selected || e.to === netCam.selected);
  host.innerHTML = `
    <div style="font-weight:700; margin-bottom:4px;">${esc(r.title)}</div>
    <div style="font-size:12px; color:var(--text-muted); margin-bottom:8px;">${esc((r.authors || []).join(", "))} (${r.year})</div>
    <strong>Sinapsis (${conns.length}):</strong>
    ${conns.map(e => {
      const other = STATE.references[e.from === netCam.selected ? e.to : e.from];
      return `<div class="sug-item"><strong>${esc(other.authors[0] || other.citeKey)} (${other.year})</strong> · peso ${e.weight.toFixed(2)}<br/><small>${esc((e.sharedTerms || []).join(", "))}</small></div>`;
    }).join("")}
  `;
}

function drawExcalidrawCanvas() {
  const c = document.getElementById("excalidraw-canvas");
  if (!c || !STATE) return;
  const ctx = c.getContext("2d");
  ctx.clearRect(0, 0, c.width, c.height);
  ctx.save();
  ctx.translate(excCam.panX, excCam.panY);
  ctx.scale(excCam.zoom, excCam.zoom);

  STATE.excalidraw.elements.forEach((el, i) => {
    const sel = excCam.selected === i;
    ctx.strokeStyle = sel ? "#ef4444" : (el.strokeColor || "#1e293b");
    ctx.fillStyle = el.backgroundColor || "#dbeafe";
    ctx.lineWidth = sel ? 2.6 : 1.8;

    if (el.type === "ellipse") {
      ctx.beginPath(); ctx.ellipse(el.x + el.width / 2, el.y + el.height / 2, el.width / 2, el.height / 2, 0, 0, Math.PI * 2);
      ctx.fill(); ctx.stroke();
    } else if (el.type === "diamond") {
      const cx = el.x + el.width / 2, cy = el.y + el.height / 2;
      ctx.beginPath(); ctx.moveTo(cx, el.y); ctx.lineTo(el.x + el.width, cy); ctx.lineTo(cx, el.y + el.height); ctx.lineTo(el.x, cy); ctx.closePath();
      ctx.fill(); ctx.stroke();
    } else if (el.type === "arrow") {
      ctx.beginPath(); ctx.moveTo(el.x, el.y); ctx.lineTo(el.x + Math.max(50, el.width), el.y + el.height); ctx.stroke();
    } else if (el.type !== "text") {
      ctx.fillRect(el.x, el.y, el.width, el.height); ctx.strokeRect(el.x, el.y, el.width, el.height);
    }
    if (el.text) {
      ctx.fillStyle = "#0f172a"; ctx.font = "13px Inter, sans-serif"; ctx.textAlign = "center";
      el.text.split("\n").forEach((ln, li) => ctx.fillText(ln, el.x + el.width / 2, el.y + el.height / 2 + (li - 0.2) * 16));
    }
  });
  ctx.restore();
}

function addExcShape(kind) {
  const lbl = document.getElementById("exc-label").value || "Nodo";
  const off = (STATE.excalidraw.elements.length * 24) % 240;
  STATE.excalidraw.elements.push({
    id: "e-" + Date.now(), type: kind, x: 80 + off, y: 220 + off * 0.4,
    width: kind === "arrow" ? 100 : 165, height: kind === "arrow" ? 0 : 72,
    strokeColor: kind === "diamond" ? "#d97706" : kind === "ellipse" ? "#059669" : "#2563eb",
    backgroundColor: kind === "diamond" ? "#fef3c7" : kind === "ellipse" ? "#d1fae5" : "#dbeafe",
    text: kind === "arrow" ? "" : lbl
  });
  drawExcalidrawCanvas();
}
function exportExcalidrawFile() {
  downloadBlob(new Blob([JSON.stringify(STATE.excalidraw, null, 2)], { type: "application/json" }), "diagrama.excalidraw");
}
async function importExcalidrawFile(ev) {
  const f = ev.target.files[0]; if (!f) return;
  STATE.excalidraw = JSON.parse(await f.text());
  drawExcalidrawCanvas();
  setStatus("✔ Diagrama Excalidraw importado.");
}
function insertExcalidrawIntoSection() {
  const idx = selectedSection >= 0 ? selectedSection : 0;
  const sec = STATE.document.sections[idx];
  sec.figures.push({ id: "ex-" + Date.now(), caption: `FIGURA ${sec.figures.length + 1}. Diagrama Excalidraw.`, filePath: "diagrama.excalidraw", isExcalidraw: true });
  setStatus(`✔ Diagrama vinculado en ${sec.code}. ${sec.title}`);
  renderEditor();
}

/* ==================== KANBAN ==================== */
function renderKanban() {
  const cols = [
    { id: "todo", name: "Por Hacer" },
    { id: "in_progress", name: "En Progreso" },
    { id: "review", name: "En Revisión" },
    { id: "done", name: "Completado" }
  ];
  const cards = STATE.kanban.cards;
  const done = cards.filter(c => c.column === "done").length;
  const pct = cards.length ? Math.round((done / cards.length) * 100) : 0;
  document.getElementById("kanban-progress").textContent = `Avance global: ${pct}% (${done}/${cards.length})`;

  document.getElementById("kanban-columns").innerHTML = cols.map((col, ci) => {
    const list = cards.filter(c => c.column === col.id);
    return `
      <div class="kanban-col">
        <h3>${col.name} (${list.length})</h3>
        ${list.map(card => `
          <div class="kanban-card">
            <div style="font-weight:700; font-size:13px; margin-bottom:4px;">${esc(card.title)}</div>
            <div style="font-size:11px; color:var(--text-muted); margin-bottom:6px;">
              ${esc(card.stage)} · <span class="badge badge-${card.priority}">${card.priority}</span> · ${esc(card.dueDate)}
            </div>
            <div style="display:flex; gap:4px;">
              ${ci > 0 ? `<button class="btn btn-sm" onclick="moveKanban('${card.id}','${cols[ci-1].id}')">⬅</button>` : ""}
              ${ci < 3 ? `<button class="btn btn-sm" onclick="moveKanban('${card.id}','${cols[ci+1].id}')">➡</button>` : ""}
              <button class="btn btn-sm" onclick="delKanban('${card.id}')">🗑</button>
            </div>
          </div>
        `).join("")}
      </div>
    `;
  }).join("");
}
function addKanbanCard() {
  const title = document.getElementById("kb-title").value.trim(); if (!title) return;
  STATE.kanban.cards.push({ id: "k-" + Date.now(), title, stage: document.getElementById("kb-stage").value, priority: document.getElementById("kb-prio").value, dueDate: document.getElementById("kb-due").value, column: "todo" });
  document.getElementById("kb-title").value = "";
  renderKanban();
}
function moveKanban(id, col) { const c = STATE.kanban.cards.find(x => x.id === id); if (c) c.column = col; renderKanban(); }
function delKanban(id) { STATE.kanban.cards = STATE.kanban.cards.filter(x => x.id !== id); renderKanban(); }

/* ==================== GEMINI IA ==================== */
function renderGeminiChat() {
  const host = document.getElementById("gemini-chat");
  host.innerHTML = chatHistory.map((m, i) => `
    <div class="chat-msg ${m.role === "Investigador" ? "chat-user" : "chat-ai"}">
      <strong>${m.role}:</strong>\n${esc(m.text)}
      ${m.role === "Gemini" && i > 0 ? `<div style="margin-top:6px"><button class="btn btn-sm" onclick="insertGeminiReply(${i})">📥 Insertar en sección activa</button></div>` : ""}
    </div>
  `).join("");
  host.scrollTop = host.scrollHeight;
}
function insertGeminiReply(i) {
  const idx = selectedSection >= 0 ? selectedSection : 0;
  STATE.document.sections[idx].body += "\n\n" + chatHistory[i].text;
  setStatus("✔ Respuesta de Gemini insertada en la sección activa.");
  renderEditor();
}
function askGeminiQuick(prompt) { sendGeminiRequest(prompt); }
function sendGeminiChat() {
  const inp = document.getElementById("gemini-input");
  const q = inp.value.trim(); if (!q) return;
  inp.value = "";
  sendGeminiRequest(q);
}
async function sendGeminiRequest(prompt) {
  chatHistory.push({ role: "Investigador", text: prompt });
  renderGeminiChat();
  const sec = selectedSection >= 0 ? STATE.document.sections[selectedSection] : null;
  const context = sec ? `${sec.code}. ${sec.title}\n${sec.body}` : `${STATE.document.title}\n${STATE.document.abstractText}`;
  setStatus("⏳ Consultando a Gemini...");
  const resp = await fetch("/api/gemini", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      apiKey: document.getElementById("gemini-key").value,
      model: document.getElementById("gemini-model").value,
      prompt,
      context
    })
  });
  if (!resp.ok) {
    chatHistory.push({ role: "Sistema", text: "⚠ " + await resp.text() });
  } else {
    const data = await resp.json();
    chatHistory.push({ role: "Gemini", text: data.reply });
  }
  setStatus("✔ Consulta a Gemini finalizada.");
  renderGeminiChat();
}

function svgStringToPngDataURL(svgStr, width, height) {
  return new Promise((resolve) => {
    const img = new Image();
    const url = URL.createObjectURL(new Blob([svgStr], { type: "image/svg+xml;charset=utf-8" }));
    img.onload = () => {
      const c = document.createElement("canvas");
      c.width = width; c.height = height;
      const ctx = c.getContext("2d");
      ctx.fillStyle = "#ffffff";
      ctx.fillRect(0, 0, width, height);
      ctx.drawImage(img, 0, 0, width, height);
      URL.revokeObjectURL(url);
      resolve(c.toDataURL("image/png"));
    };
    img.onerror = () => { URL.revokeObjectURL(url); resolve(""); };
    img.src = url;
  });
}

async function collectExportImages() {
  const images = [];
  // 1. Diagrama FIGURA 1 (Procedimiento SLR)
  const slrSvg = generateSLRDiagramSVG();
  const slrVb = slrSvg.match(/viewBox="0 0 (\d+) (\d+)"/);
  const slrH = slrVb ? Math.round((1400 * parseInt(slrVb[2], 10)) / parseInt(slrVb[1], 10)) : 432;
  const slrPng = await svgStringToPngDataURL(slrSvg, 1400, slrH);
  if (slrPng) {
    images.push({ key: "slr_diagram", filename: "figura1_procedimiento_slr.png", dataUrl: slrPng });
  }
  // 2. Diagrama FIGURA 2 (Totales y Exclusiones) si existe en alguna subsección
  let exclDesign = null;
  for (const sec of STATE.document.sections) {
    for (const sub of (sec.subSections || [])) {
      if (sub.exclusionDesign) exclDesign = sub.exclusionDesign;
    }
  }
  if (exclDesign) {
    const excPng = await svgStringToPngDataURL(generateExclusionChartSVG(exclDesign), 1200, 845);
    if (excPng) {
      images.push({ key: "exclusion_chart", filename: "figura2_totales_exclusiones.png", dataUrl: excPng });
    }
  }
  // 2b. Diagrama FIGURA 3 (Resumen de Ejecución SLR en IV.B) si existe
  let execSummary = null;
  for (const sec of STATE.document.sections) {
    for (const sub of (sec.subSections || [])) {
      if (sub.slrExecutionSummary) execSummary = sub.slrExecutionSummary;
    }
  }
  if (execSummary) {
    const execSvg = generateSLRExecutionSVG(execSummary);
    const execVb = execSvg.match(/viewBox="0 0 (\d+) (\d+)"/);
    const execH = execVb ? Math.round((1400 * parseInt(execVb[2], 10)) / parseInt(execVb[1], 10)) : 650;
    const execPng = await svgStringToPngDataURL(execSvg, 1400, execH);
    if (execPng) {
      images.push({ key: "slr_exec_summary", filename: "figura3_resumen_ejecucion_slr.png", dataUrl: execPng });
    }
  }
  // 3. Gráficas de barras (por año) y pastel (por tipo) en subsecciones
  for (const sec of STATE.document.sections) {
    for (const sub of (sec.subSections || [])) {
      if (sub.chartBlock) {
        const cPng = await svgStringToPngDataURL(generateChartBlockSVG(sub.chartBlock), 1440, 680);
        if (cPng) {
          images.push({
            key: `chart_${sub.id}`,
            filename: `grafica_${sub.id}_${sub.chartBlock.type}.png`,
            dataUrl: cPng
          });
        }
      }
    }
  }
  // 4. Lienzo Excalidraw actual
  drawExcalidrawCanvas();
  const excCanvas = document.getElementById("excalidraw-canvas");
  if (excCanvas) {
    images.push({ key: "excalidraw", filename: "diagrama_excalidraw.png", dataUrl: excCanvas.toDataURL("image/png") });
  }
  // 4. Todas las imágenes subidas por el usuario en figuras de secciones y subsecciones
  const pushFigs = (figs) => {
    for (const f of (figs || [])) {
      if (f.dataUrl) {
        const fname = (f.filePath || "figura.png").split("/").pop();
        images.push({ key: f.id, filename: fname, dataUrl: f.dataUrl });
      }
    }
  };
  for (const sec of STATE.document.sections) {
    pushFigs(sec.figures);
    for (const sub of (sec.subSections || [])) pushFigs(sub.figures);
  }
  return images;
}

/* ==================== EXPORTAR (MD+images ZIP / PDF / DOCX / JSON) ==================== */
async function exportDoc(kind) {
  setStatus(`Preparando imágenes y generando ${kind.toUpperCase()}...`);
  const images = await collectExportImages();
  const resp = await fetch("/api/export/" + kind, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      document: STATE.document,
      protocol: STATE.protocol,
      references: STATE.references,
      citationStyle: STATE.citationStyle,
      images
    })
  });
  if (!resp.ok) return setStatus("Error exportando: " + await resp.text());
  const blob = await resp.blob();
  const outName = kind === "md" ? "articulo_cientifico_markdown.zip" : `articulo_cientifico.${kind}`;
  downloadBlob(blob, outName);
  setStatus(kind === "md"
    ? `✔ Descargado ${outName} (contiene articulo_cientifico.md y carpeta /images).`
    : `✔ Descargado ${outName} con imágenes embebidas.`);
}
async function saveProjectJSON() {
  await attemptSaveProject(currentProjectDir, currentProjectFilename);
}

function saveProjectAsJSON() {
  document.getElementById("save-as-dir").value = currentProjectDir || "";
  const fnInput = document.getElementById("save-as-filename");
  fnInput.value = currentProjectFilename || "proyecto_cientifico.ce.json";
  document.getElementById("save-as-modal").classList.add("open");
  setTimeout(() => { fnInput.focus(); fnInput.select(); }, 30);
}

function closeSaveAsModal() {
  document.getElementById("save-as-modal").classList.remove("open");
}

async function submitSaveAsModal() {
  const dir = document.getElementById("save-as-dir").value.trim();
  const rawName = document.getElementById("save-as-filename").value.trim();
  if (!rawName) return;
  const filename = rawName.toLowerCase().endsWith(".json") ? rawName : rawName + ".ce.json";
  closeSaveAsModal();
  await attemptSaveProject(dir, filename);
}

async function attemptSaveProject(dir, filename) {
  setStatus("Verificando archivo en disco...");
  const checkResp = await fetch("/api/project/check", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ dir, filename })
  });
  if (!checkResp.ok) {
    return setStatus("⚠ Error verificando archivo: " + await checkResp.text());
  }
  const info = await checkResp.json();
  if (info.exists) {
    pendingSaveTarget = { dir, filename, path: info.path };
    document.getElementById("overwrite-file-path").textContent = info.path;
    const kb = ((info.size || 0) / 1024).toFixed(1);
    document.getElementById("overwrite-file-meta").textContent =
      `Tamaño actual: ${kb} KB · Última modificación: ${info.modTime || "desconocida"}`;
    document.getElementById("overwrite-modal").classList.add("open");
    return;
  }
  await commitSaveProject(dir, filename, false);
}

async function confirmOverwriteSave() {
  const target = pendingSaveTarget;
  pendingSaveTarget = null;
  document.getElementById("overwrite-modal").classList.remove("open");
  if (!target) return;
  await commitSaveProject(target.dir, target.filename, true);
}

function cancelOverwriteSave() {
  pendingSaveTarget = null;
  document.getElementById("overwrite-modal").classList.remove("open");
  setStatus("Guardado cancelado. No se sobrescribió el archivo.");
}

function overwriteChooseOtherName() {
  const target = pendingSaveTarget;
  pendingSaveTarget = null;
  document.getElementById("overwrite-modal").classList.remove("open");
  if (target) {
    currentProjectDir = target.dir || currentProjectDir;
    currentProjectFilename = target.filename || currentProjectFilename;
  }
  saveProjectAsJSON();
}

async function commitSaveProject(dir, filename, overwrite) {
  const resp = await fetch("/api/project/save", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ dir, filename, overwrite, data: STATE })
  });
  if (resp.status === 409) {
    const info = await resp.json();
    pendingSaveTarget = { dir, filename, path: info.path };
    document.getElementById("overwrite-file-path").textContent = info.path;
    document.getElementById("overwrite-file-meta").textContent =
      `Tamaño actual: ${((info.size || 0) / 1024).toFixed(1)} KB · Última modificación: ${info.modTime || ""}`;
    document.getElementById("overwrite-modal").classList.add("open");
    return;
  }
  if (!resp.ok) {
    return setStatus("⚠ Error guardando proyecto: " + await resp.text());
  }
  const res = await resp.json();
  currentProjectDir = dir || currentProjectDir;
  currentProjectFilename = filename;
  setStatus(`💾 Proyecto guardado en disco: ${res.path}`);
}

/* ==================== VISTA PREVIA DEL ARTÍCULO COMPLETO ==================== */
function renderArticlePreview() {
  const d = STATE.document;
  const host = document.getElementById("article-preview-host");
  if (!host) return;

  const renderTblHtml = (tbl) => `
    <div class="paper-caption">${esc(tbl.caption)}</div>
    <table class="paper-table">
      <thead><tr>${(tbl.headers || []).map(h => `<th>${esc(h)}</th>`).join("")}</tr></thead>
      <tbody>${(tbl.rows || []).map(r => `<tr>${r.map(c => `<td>${esc(c)}</td>`).join("")}</tr>`).join("")}</tbody>
    </table>
  `;

  const renderFigsHtml = (figs) => (figs || []).filter(f => f.dataUrl).map(f => `
    <div style="margin:12px 0; text-align:center;">
      <img src="${f.dataUrl}" alt="${esc(f.caption)}" style="max-width:100%; max-height:380px; border:1px solid #cbd5e1; border-radius:6px;" />
      <div class="paper-caption">${esc(f.caption)}</div>
    </div>
  `).join("");

  const sectionsHtml = d.sections.map(sec => `
    <div class="paper-h2">${esc(sec.code)}. ${esc(sec.title)}</div>
    ${sec.body ? `<p class="paper-p">${esc(sec.body)}</p>` : ""}
    ${(sec.tables || []).map(renderTblHtml).join("")}
    ${renderFigsHtml(sec.figures)}
    ${(sec.subSections || []).map(sub => `
      <div class="paper-h3">${esc(sub.code)} ${esc(sub.title)}</div>
      ${sub.body ? `<p class="paper-p">${esc(sub.body)}</p>` : ""}
      ${sub.searchStrategy ? (
        sub.searchStrategy.mode === "per_rq"
          ? `<div class="paper-caption">Cadenas de búsqueda por pregunta de investigación</div>
             <table class="paper-table"><thead><tr><th>RQ#</th><th>Base de Datos</th><th>Cadena de Búsqueda</th></tr></thead>
             <tbody>${(sub.searchStrategy.perRqRows || []).map(r => `<tr><td><strong>${esc(r.rqCode)}</strong></td><td>${esc(r.database)}</td><td style="font-family:monospace">${esc(r.query)}</td></tr>`).join("")}</tbody></table>`
          : `<div class="paper-query-box"><strong>Cadena de búsqueda maestra:</strong><br/>${esc(sub.searchStrategy.masterQuery)}</div>`
      ) : ""}
      ${sub.hasSlrDiagram ? `<div style="margin:12px 0; text-align:center;">${generateSLRDiagramSVG()}<div class="paper-caption">FIGURA 1. Diagrama del procedimiento de búsqueda para la ejecución de la SLR.</div></div>` : ""}
      ${sub.exclusionDesign ? `<div style="margin:12px 0; text-align:center;">${generateExclusionChartSVG(sub.exclusionDesign)}<div class="paper-caption">${esc(sub.exclusionDesign.title)}</div></div>` : ""}
      ${sub.slrExecutionSummary ? `<div style="margin:12px 0; text-align:center;">${generateSLRExecutionSVG(sub.slrExecutionSummary)}<div class="paper-caption">${esc(sub.slrExecutionSummary.title)}</div></div>` : ""}
      ${sub.chartBlock ? `<div style="margin:12px 0; text-align:center;">${generateChartBlockSVG(sub.chartBlock)}<div class="paper-caption">${esc(sub.chartBlock.title)}</div></div>` : ""}
      ${(sub.tables || []).map(renderTblHtml).join("")}
      ${renderFigsHtml(sub.figures)}
    `).join("")}
  `).join("");

  const refsHtml = STATE.references.map((r, i) => `<p class="paper-p" style="font-size:12px; margin-bottom:5px;">${esc(formatRefClient(r, i + 1, STATE.citationStyle))}</p>`).join("");
  const biosHtml = d.authors.filter(a => a.biography).map(a => `<p class="paper-p" style="font-size:12.5px;"><strong>${esc(a.name)}</strong>: ${esc(a.biography)}</p>`).join("");

  host.innerHTML = `
    <article class="paper-sheet">
      <div class="paper-header">
        <span><strong>${esc(d.journal)}</strong> · DOI: ${esc(d.doi)}</span>
        <span>Formato de citas: ${esc(STATE.citationStyle)}</span>
      </div>
      <h1 class="paper-title">${esc(d.title)}</h1>
      <div class="paper-authors">${d.authors.map(a => esc(a.name)).join(", ")}</div>
      <div class="paper-affil">${d.authors.map(a => esc(a.affiliation)).join(" · ")}</div>
      <div class="paper-abstract"><strong>RESUMEN</strong> — ${esc(d.abstractText)}</div>
      <div class="paper-keywords"><strong>TÉRMINOS DEL ÍNDICE</strong> — ${esc(d.keywords.join(", "))}</div>
      ${sectionsHtml}
      <div class="paper-h2">REFERENCIAS (${esc(STATE.citationStyle)})</div>
      ${refsHtml}
      ${biosHtml ? `<div class="paper-h2">BIOGRAFÍAS DE LOS AUTORES</div>${biosHtml}` : ""}
    </article>
  `;
}
async function loadProjectJSON(ev) {
  const f = ev.target.files[0]; if (!f) return;
  STATE = JSON.parse(await f.text());
  currentProjectFilename = f.name;
  syncRQResultSections(false);
  renderAll();
  setStatus(`📂 Proyecto cargado: ${f.name}`);
}
function downloadBlob(blob, filename) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a"); a.href = url; a.download = filename; a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
function esc(s) {
  return String(s || "").replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");
}
