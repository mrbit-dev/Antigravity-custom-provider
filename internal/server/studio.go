package server

import "net/http"

const studioHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>arg-luna Studio</title><style>body{font:14px system-ui,sans-serif;max-width:980px;margin:32px auto;padding:0 16px;background:#111827;color:#e5e7eb}h1{color:#a7f3d0}section{background:#1f2937;padding:16px;margin:12px 0;border-radius:8px}pre{white-space:pre-wrap;overflow:auto}button{padding:8px 12px;margin:4px 8px 4px 0}</style></head><body><h1>arg-luna Studio</h1><p>Read-only local operational view. Control-plane mutations require the authenticated admin API.</p><section><button data-endpoint="/v1/models">Models</button><button data-endpoint="/api/v1/stats">Stats</button><button data-endpoint="/api/v1/activity">Activity</button><button data-endpoint="/api/v1/accounts">Accounts</button><pre id="out">Ready.</pre></section><script>const out=document.getElementById('out');document.querySelectorAll('button').forEach(b=>b.onclick=async()=>{try{const r=await fetch(b.dataset.endpoint);out.textContent=JSON.stringify(await r.json(),null,2)}catch(e){out.textContent=String(e)}})</script></body></html>`

func (s *Server) studio(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(studioHTML))
}
