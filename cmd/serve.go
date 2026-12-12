package cmd

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"nino-cli/internal/neon"

	"github.com/spf13/cobra"
)

var servePort int

type crudRequest struct {
	Schema string         `json:"schema"`
	Table  string         `json:"table"`
	Action string         `json:"action"`
	ID     any            `json:"id"`
	Data   map[string]any `json:"data"`
	Limit  int            `json:"limit"`
}

type crudResponse struct {
	OK    bool   `json:"ok"`
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Run a backend server with one generic CRUD API",
	RunE: func(cmd *cobra.Command, args []string) error {
		dsn := resolveNeonDSN()
		var db *sql.DB
		if dsn != "" {
			opened, err := neon.Open(dsn)
			if err != nil {
				fmt.Printf("warning: cannot connect to neon: %v\n", err)
			} else {
				db = opened
				defer db.Close()
			}
		} else {
			fmt.Println("warning: NEON_DATABASE_URL is not set; CRUD features disabled")
		}

		http.HandleFunc("/crud", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if r.Method != http.MethodPost {
				writeJSON(w, crudResponse{OK: false, Error: "method not allowed"})
				return
			}
			if db == nil {
				writeJSON(w, crudResponse{OK: false, Error: "NEON_DATABASE_URL is not set"})
				return
			}
			var req crudRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, crudResponse{OK: false, Error: err.Error()})
				return
			}
			if req.Schema == "" {
				req.Schema = "public"
			}
			if req.Table == "" {
				writeJSON(w, crudResponse{OK: false, Error: "table is required"})
				return
			}
			switch req.Action {
			case "list":
				rows, err := neon.SelectRows(db, req.Schema, req.Table, req.Limit)
				if err != nil {
					writeJSON(w, crudResponse{OK: false, Error: err.Error()})
					return
				}
				writeJSON(w, crudResponse{OK: true, Data: rows})
			case "get":
				row, err := neon.SelectRowByID(db, req.Schema, req.Table, req.ID)
				if err != nil {
					writeJSON(w, crudResponse{OK: false, Error: err.Error()})
					return
				}
				writeJSON(w, crudResponse{OK: true, Data: row})
			case "create":
				row, err := neon.InsertRow(db, req.Schema, req.Table, req.Data)
				if err != nil {
					writeJSON(w, crudResponse{OK: false, Error: err.Error()})
					return
				}
				writeJSON(w, crudResponse{OK: true, Data: row})
			case "update":
				if err := neon.UpdateRow(db, req.Schema, req.Table, req.ID, req.Data); err != nil {
					writeJSON(w, crudResponse{OK: false, Error: err.Error()})
					return
				}
				writeJSON(w, crudResponse{OK: true})
			case "delete":
				if err := neon.DeleteRow(db, req.Schema, req.Table, req.ID); err != nil {
					writeJSON(w, crudResponse{OK: false, Error: err.Error()})
					return
				}
				writeJSON(w, crudResponse{OK: true})
			default:
				writeJSON(w, crudResponse{OK: false, Error: "unknown action"})
			}
		})

		http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			writeJSON(w, crudResponse{OK: true, Data: "ok"})
		})

		addr := ":" + strconv.Itoa(servePort)
		fmt.Printf("serving on http://%s:%d/ (all interfaces)\n", lanIP(), servePort)
		http.HandleFunc("/schemas", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Access-Control-Allow-Origin", "*")
			if db == nil {
				writeJSON(w, crudResponse{OK: false, Error: "NEON_DATABASE_URL is not set"})
				return
			}
			schemas, err := neon.ListSchemas(db)
			if err != nil {
				writeJSON(w, crudResponse{OK: false, Error: err.Error()})
				return
			}
			writeJSON(w, crudResponse{OK: true, Data: schemas})
		})

		http.HandleFunc("/prompt", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Access-Control-Allow-Origin", "*")
			schema := r.URL.Query().Get("schema")
			if schema == "" {
				schema = "public"
			}
			if resolveNeonDSN() == "" {
				writeJSON(w, crudResponse{OK: false, Error: "NEON_DATABASE_URL is not set"})
				return
			}
			pdb, err := neon.Open(resolveNeonDSN())
			if err != nil {
				writeJSON(w, crudResponse{OK: false, Error: err.Error()})
				return
			}
			defer pdb.Close()
			text, err := generateCrudPromptText(pdb, schema)
			if err != nil {
				writeJSON(w, crudResponse{OK: false, Error: err.Error()})
				return
			}
			writeJSON(w, crudResponse{OK: true, Data: text})
		})

		http.HandleFunc("/tables", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Access-Control-Allow-Origin", "*")
			schema := r.URL.Query().Get("schema")
			if schema == "" {
				schema = "public"
			}
			if db == nil {
				writeJSON(w, crudResponse{OK: false, Error: "NEON_DATABASE_URL is not set"})
				return
			}
			tables, err := neon.ListTables(db, schema)
			if err != nil {
				writeJSON(w, crudResponse{OK: false, Error: err.Error()})
				return
			}
			writeJSON(w, crudResponse{OK: true, Data: tables})
		})

		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(dashboardHTML))
		})

		http.HandleFunc("/gemini/status", handleGeminiStatus)
		http.HandleFunc("/gemini/connect", handleGeminiConnect)
		http.HandleFunc("/gemini/disconnect", handleGeminiDisconnect)
		http.HandleFunc("/gemini/models", handleGeminiModels)
		http.HandleFunc("/gemini/chat", handleGeminiChat)
		http.HandleFunc("/gemini/exec", handleGeminiExec)

		return http.ListenAndServe(addr, nil)
	},
}

const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>Nino CLI Dashboard</title>
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/@picocss/pico@2/css/pico.min.css" />
<style>
:root { --pico-font-size: 16px; }
body { padding: 1rem; }
main { max-width: 480px; margin: 0 auto; }
#status { color: var(--muted-color); font-size: 0.9rem; }
textarea, select, input { width: 100%; }
button { min-height: 44px; }
.row { display: flex; gap: 0.5rem; flex-wrap: nowrap; overflow-x: auto; }
#tablewrap { overflow-x: auto; -webkit-overflow-scrolling: touch; }
#geminiChat { height: 40vh; min-height: 200px; }
.slash-item { padding: 8px; cursor: pointer; }
.slash-item:hover { background: var(--pico-primary-background, #eee); }
.slash-item b { margin-right: 8px; }
@media (max-width: 640px) {
  h1 { font-size: 1.35rem; }
  button { width: 100%; margin-bottom: 0.5rem; }
  .row { flex-direction: row; }
}
</style>
</head>
<body>
<main>
<div class="row"><h1>Nino CLI Dashboard</h1><p id="status"></p></div>
<div class="row">
<button onclick="loadTables()" title="Reload Tables" aria-label="Reload Tables">🔄</button>
<button onclick="loadRows()" title="Reload Rows" aria-label="Reload Rows">📄</button>
<button onclick="createRow()" title="Create Row" aria-label="Create Row">➕</button>
<button onclick="generatePrompt()" title="Generate AI Prompt" aria-label="Generate AI Prompt">🤖</button>
</div>
<p>Status: <span id="geminiStatus">Disconnected</span></p>
<div class="row">
<label>Model: <select id="geminiModel"></select></label>
<button id="geminiToggle" onclick="toggleGemini()" title="Toggle connection" aria-label="Toggle connection">🔌</button>
</div>
<div id="geminiChat" style="border:1px solid #ccc;padding:8px;height:240px;overflow:auto;margin-top:10px;"></div>
<div id="geminiSlashMenu" style="display:none;border:1px solid #ccc;border-radius:6px;max-height:180px;overflow:auto;margin-top:8px;background:var(--pico-card-background-color,#fff);"></div>
<div id="activeFooter" style="margin-top:12px;padding:8px;border:1px solid #ccc;border-radius:6px;font-size:0.9rem;display:flex;gap:8px;align-items:center;flex-wrap:nowrap;overflow-x:auto;">
<label>Schema: <select id="schema" onchange="loadTables()"></select></label>
<label>Table: <select id="table"></select></label>
<span id="activeInfo">Schema: - | Table: -</span>
</div>
<textarea id="geminiInput" rows="3" style="width:100%;margin-top:8px;" placeholder="Type a message or / for commands..."></textarea>
<button onclick="sendGemini()" title="Send" aria-label="Send">➤</button>
</main>
<script>
const api = '/crud';
const tablesUrl = '/tables';
function setStatus(s){ document.getElementById('status').textContent = s; }
async function loadSchemas(){
  const res = await fetch('/schemas');
  const j = await res.json();
  if(!j.ok){ setStatus(j.error); return; }
  const sel = document.getElementById('schema');
  sel.innerHTML = '';
  j.data.forEach(s => { const o = document.createElement('option'); o.value = s; o.textContent = s; if(s === 'public') o.selected = true; sel.appendChild(o); });
  setStatus('loaded ' + j.data.length + ' schemas');
  loadTables();
}
async function loadTables(){
  const schema = document.getElementById('schema').value || 'public';
  const res = await fetch(tablesUrl + '?schema=' + encodeURIComponent(schema));
  const j = await res.json();
  if(!j.ok){ setStatus(j.error); return; }
  const sel = document.getElementById('table');
  sel.innerHTML = '';
  j.data.forEach(t => { const o = document.createElement('option'); o.value = t; o.textContent = t; sel.appendChild(o); });
  setStatus('loaded ' + j.data.length + ' tables');
  loadRows();
}
async function loadRows(){
  const schema = document.getElementById('schema').value || 'public';
  const table = document.getElementById('table').value;
  if(!table){ return; }
  const res = await fetch(api, { method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({schema, table, action:'list', limit:200}) });
  const j = await res.json();
  if(!j.ok){ setStatus(j.error); return; }
  const rows = j.data || [];
  const wrap = document.getElementById('tablewrap');
  if(rows.length === 0){ if(wrap) wrap.innerHTML = '<p>No rows.</p>'; return; }
  const cols = Object.keys(rows[0]);
  let html = '<table><thead><tr>' + cols.map(c=>'<th>'+c+'</th>').join('') + '<th>actions</th></tr></thead><tbody>';
  rows.forEach(r => {
    html += '<tr>' + cols.map(c=>'<td>'+ (r[c]===null?'':r[c]) +'</td>').join('') +
      '<td><button onclick=\'editRow('+JSON.stringify(r)+')\'>Edit</button> <button onclick=\'deleteRow('+r.id+')\'>Delete</button></td></tr>';
  });
  html += '</tbody></table>';
  if(wrap) wrap.innerHTML = html;
  setStatus('loaded ' + rows.length + ' rows');
}
async function createRow(){
  const schema = document.getElementById('schema').value || 'public';
  const table = document.getElementById('table').value;
  const txt = prompt('Enter row JSON (without id):');
  if(!txt) return;
  let data; try { data = JSON.parse(txt); } catch(e){ setStatus('invalid json'); return; }
  const res = await fetch(api, { method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({schema, table, action:'create', data}) });
  const j = await res.json();
  setStatus(j.ok ? 'created' : j.error);
  loadRows();
}
async function editRow(row){
  const schema = document.getElementById('schema').value || 'public';
  const table = document.getElementById('table').value;
  const txt = prompt('Edit row JSON:', JSON.stringify(row));
  if(!txt) return;
  let data; try { data = JSON.parse(txt); } catch(e){ setStatus('invalid json'); return; }
  const id = data.id !== undefined ? data.id : row.id;
  const res = await fetch(api, { method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({schema, table, action:'update', id, data}) });
  const j = await res.json();
  setStatus(j.ok ? 'updated' : j.error);
  loadRows();
}
async function deleteRow(id){
  if(!confirm('Delete id ' + id + '?')) return;
  const schema = document.getElementById('schema').value || 'public';
  const table = document.getElementById('table').value;
  const res = await fetch(api, { method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({schema, table, action:'delete', id}) });
  const j = await res.json();
  setStatus(j.ok ? 'deleted' : j.error);
  loadRows();
}
async function generatePrompt(){
  const schema = document.getElementById('schema').value || 'public';
  const res = await fetch('/prompt?schema=' + encodeURIComponent(schema));
  const j = await res.json();
  if(!j.ok){ setStatus(j.error); return; }
  appendGeminiMsg('model', 'AI Prompt:\n' + j.data);
  setStatus('prompt generated');
}
let geminiConnected = false;
let geminiMessages = [];
function escapeHtml(s){ return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;'); }
async function loadGeminiStatus(){
  try {
    const res = await fetch('/gemini/status');
    const j = await res.json();
    if(!j.ok){ document.getElementById('geminiStatus').textContent = 'Error: ' + j.error; return; }
    const d = j.data;
    geminiConnected = !!d.connected;
    document.getElementById('geminiStatus').textContent = geminiConnected ? 'Connected' : 'Disconnected';
    const tg = document.getElementById('geminiToggle'); if(tg) tg.textContent = geminiConnected ? '⛔' : '🔌';
    await loadGeminiModels();
    if(d.model){ const sel=document.getElementById('geminiModel'); if([...sel.options].some(o=>o.value===d.model)) sel.value=d.model; }
    if(d.hasKey && !geminiConnected){ await connectGemini(); }
  } catch(e){ document.getElementById('geminiStatus').textContent = 'Error: ' + e.message; }
}
async function loadGeminiModels(){
  const res = await fetch('/gemini/models');
  const j = await res.json();
  if(!j.ok){ return; }
  const sel = document.getElementById('geminiModel');
  sel.innerHTML = '';
  (j.data||[]).forEach(m => { const o=document.createElement('option'); o.value=m.name; o.textContent=m.displayName||m.name; sel.appendChild(o); });
}
async function connectGemini(){
  const model = document.getElementById('geminiModel').value;
  const res = await fetch('/gemini/connect', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({model})});
  const j = await res.json();
  if(j.ok){ geminiConnected = !!j.data.connected; document.getElementById('geminiStatus').textContent = geminiConnected ? 'Connected' : 'Disconnected'; }
  else { geminiConnected = false; document.getElementById('geminiStatus').textContent = 'Error: ' + (j.error||'failed'); }
  const tg = document.getElementById('geminiToggle'); if(tg) tg.textContent = geminiConnected ? '⛔' : '🔌';
}
async function disconnectGemini(){
  await fetch('/gemini/disconnect', {method:'POST'});
  geminiConnected = false;
  document.getElementById('geminiStatus').textContent = 'Disconnected';
  const tg = document.getElementById('geminiToggle'); if(tg) tg.textContent = '🔌';
}
async function toggleGemini(){
  if(geminiConnected){ await disconnectGemini(); } else { await connectGemini(); }
}
async function handleSlashCommand(text){
  const parts = text.split(/\s+/);
  const name = (parts[0]||'').toLowerCase();
  const input = document.getElementById('geminiInput');
  if(name === '/help'){
    appendGeminiMsg('model', 'Slash commands: /run <command>, /cmd <command>, /schema <name>, /table <name>, /reload, /clear, /help');
    return;
  }
  if(name === '/schema'){
    const schema = text.slice(name.length).trim();
    if(!schema){ appendGeminiMsg('model', 'Usage: /schema <name>'); return; }
    const sel = document.getElementById('schema');
    let opt = [...sel.options].find(o => o.value === schema);
    if(!opt){ const o = document.createElement('option'); o.value = schema; o.textContent = schema; sel.appendChild(o); }
    sel.value = schema;
    appendGeminiMsg('user', text);
    appendGeminiMsg('model', 'Schema set to ' + schema);
    updateActiveFooter();
    loadTables();
    return;
  }
  if(name === '/table'){
    const table = text.slice(name.length).trim();
    if(!table){ appendGeminiMsg('model', 'Usage: /table <name>'); return; }
    const sel = document.getElementById('table');
    let opt = [...sel.options].find(o => o.value === table);
    if(!opt){ const o = document.createElement('option'); o.value = table; o.textContent = table; sel.appendChild(o); }
    sel.value = table;
    appendGeminiMsg('user', text);
    appendGeminiMsg('model', 'Table set to ' + table);
    updateActiveFooter();
    loadRows();
    return;
  }
  if(name === '/reload'){
    appendGeminiMsg('user', text);
    const schema = document.getElementById('schema').value || 'public';
    const table = document.getElementById('table').value;
    if(!table){ appendGeminiMsg('model', 'No table selected'); return; }
    const res = await fetch('/crud', { method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({schema, table, action:'list', limit:200}) });
    const j = await res.json();
    loadRows();
    if(!j.ok){ appendGeminiMsg('model', 'Error: ' + (j.error||'failed')); return; }
    const rows = j.data || [];
    if(rows.length === 0){ appendGeminiMsg('model', 'No rows.'); return; }
    const cols = Object.keys(rows[0]);
    let txt = 'Rows (' + rows.length + '):\n' + cols.join(' | ') + '\n' + rows.map(r => cols.map(c => (r[c]===null?'':r[c])).join(' | ')).join('\n');
    appendGeminiMsg('model', txt);
    return;
  }
  if(name === '/clear'){
    document.getElementById('geminiChat').innerHTML = '';
    geminiMessages = [];
    return;
  }
  if(name === '/run' || name === '/cmd'){
    const command = text.slice(name.length).trim();
    if(!command){ appendGeminiMsg('model', 'Usage: /run <command>'); return; }
    input.value = '';
    appendGeminiMsg('user', text);
    const res = await fetch('/gemini/exec', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({command})});
    const j = await res.json();
    if(j.ok){ appendGeminiCmd(j.data.command, j.data.output, j.data.exitCode); }
    else { appendGeminiMsg('model', 'Error: ' + (j.error||'failed')); }
    return;
  }
  appendGeminiMsg('model', 'Unknown slash command. Try /help');
}
async function sendGemini(){
  if(!geminiConnected){ alert('Not connected'); return; }
  const input = document.getElementById('geminiInput');
  const text = input.value.trim();
  if(!text) return;
  if(text.startsWith('/')){ await handleSlashCommand(text); return; }
  input.value = '';
  appendGeminiMsg('user', text);
  geminiMessages.push({role:'user', text});
  const model = document.getElementById('geminiModel').value;
  const res = await fetch('/gemini/chat', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({model, messages: geminiMessages})});
  const j = await res.json();
  if(j.ok){
    if(j.data.commands){ j.data.commands.forEach(c => appendGeminiCmd(c.command, c.output, c.exitCode)); }
    appendGeminiMsg('model', j.data.reply);
    geminiMessages.push({role:'model', text: j.data.reply});
  } else {
    appendGeminiMsg('model', 'Error: ' + (j.error||'failed'));
  }
}
function appendGeminiMsg(role, text){
  const box = document.getElementById('geminiChat');
  const div = document.createElement('div');
  div.style.margin = '6px 0';
  div.style.whiteSpace = 'pre-wrap';
  div.innerHTML = '<b>' + (role==='user'?'You':'Gemini') + ':</b> ' + escapeHtml(text);
  const actions = document.createElement('div');
  actions.style.marginTop = '4px';
  const copyBtn = document.createElement('button');
  copyBtn.textContent = 'Copy';
  copyBtn.style.fontSize = '0.8rem';
  copyBtn.style.padding = '2px 6px';
  copyBtn.onclick = async () => { try { await navigator.clipboard.writeText(text); } catch(e){} };
  const shareBtn = document.createElement('button');
  shareBtn.textContent = 'Share';
  shareBtn.style.fontSize = '0.8rem';
  shareBtn.style.padding = '2px 6px';
  shareBtn.onclick = async () => { if(navigator.share){ try { await navigator.share({text}); } catch(e){} } else { try { await navigator.clipboard.writeText(text); } catch(e){} } };
  actions.appendChild(copyBtn);
  actions.appendChild(shareBtn);
  div.appendChild(actions);
  box.appendChild(div);
  box.scrollTop = box.scrollHeight;
}
function appendGeminiCmd(cmd, output, code){
  const box = document.getElementById('geminiChat');
  const div = document.createElement('div');
  div.style.margin = '6px 0';
  div.style.fontFamily = 'monospace';
  div.style.fontSize = '0.85rem';
  div.style.whiteSpace = 'pre-wrap';
  const full = 'cmd: ' + cmd + '\nexit: ' + code + '\n' + (output||'');
  div.innerHTML = '<b>cmd:</b> ' + escapeHtml(cmd) + '\n<b>exit:</b> ' + code + '\n' + escapeHtml(output||'');
  const actions = document.createElement('div');
  actions.style.marginTop = '4px';
  const copyBtn = document.createElement('button');
  copyBtn.textContent = 'Copy';
  copyBtn.style.fontSize = '0.8rem';
  copyBtn.style.padding = '2px 6px';
  copyBtn.onclick = async () => { try { await navigator.clipboard.writeText(full); } catch(e){} };
  const shareBtn = document.createElement('button');
  shareBtn.textContent = 'Share';
  shareBtn.style.fontSize = '0.8rem';
  shareBtn.style.padding = '2px 6px';
  shareBtn.onclick = async () => { if(navigator.share){ try { await navigator.share({text: full}); } catch(e){} } else { try { await navigator.clipboard.writeText(full); } catch(e){} } };
  actions.appendChild(copyBtn);
  actions.appendChild(shareBtn);
  div.appendChild(actions);
  box.appendChild(div);
  box.scrollTop = box.scrollHeight;
}
const slashCommands = [
  {cmd:'/run', desc:'Jalankan perintah shell'},
  {cmd:'/cmd', desc:'Jalankan perintah shell'},
  {cmd:'/schema', desc:'Pilih skema database'},
  {cmd:'/table', desc:'Pilih tabel'},
  {cmd:'/reload', desc:'Muat ulang baris'},
  {cmd:'/clear', desc:'Bersihkan chat'},
  {cmd:'/help', desc:'Bantuan slash command'}
];
const slashMenu = document.getElementById('geminiSlashMenu');
const geminiInputEl = document.getElementById('geminiInput');
function updateSlashMenu(){
  const val = geminiInputEl.value;
  if(!val.startsWith('/')){ slashMenu.style.display='none'; return; }
  const token = val.split(/\s/)[0].toLowerCase();
  if(val.includes(' ')){ slashMenu.style.display='none'; return; }
  const matches = slashCommands.filter(c => c.cmd.startsWith(token));
  if(matches.length === 0){ slashMenu.style.display='none'; return; }
  slashMenu.innerHTML = matches.map(c => '<div class="slash-item" data-cmd="' + c.cmd + '"><b>' + c.cmd + '</b><span style="color:var(--muted-color,#666);font-size:0.85rem;"> ' + c.desc + '</span></div>').join('');
  slashMenu.style.display = 'block';
  slashMenu.querySelectorAll('.slash-item').forEach(el => {
    el.addEventListener('click', () => { geminiInputEl.value = el.dataset.cmd + ' '; geminiInputEl.focus(); slashMenu.style.display='none'; });
  });
}
geminiInputEl.addEventListener('input', updateSlashMenu);
geminiInputEl.addEventListener('blur', () => setTimeout(() => { slashMenu.style.display='none'; }, 150));

function updateActiveFooter(){
  const s = document.getElementById('schema').value || '-';
  const t = document.getElementById('table').value || '-';
  const el = document.getElementById('activeInfo');
  if(el) el.textContent = 'Schema: ' + s + ' | Table: ' + t;
}
document.getElementById('schema').addEventListener('change', updateActiveFooter);
document.getElementById('table').addEventListener('change', updateActiveFooter);
updateActiveFooter();

document.getElementById('geminiModel').addEventListener('change', connectGemini);
loadSchemas();
loadGeminiStatus();
</script>
</body>
</html>`

func writeJSON(w http.ResponseWriter, v any) {
	enc := json.NewEncoder(w)
	enc.Encode(v)
}

func init() {
	rootCmd.AddCommand(serveCmd)
	serveCmd.Flags().IntVar(&servePort, "port", 8080, "port to listen on")
}
