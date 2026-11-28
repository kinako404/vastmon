package panel

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 收藏的机器：开过机、觉得好用的机器记下来，监控每轮顺带查一次它们现在能不能租。
// 等卡模式（收藏页一个总开关）开着时，任何一台收藏从租不了变成能租就推一条浏览器通知；
// 推送后 10 分钟内自己在收藏的机器上开了机，就当等到了，自动关掉等卡模式。

const favoritesSchema = `
CREATE TABLE IF NOT EXISTS favorites (
	machine_id INTEGER PRIMARY KEY, num_gpus INTEGER, gpu_name TEXT, geo TEXT, cpu_name TEXT,
	note TEXT NOT NULL DEFAULT '', source TEXT NOT NULL DEFAULT '', created INTEGER,
	checked_at INTEGER NOT NULL DEFAULT 0, last_avail_at INTEGER NOT NULL DEFAULT 0,
	offer TEXT NOT NULL DEFAULT '', check_err TEXT NOT NULL DEFAULT ''
);
`

type Favorite struct {
	MachineID   int64  `json:"machine_id"`
	NumGPUs     int    `json:"num_gpus"`
	GPUName     string `json:"gpu_name"`
	Geo         string `json:"geolocation"`
	CPUName     string `json:"cpu_name"`
	Note        string `json:"note"`
	Source      string `json:"source"`
	Created     int64  `json:"created"`
	CheckedAt   int64  `json:"checked_at"`
	LastAvailAt int64  `json:"last_avail_at"`
	CheckErr    string `json:"check_err"`
	// Offer 是最近一次检查时最便宜的可租报价；nil 表示当时租不了。
	Offer *Offer `json:"offer"`
}

func (s *Store) Favorites() ([]Favorite, error) {
	rs, err := s.db.Query(`SELECT machine_id, num_gpus, gpu_name, geo, cpu_name, note, source, created,
		checked_at, last_avail_at, offer, check_err FROM favorites ORDER BY created DESC`)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	out := []Favorite{}
	for rs.Next() {
		var f Favorite
		var offer string
		if err := rs.Scan(&f.MachineID, &f.NumGPUs, &f.GPUName, &f.Geo, &f.CPUName, &f.Note, &f.Source, &f.Created,
			&f.CheckedAt, &f.LastAvailAt, &offer, &f.CheckErr); err != nil {
			return nil, err
		}
		if offer != "" {
			var o Offer
			if err := json.Unmarshal([]byte(offer), &o); err == nil {
				f.Offer = &o
			}
		}
		out = append(out, f)
	}
	return out, rs.Err()
}

// AddFavorite 收藏一台机器并把它移出黑名单；已收藏时只补全空着的信息，给了新原因才覆盖原因，收藏时间不变。
func (s *Store) AddFavorite(f Favorite) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM blacklist WHERE machine_id = ?`, f.MachineID); err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO favorites (machine_id, num_gpus, gpu_name, geo, cpu_name, note, source, created)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(machine_id) DO UPDATE SET
			gpu_name = COALESCE(NULLIF(excluded.gpu_name, ''), gpu_name),
			geo = COALESCE(NULLIF(excluded.geo, ''), geo),
			cpu_name = COALESCE(NULLIF(excluded.cpu_name, ''), cpu_name),
			note = COALESCE(NULLIF(excluded.note, ''), note)`,
		f.MachineID, f.NumGPUs, f.GPUName, f.Geo, f.CPUName, f.Note, f.Source, f.Created)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) RemoveFavorite(machineID int64) error {
	_, err := s.db.Exec(`DELETE FROM favorites WHERE machine_id = ?`, machineID)
	return err
}

func (s *Store) SetFavoriteNote(machineID int64, note string) (bool, error) {
	res, err := s.db.Exec(`UPDATE favorites SET note = ? WHERE machine_id = ?`, note, machineID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// FavoriteMark 是机器列表上“已收藏”标记要用的：机器号和收藏原因。
type FavoriteMark struct {
	MachineID int64  `json:"machine_id"`
	Note      string `json:"note"`
}

func (s *Store) FavoriteMarks() ([]FavoriteMark, error) {
	rs, err := s.db.Query(`SELECT machine_id, note FROM favorites`)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	out := []FavoriteMark{}
	for rs.Next() {
		var m FavoriteMark
		if err := rs.Scan(&m.MachineID, &m.Note); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rs.Err()
}

// favCheckMu 让检查一次只跑一个：监控、收藏、“立即检查”可能同时触发，
// 同时跑会都看到“之前租不了”，等卡通知就会重复。
var favCheckMu sync.Mutex

// CheckFavorites 一次查完所有收藏机器眼下的报价，把结果写回表里；
// 返回这次从租不了变成能租的收藏（Offer 是现在最便宜的报价）。
func CheckFavorites(st *Store, cl *Client, disk float64) ([]Favorite, error) {
	favCheckMu.Lock()
	defer favCheckMu.Unlock()
	favs, err := st.Favorites()
	if err != nil || len(favs) == 0 {
		return nil, err
	}
	ids := make([]int64, len(favs))
	for i, f := range favs {
		ids[i] = f.MachineID
	}
	now := time.Now().Unix()
	offers, err := cl.search(map[string]any{
		"machine_id":        map[string]any{"in": ids},
		"rentable":          map[string]any{"eq": true},
		"rented":            map[string]any{"eq": false},
		"type":              "on-demand",
		"limit":             1000,
		"allocated_storage": disk,
		"order":             [][]string{{"dph_total", "asc"}},
	})
	if err != nil {
		if _, e := st.db.Exec(`UPDATE favorites SET checked_at = ?, check_err = ?`, now, err.Error()); e != nil {
			log.Printf("记录收藏检查失败: %v", e)
		}
		return nil, err
	}
	// 每台机器取最便宜的报价，优先和收藏时同样的卡数。
	best := map[int64]Offer{}
	want := map[int64]int{}
	for _, f := range favs {
		want[f.MachineID] = f.NumGPUs
	}
	for _, o := range offers {
		cur, ok := best[o.MachineID]
		match := o.NumGPUs == want[o.MachineID]
		curMatch := ok && cur.NumGPUs == want[o.MachineID]
		if !ok || (match && !curMatch) || (match == curMatch && o.Dph < cur.Dph) {
			best[o.MachineID] = o
		}
	}
	tx, err := st.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var freed []Favorite
	for _, f := range favs {
		o, ok := best[f.MachineID]
		if !ok {
			if _, err := tx.Exec(`UPDATE favorites SET checked_at = ?, offer = '', check_err = '' WHERE machine_id = ?`, now, f.MachineID); err != nil {
				return nil, err
			}
			continue
		}
		raw := o.Raw
		if raw == "" {
			b, err := json.Marshal(o)
			if err != nil {
				return nil, err
			}
			raw = string(b)
		}
		if _, err := tx.Exec(`UPDATE favorites SET checked_at = ?, last_avail_at = ?, offer = ?, check_err = '',
			gpu_name = ?, geo = ?, cpu_name = ? WHERE machine_id = ?`,
			now, now, raw, o.GPUName, o.Geo, o.CPUName, f.MachineID); err != nil {
			return nil, err
		}
		if f.Offer == nil {
			f.Offer = &o
			freed = append(freed, f)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return freed, nil
}

// waitAutoOff 是推送后多久内在收藏的机器上开机算“等到了”。
const waitAutoOff = 10 * 60

// waitMode 存在 settings 的 wait_mode 里。
type waitMode struct {
	On         bool   `json:"on"`
	Since      int64  `json:"since"`       // 这次打开的时间
	NotifiedAt int64  `json:"notified_at"` // 最近一次推送等卡通知的时间
	OffAt      int64  `json:"off_at"`      // 上次自动关闭的时间
	OffReason  string `json:"off_reason"`
}

var waitMu sync.Mutex

func (s *Server) waitMode() waitMode {
	var m waitMode
	if _, err := s.st.Get("wait_mode", &m); err != nil {
		log.Printf("读取等卡模式失败: %v", err)
	}
	return m
}

func (s *Server) updateWait(fn func(*waitMode) bool) (waitMode, error) {
	waitMu.Lock()
	defer waitMu.Unlock()
	m := s.waitMode()
	if !fn(&m) {
		return m, nil
	}
	return m, s.st.Set("wait_mode", m)
}

// rentedFavorite 在自己在机器 machineID 上开了机时调用，开机时间在 [from, to] 之间
// （确切知道时两个一样）：等卡模式开着、这是收藏的机器、开机在推送后 10 分钟内，
// 就自动关掉等卡模式。
func (s *Server) rentedFavorite(machineID, instanceID, from, to int64) {
	var fav bool
	if err := s.st.db.QueryRow(`SELECT COUNT(*) > 0 FROM favorites WHERE machine_id = ?`, machineID).Scan(&fav); err != nil || !fav {
		return
	}
	off := false
	m, err := s.updateWait(func(m *waitMode) bool {
		if !m.On || m.NotifiedAt == 0 || to < m.NotifiedAt || from > m.NotifiedAt+waitAutoOff {
			return false
		}
		m.On, m.OffAt, off = false, time.Now().Unix(), true
		m.OffReason = fmt.Sprintf("推送后约 %s在收藏的机器 %d 上开了机（实例 %d）", fmtMinutes(max(from, m.NotifiedAt)-m.NotifiedAt), machineID, instanceID)
		return true
	})
	if err != nil {
		log.Printf("关闭等卡模式失败: %v", err)
		return
	}
	if off {
		log.Printf("等卡模式已自动关闭：%s", m.OffReason)
	}
}

func fmtMinutes(sec int64) string {
	if sec < 60 {
		return fmt.Sprintf("%d 秒", max(sec, 0))
	}
	return fmt.Sprintf("%d 分钟", sec/60)
}

// notifyFreed 给等到的卡推一条通知（同一轮空出好几台就合在一条里），点开到收藏页。
func (s *Server) notifyFreed(freed []Favorite) {
	if len(freed) == 0 {
		return
	}
	lines := make([]string, len(freed))
	for i, f := range freed {
		o := f.Offer
		lines[i] = fmt.Sprintf("机器 %d · %d× %s · $%.3f/h · 流量 ↓$%.1f ↑$%.1f /TB", f.MachineID, o.NumGPUs, o.GPUName, o.Dph, o.DownTB, o.UpTB)
		if f.Note != "" {
			lines[i] += "（" + f.Note + "）"
		}
	}
	title := "等的卡空出来了"
	if len(freed) > 1 {
		title = fmt.Sprintf("等的卡空出来了 %d 台", len(freed))
	}
	s.notify("wait", title, strings.Join(lines, "\n"), "#/favorites")
}

// runFavoriteCheck 检查收藏，等卡模式开着就推通知；监控每轮和收藏页的操作都走这里。
func (s *Server) runFavoriteCheck() error {
	freed, err := CheckFavorites(s.st, s.cl, s.mon.disk)
	if len(freed) > 0 {
		m, e := s.updateWait(func(m *waitMode) bool {
			if !m.On {
				return false
			}
			m.NotifiedAt = time.Now().Unix()
			return true
		})
		if e != nil {
			log.Printf("记录等卡通知失败: %v", e)
		}
		if m.On {
			s.notifyFreed(freed)
		}
	}
	return err
}

func (s *Server) favorites(w http.ResponseWriter, r *http.Request) {
	s.writeMarks(w)
}

func (s *Server) addFavorite(w http.ResponseWriter, r *http.Request) {
	var f Favorite
	if !decodeBody(w, r, &f) {
		return
	}
	if f.MachineID <= 0 {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "缺少机器号")
		return
	}
	if f.NumGPUs <= 0 {
		f.NumGPUs = 1
	}
	f.Source = strings.TrimSpace(f.Source)
	f.Note = strings.TrimSpace(f.Note)
	if len([]rune(f.Note)) > 200 {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "收藏原因最多 200 个字符")
		return
	}
	f.Created = time.Now().Unix()
	if err := s.st.AddFavorite(f); err != nil {
		s.fail(w, err)
		return
	}
	go func() {
		if err := s.runFavoriteCheck(); err != nil {
			log.Printf("检查收藏机器失败: %v", err)
		}
	}()
	s.writeMarks(w)
}

func favoriteID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("mid"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "机器号不对")
		return 0, false
	}
	return id, true
}

func (s *Server) removeFavorite(w http.ResponseWriter, r *http.Request) {
	id, ok := favoriteID(w, r)
	if !ok {
		return
	}
	if err := s.st.RemoveFavorite(id); err != nil {
		s.fail(w, err)
		return
	}
	s.writeMarks(w)
}

func (s *Server) favoriteNote(w http.ResponseWriter, r *http.Request) {
	id, ok := favoriteID(w, r)
	if !ok {
		return
	}
	var body struct {
		Note string `json:"note"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	note := strings.TrimSpace(body.Note)
	if len([]rune(note)) > 200 {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "收藏原因最多 200 个字符")
		return
	}
	found, err := s.st.SetFavoriteNote(id, note)
	if err != nil {
		s.fail(w, err)
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "没有收藏这台机器")
		return
	}
	s.writeMarks(w)
}

func (s *Server) favoriteWait(w http.ResponseWriter, r *http.Request) {
	var body struct {
		On bool `json:"on"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if _, err := s.updateWait(func(m *waitMode) bool {
		if m.On == body.On {
			return false
		}
		m.On = body.On
		if body.On {
			m.Since, m.NotifiedAt = time.Now().Unix(), 0
		}
		return true
	}); err != nil {
		s.fail(w, err)
		return
	}
	s.writeMarks(w)
}

func (s *Server) checkFavorites(w http.ResponseWriter, r *http.Request) {
	if err := s.runFavoriteCheck(); err != nil {
		writeError(w, http.StatusBadGateway, "VAST", "检查失败："+err.Error())
		return
	}
	s.writeMarks(w)
}
