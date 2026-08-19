package main

import (
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "sync"
)

type Config struct { ID, Name, UUID string }
var mu sync.Mutex
var configs []Config
var xray *exec.Cmd

func uuid() string { b:=make([]byte,16); _,_=rand.Read(b); b[6]=(b[6]&15)|64; b[8]=(b[8]&63)|128; return fmt.Sprintf("%s-%s-%s-%s-%s",hex.EncodeToString(b[:4]),hex.EncodeToString(b[4:6]),hex.EncodeToString(b[6:8]),hex.EncodeToString(b[8:10]),hex.EncodeToString(b[10:])) }
func dataFile() string { return "/data/configs.json" }
func load(){ b,e:=os.ReadFile(dataFile()); if e==nil { _=json.Unmarshal(b,&configs) } }
func save(){ _=os.MkdirAll(filepath.Dir(dataFile()),0755); b,_:=json.MarshalIndent(configs,"","  "); _=os.WriteFile(dataFile(),b,0644) }
func writeXray(){
 clients:=""; for i,c:=range configs { if i>0 { clients+="," }; clients+=fmt.Sprintf(`{"id":"%s","level":0}`,c.UUID) }
 cfg:=fmt.Sprintf(`{"log":{"loglevel":"warning"},"inbounds":[{"port":10000,"listen":"127.0.0.1","protocol":"vless","settings":{"clients":[%s],"decryption":"none"},"streamSettings":{"network":"ws","wsSettings":{"path":"/ray"}}}],"outbounds":[{"protocol":"freedom"}]}`,clients)
 _=os.WriteFile("/tmp/xray.json",[]byte(cfg),0644)
 if xray!=nil { _=xray.Process.Kill() }
 xray=exec.Command("xray","run","-config","/tmp/xray.json"); _=xray.Start()
}
func auth(w http.ResponseWriter,r *http.Request) bool { p:=os.Getenv("ADMIN_PASSWORD"); if p=="" { http.Error(w,"ADMIN_PASSWORD is required",500); return false }; u,_,ok:=r.BasicAuth(); if !ok || u!="admin" || r.Header.Get("Authorization")!="Basic "+basic("admin",p) { w.Header().Set("WWW-Authenticate",`Basic realm="Xray Dashboard"`); http.Error(w,"Unauthorized",401); return false }; return true }
func basic(u,p string) string { return fmt.Sprintf("%s", encodeBasic(u+":"+p)) }
func encodeBasic(s string) string { const t="ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"; out:=""; for i:=0;i<len(s);i+=3 { n:=int(s[i])<<16; if i+1<len(s){n|=int(s[i+1])<<8}; if i+2<len(s){n|=int(s[i+2])}; out+=string(t[(n>>18)&63])+string(t[(n>>12)&63]); if i+1<len(s){out+=string(t[(n>>6)&63])}else{out+="="}; if i+2<len(s){out+=string(t[n&63])}else{out+="="} }; return out }
func api(w http.ResponseWriter,r *http.Request){ if !auth(w,r){return}; w.Header().Set("Content-Type","application/json"); mu.Lock(); defer mu.Unlock(); if r.Method=="GET" { _=json.NewEncoder(w).Encode(configs); return }; if r.Method=="POST" { var v struct{Name string `json:"name"`}; _=json.NewDecoder(r.Body).Decode(&v); if v.Name=="" {v.Name="Config"}; c:=Config{ID:uuid(),Name:v.Name,UUID:uuid()}; configs=append(configs,c); save(); writeXray(); _=json.NewEncoder(w).Encode(c); return }; http.Error(w,"method not allowed",405) }
func main(){ load(); writeXray(); defer func(){if xray!=nil{_=xray.Process.Kill()}}(); http.HandleFunc("/api/configs",api); http.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){ if !auth(w,r){return}; if r.URL.Path!="/" {http.NotFound(w,r);return}; io.WriteString(w,page) }); http.ListenAndServe(":8080",nil) }
const page=`<!doctype html><html><head><meta name="viewport" content="width=device-width,initial-scale=1"><title>Xray Dashboard</title><style>body{font-family:system-ui;background:#0f1115;color:#eee;max-width:800px;margin:40px auto;padding:20px}input,button{padding:12px;border-radius:8px;border:1px solid #333;background:#181b22;color:#fff}button{cursor:pointer;background:#2563eb;border:0}.row{display:flex;gap:10px;margin:20px 0}.card{background:#181b22;padding:18px;border-radius:12px;margin:10px 0}.uuid{font-family:monospace;color:#9ca3af;word-break:break-all}</style></head><body><h1>⚡ Xray Dashboard</h1><div class="row"><input id="name" placeholder="Config name"/><button onclick="create()">+ Create Config</button></div><div id="list"></div><script>async function load(){let r=await fetch('/api/configs');let a=await r.json();document.querySelector('#list').innerHTML=a.map(c=>`<div class="card"><b>${esc(c.Name)}</b><div class="uuid">${c.UUID}</div><div style="margin-top:8px">VLESS WebSocket · path: /ray</div></div>`).join('')||'<p>No configs yet.</p>'}async function create(){let n=document.querySelector('#name').value||'Config';await fetch('/api/configs',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:n})});document.querySelector('#name').value='';load()}function esc(s){return s.replace(/[&<>]/g,m=>({'&':'&amp;','<':'&lt;','>':'&gt;'}[m]))}load()</script></body></html>`