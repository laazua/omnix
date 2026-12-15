package cloudsandbox

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Server struct {
	store    *Store
	user     string
	password string
	mu       sync.Mutex
	sessions map[string]bool
}

func NewServer(store *Store, user, password string) *Server {
	return &Server{store: store, user: user, password: password, sessions: map[string]bool{}}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /login", s.handleLoginPage)
	mux.HandleFunc("POST /login", s.handleLogin)
	mux.HandleFunc("POST /logout", s.handleLogout)
	mux.HandleFunc("GET /", s.handleIndex)
	mux.HandleFunc("GET /api/instances", s.auth(s.handleList))
	mux.HandleFunc("POST /api/instances", s.auth(s.handleCreate))
	mux.HandleFunc("PUT /api/instances/{id}", s.auth(s.handleUpdate))
	mux.HandleFunc("DELETE /api/instances/{id}", s.auth(s.handleDelete))
	// mock API for Omnix (no auth, local sandbox)
	mux.HandleFunc("GET /mock/{provider}/instances", s.handleMockList)
	return mux
}

func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("sb_session")
		if err != nil || !s.validSession(c.Value) {
			http.Error(w, "未登录", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func (s *Server) validSession(v string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessions[v]
}

func (s *Server) setSession(v string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ok {
		s.sessions[v] = true
	} else {
		delete(s.sessions, v)
	}
}

var randRead = rand.Read

func newToken() (string, error) {
	b := make([]byte, 16)
	if _, err := randRead(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func isInsecurePassword(v string) bool {
	v = strings.TrimSpace(v)
	return v == "" || v == "admin123"
}

func (s *Server) handleLoginPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = loginTpl.Execute(w, map[string]any{})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", 400)
		return
	}
	user := strings.TrimSpace(r.FormValue("username"))
	pass := r.FormValue("password")
	if strings.TrimSpace(s.user) == "" || isInsecurePassword(s.password) || user != s.user || pass != s.password {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(401)
		_ = loginTpl.Execute(w, map[string]any{"Error": "用户名或密码错误"})
		return
	}
	tok, err := newToken()
	if err != nil {
		http.Error(w, "登录失败", http.StatusInternalServerError)
		return
	}
	s.setSession(tok, true)
	http.SetCookie(w, &http.Cookie{Name: "sb_session", Value: tok, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, "/", http.StatusFound)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("sb_session"); err == nil {
		s.setSession(c.Value, false)
	}
	http.SetCookie(w, &http.Cookie{Name: "sb_session", Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/login", http.StatusFound)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	c, err := r.Cookie("sb_session")
	if err != nil || !s.validSession(c.Value) {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = indexTpl.Execute(w, map[string]any{"User": s.user})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func readJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.List(r.URL.Query().Get("provider"), r.URL.Query().Get("region"))
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	if items == nil {
		items = []Instance{}
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var in Instance
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
		return
	}
	id, err := s.store.Create(in)
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 201, map[string]any{"id": id})
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": "id 无效"})
		return
	}
	var in Instance
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
		return
	}
	if err := s.store.Update(id, in); err != nil {
		writeJSON(w, 400, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": "id 无效"})
		return
	}
	if err := s.store.Delete(id); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// Mock API for Omnix sync. No auth (local sandbox).
func (s *Server) handleMockList(w http.ResponseWriter, r *http.Request) {
	provider := r.PathValue("provider")
	switch provider {
	case "aliyun", "tencent", "aws":
	default:
		writeJSON(w, 404, map[string]any{"error": "unknown provider"})
		return
	}
	items, err := s.store.List(provider, r.URL.Query().Get("region"))
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		out = append(out, map[string]any{
			"external_id": it.ExternalID,
			"name":        it.Name,
			"spec":        it.Spec,
			"public_ip":   it.PublicIP,
			"private_ip":  it.PrivateIP,
			"region":      it.Region,
			"status":      mapStatus(it.Status),
		})
	}
	writeJSON(w, 200, map[string]any{"items": out})
}

func mapStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "running", "在用":
		return "在用"
	case "stopped", "空闲":
		return "空闲"
	default:
		if strings.TrimSpace(s) == "" {
			return "维护中"
		}
		return s
	}
}

var loginTpl = template.Must(template.New("login").Parse(`<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Cloud Sandbox 登录</title>
<style>
body{font-family:system-ui,sans-serif;background:#f6f7f9;margin:0;display:flex;min-height:100vh;align-items:center;justify-content:center;color:#1f2937}
.card{background:#fff;border:1px solid #e5e7eb;border-radius:10px;padding:28px;width:320px}
h1{margin:0 0 16px;font-size:20px}label{display:block;margin:10px 0 4px;font-size:14px}
input{width:100%;padding:9px 10px;border:1px solid #d1d5db;border-radius:6px;box-sizing:border-box}
button{margin-top:16px;width:100%;padding:10px;border:none;border-radius:6px;background:#2563eb;color:#fff;font-size:14px;cursor:pointer}
.err{color:#b91c1c;font-size:13px;margin-top:10px}.muted{color:#6b7280;font-size:12px;margin-top:14px}
</style></head>
<body><div class="card">
<h1>模拟云平台</h1>
<form method="post" action="/login">
<label>用户名</label><input name="username" autocomplete="username">
<label>密码</label><input name="password" type="password" autocomplete="current-password">
<button type="submit">登录</button>
</form>
{{if .Error}}<div class="err">{{.Error}}</div>{{end}}
<div class="muted">独立沙盒环境，用于创建测试云资源。</div>
</div></body></html>`))

var indexTpl = template.Must(template.New("index").Parse(`<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Cloud Sandbox</title>
<style>
body{font-family:system-ui,sans-serif;background:#f6f7f9;margin:0;color:#1f2937}
.top{background:#fff;border-bottom:1px solid #e5e7eb;padding:12px 20px;display:flex;justify-content:space-between;align-items:center}
.top h1{margin:0;font-size:18px}.muted{color:#6b7280;font-size:13px}
.wrap{max-width:1100px;margin:20px auto;padding:0 16px}
.tabs{display:flex;gap:8px;margin-bottom:14px}
.tab{padding:8px 14px;border:1px solid #d1d5db;border-radius:6px;background:#fff;cursor:pointer;font-size:14px}
.tab.active{background:#2563eb;color:#fff;border-color:#2563eb}
.panel{background:#fff;border:1px solid #e5e7eb;border-radius:10px;padding:16px}
.row{display:flex;gap:8px;flex-wrap:wrap;align-items:end;margin-bottom:14px}
.row label{font-size:13px;display:flex;flex-direction:column;gap:4px}
.row input,.row select{padding:8px;border:1px solid #d1d5db;border-radius:6px;font-size:13px}
button{padding:8px 12px;border:1px solid #d1d5db;border-radius:6px;background:#fff;cursor:pointer;font-size:13px}
button.primary{background:#2563eb;color:#fff;border-color:#2563eb}
button.danger{color:#b91c1c}
table{width:100%;border-collapse:collapse;font-size:13px}
th,td{padding:8px;border-bottom:1px solid #e5e7eb;text-align:left;vertical-align:top}
th{color:#6b7280;font-weight:600}
.msg{margin:10px 0;font-size:13px}.err{color:#b91c1c}.ok{color:#047857}
a.btnlink{color:#2563eb;cursor:pointer;text-decoration:underline;background:none;border:none;padding:0;font-size:13px}
</style></head>
<body>
<div class="top"><div><h1>模拟云平台控制台</h1><div class="muted">当前用户：{{.User}} · 数据仅保存在本地沙盒</div></div>
<form method="post" action="/logout"><button type="submit">退出</button></form></div>
<div class="wrap">
  <div class="tabs">
    <button class="tab active" data-p="aliyun" onclick="switchP('aliyun')">阿里云</button>
    <button class="tab" data-p="tencent" onclick="switchP('tencent')">腾讯云</button>
    <button class="tab" data-p="aws" onclick="switchP('aws')">AWS</button>
  </div>
  <div class="panel">
    <h3 id="formTitle" style="margin:0 0 10px;font-size:15px">新增实例</h3>
    <div class="row">
      <input type="hidden" id="id">
      <label>实例ID<input id="external_id" placeholder="i-xxx"></label>
      <label>名称<input id="name" placeholder="web-01"></label>
      <label>规格<input id="spec" placeholder="2c4g"></label>
      <label>公网IP<input id="public_ip" placeholder="1.2.3.4"></label>
      <label>内网IP<input id="private_ip" placeholder="10.0.0.1"></label>
      <label>Region<input id="region" placeholder="cn-hangzhou"></label>
      <label>状态<select id="status"><option value="在用">在用</option><option value="空闲">空闲</option><option value="维护中">维护中</option></select></label>
      <button class="primary" onclick="save()">保存</button>
      <button onclick="resetForm()">清空</button>
    </div>
    <div id="msg" class="msg"></div>
    <table>
      <thead><tr><th>ID</th><th>实例ID</th><th>名称</th><th>规格</th><th>公网IP</th><th>内网IP</th><th>Region</th><th>状态</th><th>操作</th></tr></thead>
      <tbody id="tbody"></tbody>
    </table>
  </div>
  <div class="muted" style="margin-top:12px">Omnix 同步 endpoint 示例：<code id="ep"></code></div>
</div>
<script>
let provider='aliyun';
function switchP(p){provider=p;document.querySelectorAll('.tab').forEach(t=>t.classList.toggle('active',t.dataset.p===p));document.getElementById('ep').textContent=location.origin;resetForm();load();}
function msg(t,cls){const el=document.getElementById('msg');el.className='msg '+(cls||'');el.textContent=t;}
async function load(){
  const r=await fetch('/api/instances?provider='+encodeURIComponent(provider));
  const d=await r.json();
  const tb=document.getElementById('tbody'); tb.innerHTML='';
  (d.items||[]).forEach(it=>{
    const tr=document.createElement('tr');
    tr.innerHTML='<td>'+it.id+'</td><td>'+esc(it.external_id)+'</td><td>'+esc(it.name)+'</td><td>'+esc(it.spec)+'</td><td>'+esc(it.public_ip)+'</td><td>'+esc(it.private_ip)+'</td><td>'+esc(it.region)+'</td><td>'+esc(it.status)+'</td>'+
    '<td><button onclick="edit('+it.id+')">编辑</button> <button class="danger" onclick="delItem('+it.id+')">删除</button></td>';
    tr.dataset.item=JSON.stringify(it);
    tb.appendChild(tr);
  });
}
function esc(s){return (s||'').replace(/[&<>"']/g,c=>({ '&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;' }[c]));}
function edit(id){
  const tr=[...document.querySelectorAll('#tbody tr')].find(r=>JSON.parse(r.dataset.item).id===id); if(!tr) return;
  const it=JSON.parse(tr.dataset.item);
  ['id','external_id','name','spec','public_ip','private_ip','region','status'].forEach(k=>document.getElementById(k).value=it[k]||'');
  document.getElementById('formTitle').textContent='编辑实例 #'+id;
}
function resetForm(){['id','external_id','name','spec','public_ip','private_ip','region'].forEach(k=>document.getElementById(k).value='');document.getElementById('status').value='在用';document.getElementById('formTitle').textContent='新增实例';}
async function save(){
  const body={provider,external_id:v('external_id'),name:v('name'),spec:v('spec'),public_ip:v('public_ip'),private_ip:v('private_ip'),region:v('region'),status:v('status')};
  const id=v('id');
  const r=await fetch(id?('/api/instances/'+id):'/api/instances',{method:id?'PUT':'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
  const d=await r.json().catch(()=>({}));
  if(!r.ok){msg(d.error||'保存失败','err');return;}
  msg('保存成功','ok'); resetForm(); load();
}
async function delItem(id){ if(!confirm('确认删除？')) return; const r=await fetch('/api/instances/'+id,{method:'DELETE'}); if(!r.ok){msg('删除失败','err');return;} msg('已删除','ok'); load(); }
function v(id){return document.getElementById(id).value.trim();}
switchP('aliyun');
</script>
</body></html>`))
