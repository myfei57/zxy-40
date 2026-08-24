package console

import (
	"fmt"
	"net/http"

	"lineuav/internal/route"
)

func writePage(w http.ResponseWriter, title, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="zh">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>%s</title>
<style>
body{font-family:system-ui,sans-serif;margin:0;background:#f4f6f8;color:#1c2733}
header{background:#123a5c;color:#fff;padding:14px 22px;display:flex;align-items:center;gap:18px}
header h1{font-size:18px;margin:0}
nav a{color:#cfe3f5;text-decoration:none;margin-right:14px}
main{max-width:1100px;margin:22px auto;padding:0 16px}
table{width:100%%;border-collapse:collapse;background:#fff;box-shadow:0 1px 3px rgba(0,0,0,.12)}
th,td{padding:8px 10px;border-bottom:1px solid #e3e8ee;text-align:left;font-size:13px}
th{background:#eef3f8}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:16px}
.card{background:#fff;padding:18px;border-radius:8px;box-shadow:0 1px 3px rgba(0,0,0,.12);color:#123a5c;text-decoration:none}
.card h2{font-size:16px;margin:0 0 6px}
.card p{font-size:13px;color:#5b6b7a;margin:0}
code{font-family:ui-monospace,monospace;font-size:12px}
</style>
</head>
<body>
<header>
<h1>LineUAV 控制台</h1>
<nav><a href="/">首页</a><a href="/tasks">任务</a><a href="/routes">航线</a><a href="/media">影像</a><a href="/defects">缺陷</a></nav>
</header>
<main>%s</main>
</body>
</html>`, title, body)
}

func (s *Server) handleTasksPage(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.app.Tasks.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	rows := ""
	for _, t := range tasks {
		rows += fmt.Sprintf(
			"<tr><td><code>%s</code></td><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%d</td><td>%d</td><td>%s</td></tr>",
			t.ID, t.LineID, t.RouteID, t.DroneID, t.Status, t.Cursor, t.RequeueCount,
			t.CreatedAt.Format("2006-01-02 15:04"),
		)
	}
	writePage(w, "巡检任务", "<table><tr><th>ID</th><th>线路</th><th>航线</th><th>无人机</th><th>状态</th><th>游标</th><th>复检次数</th><th>创建时间</th></tr>"+rows+"</table>")
}

func (s *Server) handleRoutesPage(w http.ResponseWriter, r *http.Request) {
	routes, err := s.app.Routes.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	rows := ""
	for _, rt := range routes {
		rows += fmt.Sprintf(
			"<tr><td><code>%s</code></td><td>%s</td><td>%d</td><td>%d</td><td>%s</td></tr>",
			rt.ID, rt.LineID, rt.Version, route.WaypointCount(rt), rt.PlannedAt.Format("2006-01-02 15:04"),
		)
	}
	writePage(w, "航线", "<table><tr><th>ID</th><th>线路</th><th>版本</th><th>航点数</th><th>规划时间</th></tr>"+rows+"</table>")
}

func (s *Server) handleMediaPage(w http.ResponseWriter, r *http.Request) {
	items, err := s.app.Media.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	rows := ""
	for _, m := range items {
		verified := "否"
		if m.Verified {
			verified = "是"
		}
		durable := "否"
		if s.app.AckService.Durable(m.ID) {
			durable = "是"
		}
		rows += fmt.Sprintf(
			"<tr><td><code>%s</code></td><td>%s</td><td>%s</td><td>%s</td><td>%dx%d</td><td>%s</td><td>%s</td></tr>",
			m.ID, m.TaskID, m.TowerID, m.RotationTag, m.Width, m.Height, verified, durable,
		)
	}
	writePage(w, "影像", "<table><tr><th>ID</th><th>任务</th><th>塔位</th><th>方向标记</th><th>尺寸</th><th>已核验</th><th>回执落盘</th></tr>"+rows+"</table>")
}

func (s *Server) handleDefectsPage(w http.ResponseWriter, r *http.Request) {
	items, err := s.app.Defects.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	rows := ""
	for _, d := range items {
		rows += fmt.Sprintf(
			"<tr><td><code>%s</code></td><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>(%d,%d)-(%d,%d)</td><td>%s</td></tr>",
			d.ID, d.TaskID, d.TowerID, d.Kind, d.Severity, d.Box.Left, d.Box.Top, d.Box.Right, d.Box.Bottom, d.Status,
		)
	}
	writePage(w, "缺陷", "<table><tr><th>ID</th><th>任务</th><th>塔位</th><th>类型</th><th>严重度</th><th>标注框</th><th>状态</th></tr>"+rows+"</table>")
}
