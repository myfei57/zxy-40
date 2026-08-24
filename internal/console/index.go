package console

import "net/http"

// handleIndex renders the console home page with links to every module.
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	body := `<div class="grid">
		<a class="card" href="/tasks"><h2>巡检任务</h2><p>任务生命周期、恢复与完成状态</p></a>
		<a class="card" href="/routes"><h2>航线</h2><p>按杆塔序列与塔高编排的巡检航线</p></a>
		<a class="card" href="/media"><h2>影像</h2><p>回传落盘、确认游标与完整性</p></a>
		<a class="card" href="/defects"><h2>缺陷</h2><p>缺陷识别、去重与标注框</p></a>
	</div>`
	writePage(w, "LineUAV 控制台", body)
}
