package adapters

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"go_talent/auth"
	"go_talent/project/core"
	skillCore "go_talent/skill_matrix/core"
	userAdapters "go_talent/user/adapters"
	userCore "go_talent/user/core"

	embedded "github.com/fergusstrange/embedded-postgres"
	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const testKey = "unit-test-only"

var (
	db      *gorm.DB
	app     *fiber.App
	tokens  = userAdapters.NewJwtTokenService(testKey, time.Hour)
	expired = userAdapters.NewJwtTokenService(testKey, -time.Hour)
)

const (
	emp1 = uint(1)
	emp2 = uint(2)
	emp3 = uint(3)
	lead = uint(4)
	mgr  = uint(5)
)

var roles = map[uint]uint{emp1: 1, emp2: 1, emp3: 1, lead: 2, mgr: 3}

type M = map[string]any

// ใช้ PostgreSQL ชั่วคราวในเครื่อง ไม่อ่าน .env จึงไม่แตะฐานข้อมูลจริง
func TestMain(m *testing.M) { os.Exit(run(m)) }

func run(m *testing.M) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	must(err)
	port := l.Addr().(*net.TCPAddr).Port
	must(l.Close())
	dir, err := os.MkdirTemp("", "pgtest")
	must(err)
	defer os.RemoveAll(dir)
	pg := embedded.NewDatabase(embedded.DefaultConfig().Port(uint32(port)).RuntimePath(dir).Logger(io.Discard))
	must(pg.Start())
	defer pg.Stop()

	db, err = gorm.Open(postgres.Open(fmt.Sprintf(
		"host=localhost user=postgres password=postgres dbname=postgres port=%d sslmode=disable", port)), &gorm.Config{})
	must(err)
	must(db.AutoMigrate(&userCore.User{}, &skillCore.Skill{}))
	must(db.Exec("CREATE TABLE job_position (id bigserial PRIMARY KEY, name text, is_active boolean DEFAULT true)").Error)
	must(db.Exec("INSERT INTO job_position (name) VALUES ('Frontend Engineer')").Error)
	for id := emp1; id <= mgr; id++ {
		must(db.Create(&userCore.User{ID: id, Email: fmt.Sprint(id), FirstName: "F", LastName: "L", RoleID: roles[id]}).Error)
	}
	must(db.Create(&skillCore.Skill{Name: "React", UserID: emp1}).Error)
	must(Migrate(db))
	must(Migrate(db)) // ต้องรันซ้ำได้

	app = fiber.New()
	NewHttpProjectHandler(core.NewProjectService(NewGormProjectRepository(db))).
		RegisterRoutes(app, auth.RequireAuth(testKey))
	return m.Run()
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func reset() {
	must(db.Exec("TRUNCATE projects, project_skills, assignments, assignment_logs RESTART IDENTITY").Error)
}

func tokenFor(svc userCore.TokenService, user uint) string {
	s, _, err := svc.Generate(userCore.User{ID: user, RoleID: roles[user]})
	must(err)
	return s
}

// send ไม่เรียก t.Fatal จึงใช้ใน goroutine ได้
func send(tok, method, path string, body any) (int, []byte, error) {
	var buf []byte
	if s, ok := body.(string); ok {
		buf = []byte(s)
	} else if body != nil {
		buf, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	res, err := app.Test(req, fiber.TestConfig{Timeout: 20 * time.Second})
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	out, err := io.ReadAll(res.Body)
	return res.StatusCode, out, err
}

func call(t *testing.T, user uint, method, path string, body any, want int) []byte {
	t.Helper()
	code, out, err := send(tokenFor(tokens, user), method, path, body)
	if err != nil || code != want {
		t.Fatalf("%s %s: got %d want %d: %s %v", method, path, code, want, out, err)
	}
	return out
}

func decode[T any](t *testing.T, b []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	return v
}

func body(over M) M {
	b := M{"name": "Portal", "skills": []string{"React"}, "job_position_id": 1, "team_size": 1, "priority": "high"}
	for k, v := range over {
		b[k] = v
	}
	return b
}

func newProject(t *testing.T, size int) string {
	t.Helper()
	p := decode[core.ProjectResponse](t, call(t, lead, "POST", "/projects", body(M{"team_size": size}), 201))
	return fmt.Sprintf("/projects/%d", p.ID)
}

func getProject(t *testing.T, path string) core.ProjectResponse {
	t.Helper()
	return decode[core.ProjectResponse](t, call(t, emp1, "GET", path, nil, 200))
}

func listAssignments(t *testing.T, user uint, query string) []core.AssignmentResponse {
	t.Helper()
	return decode[[]core.AssignmentResponse](t, call(t, user, "GET", "/assignments"+query, nil, 200))
}

func invites(users ...uint) M {
	list := []M{}
	for _, u := range users {
		list = append(list, M{"user_id": u, "match_score": 88})
	}
	return M{"invites": list}
}

func invite(t *testing.T, project string, users ...uint) []string {
	t.Helper()
	paths := []string{}
	for _, a := range decode[[]core.AssignmentResponse](t, call(t, lead, "POST", project+"/assignments", invites(users...), 201)) {
		paths = append(paths, fmt.Sprintf("/assignments/%d", a.ID))
	}
	return paths
}

func answer(t *testing.T, user uint, path, status string, want int) []byte {
	t.Helper()
	return call(t, user, "PUT", path, M{"status": status, "decline_reason": "busy"}, want)
}

func wantStatus(t *testing.T, project, want string) {
	t.Helper()
	if got := getProject(t, project).Status; got != want {
		t.Fatalf("project status %s want %s", got, want)
	}
}

func TestPermissions(t *testing.T) {
	reset()
	p := newProject(t, 2)
	a := invite(t, p, emp1)[0]
	routes := []struct {
		method, path string
		body         any
		managersOnly bool
	}{
		{"GET", "/projects", nil, false}, {"GET", p, nil, false}, {"GET", "/assignments", nil, false},
		{"POST", "/projects", body(nil), true}, {"PUT", p, body(nil), true}, {"DELETE", p, nil, true},
		{"POST", p + "/end", nil, true}, {"POST", p + "/assignments", invites(emp2), true},
		{"PUT", a, M{"status": "accepted"}, false},
	}
	for _, r := range routes {
		for _, tok := range []string{"", tokenFor(expired, mgr)} {
			if code, out, err := send(tok, r.method, r.path, r.body); err != nil || code != 401 {
				t.Errorf("%s %s: %d %s %v", r.method, r.path, code, out, err)
			}
		}
		if r.managersOnly {
			call(t, emp1, r.method, r.path, r.body, 403)
		}
	}
	for _, u := range []uint{emp1, lead, mgr} {
		call(t, u, "GET", "/projects", nil, 200)
		call(t, u, "GET", p, nil, 200)
	}
	for _, u := range []uint{emp2, lead, mgr} {
		answer(t, u, a, "accepted", 403)
	}
	// lead แก้ / เชิญ / จบ โปรเจกต์ของคนอื่นได้
	m := decode[core.ProjectResponse](t, call(t, mgr, "POST", "/projects", body(nil), 201))
	mp := fmt.Sprintf("/projects/%d", m.ID)
	call(t, lead, "PUT", mp, body(nil), 200)
	invite(t, mp, emp1)
	call(t, lead, "POST", mp+"/end", nil, 200)
	call(t, mgr, "POST", p+"/assignments", invites(emp2), 201)
}

func TestProjectCRUDAndValidation(t *testing.T) {
	reset()
	for _, c := range []struct {
		field string
		value any
	}{
		{"name", "  "}, {"name", strings.Repeat("ก", 151)}, {"team_size", 0}, {"priority", "urgent"},
		{"job_position_id", 0}, {"job_position_id", 999},
		{"skills", []string{}}, {"skills", []string{" "}}, {"skills", []string{"Go", " gO "}},
	} {
		r := decode[struct{ Fields map[string]string }](t, call(t, lead, "POST", "/projects", body(M{c.field: c.value}), 422))
		if len(r.Fields) != 1 || r.Fields[c.field] == "" {
			t.Errorf("%s: %v", c.field, r)
		}
	}
	call(t, lead, "POST", "/projects", "{bad", 400)
	call(t, lead, "GET", "/projects/abc", nil, 400)
	call(t, lead, "GET", "/projects?status=x", nil, 422)
	call(t, lead, "GET", "/projects?priority=x", nil, 422)
	if l := string(call(t, lead, "GET", "/projects", nil, 200)); l != "[]" {
		t.Fatal("failed creates must not persist", l)
	}

	p := decode[core.ProjectResponse](t, call(t, lead, "POST", "/projects", body(M{
		"name": " " + strings.Repeat("ก", 150) + " ", "skills": []string{" rEACT ", "Free Text"},
		"status": "completed", "owner_id": mgr, "ended_at": "2026-01-01T00:00:00Z"}), 201))
	if p.Status != "matching" || p.OwnerID != lead || p.EndedAt != nil || p.Client != "Internal" ||
		p.JobPosition != "Frontend Engineer" || strings.Join(p.Skills, ",") != "React,Free Text" ||
		p.CreatedAt.Location() != time.UTC {
		t.Fatalf("%+v", p)
	}
	path := fmt.Sprintf("/projects/%d", p.ID)
	u := decode[core.ProjectResponse](t, call(t, mgr, "PUT", path, body(M{
		"name": "100% done", "client": "Acme", "skills": []string{"Vue", "react"}, "status": "completed"}), 200))
	if strings.Join(u.Skills, ",") != "Vue,React" || u.Status != "matching" || u.OwnerID != lead {
		t.Fatalf("%+v", u)
	}
	call(t, lead, "PUT", path, body(M{"skills": []string{"A", "a"}}), 422)
	if strings.Join(getProject(t, path).Skills, ",") != "Vue,React" {
		t.Fatal("failed update must not change skills")
	}

	newProject(t, 1)
	for q, n := range map[string]int{"": 2, "?search=aCm": 1, "?search=100%25": 1, "?search=_": 0,
		"?status=matching": 2, "?status=staffed": 0, "?priority=low": 0, "?priority=high": 2} {
		items := decode[[]core.ProjectResponse](t, call(t, emp1, "GET", "/projects"+q, nil, 200))
		if len(items) != n {
			t.Errorf("%s: %d want %d", q, len(items), n)
		} else if q == "" && items[0].ID < items[1].ID {
			t.Error("newest must be first")
		}
	}

	call(t, lead, "DELETE", path, nil, 204)
	call(t, lead, "GET", path, nil, 404)
	call(t, lead, "PUT", path, body(nil), 404)
	call(t, lead, "DELETE", path, nil, 404)
	call(t, lead, "POST", path+"/end", nil, 404)
	call(t, lead, "POST", path+"/assignments", invites(emp1), 404)
	if n := len(decode[[]core.ProjectResponse](t, call(t, emp1, "GET", "/projects", nil, 200))); n != 1 {
		t.Fatal(n)
	}
}

func TestInvite(t *testing.T) {
	reset()
	p := newProject(t, 2)
	for _, list := range [][]M{
		{}, {{"user_id": mgr}}, {{"user_id": 999}}, {{"user_id": 0}},
		{{"user_id": emp1}, {"user_id": emp1}},
		{{"user_id": emp1, "match_score": 99}}, {{"user_id": emp1, "match_score": -1}},
		{{"user_id": emp1}, {"user_id": mgr}},
	} {
		call(t, lead, "POST", p+"/assignments", M{"invites": list}, 422)
	}
	a := invite(t, p, emp1)[0]
	call(t, lead, "POST", p+"/assignments", invites(emp2, emp1), 409) // ยกเลิกทั้งชุด
	items := listAssignments(t, lead, "")
	if len(items) != 1 || items[0].RequestedBy.ID != lead || items[0].RequestedBy.FirstName != "F" || items[0].Status != "pending" {
		t.Fatalf("%+v", items)
	}
	answer(t, emp1, a, "accepted", 200)
	call(t, lead, "POST", p+"/assignments", invites(emp1), 409)
	answer(t, emp1, a, "declined", 200)
	invite(t, p, emp1) // เชิญคนที่ปฏิเสธใหม่ได้
	answer(t, emp1, a, "accepted", 409)
	answer(t, emp1, a, "pending", 409)
	answer(t, emp1, a, "declined", 200)
	if err := db.Exec("UPDATE assignments SET status = 'pending'").Error; err == nil {
		t.Fatal("partial unique index missing")
	}
	call(t, lead, "DELETE", p, nil, 409)
}

func TestAssignmentScope(t *testing.T) {
	reset()
	p := newProject(t, 2)
	invite(t, p, emp1, emp2)
	for _, c := range []struct {
		user uint
		q    string
		n    int
	}{
		{emp1, "", 1}, {emp1, "?user_id=2", 0}, {emp3, "", 0}, {lead, "", 2}, {mgr, "", 2},
		{lead, "?user_id=2", 1}, {lead, "?project_id=1", 2}, {lead, "?project_id=9", 0},
		{lead, "?status=pending", 2}, {lead, "?status=accepted", 0},
	} {
		if n := len(listAssignments(t, c.user, c.q)); n != c.n {
			t.Errorf("user %d %s: %d want %d", c.user, c.q, n, c.n)
		}
	}
	call(t, lead, "GET", "/assignments?user_id=x", nil, 422)
	call(t, lead, "GET", "/assignments?status=x", nil, 422)
}

func TestRespondAndStaffing(t *testing.T) {
	reset()
	p := newProject(t, 1)
	a := invite(t, p, emp1)[0]
	answer(t, emp1, a, "completed", 422)
	answer(t, emp1, "/assignments/999", "accepted", 404)

	r := decode[core.AssignmentResponse](t, answer(t, emp1, a, "accepted", 200))
	if r.RespondedAt == nil || r.DeclineReason != nil {
		t.Fatalf("%+v", r)
	}
	wantStatus(t, p, "staffed")
	if got := getProject(t, p); got.AcceptedCount != 1 || got.PendingCount != 0 {
		t.Fatalf("%+v", got)
	}
	answer(t, emp1, a, "accepted", 200) // สถานะเดิม ไม่เพิ่ม log
	r = decode[core.AssignmentResponse](t, answer(t, emp1, a, "declined", 200))
	if r.DeclineReason == nil || *r.DeclineReason != "busy" {
		t.Fatalf("%+v", r)
	}
	wantStatus(t, p, "matching")
	answer(t, emp1, a, "accepted", 200)
	call(t, lead, "PUT", p, body(M{"team_size": 2}), 200)
	wantStatus(t, p, "matching")
	call(t, lead, "PUT", p, body(M{"team_size": 1}), 200)
	wantStatus(t, p, "staffed")
	r = decode[core.AssignmentResponse](t, answer(t, emp1, a, "pending", 200))
	if r.RespondedAt != nil || r.DeclineReason != nil {
		t.Fatalf("%+v", r)
	}
	wantStatus(t, p, "matching")

	var logs []core.AssignmentLog
	must(db.Order("id").Find(&logs).Error)
	got := []string{}
	for _, l := range logs {
		got = append(got, l.ToStatus)
	}
	if strings.Join(got, ",") != "pending,accepted,declined,accepted,pending" || logs[0].FromStatus != nil ||
		logs[0].ChangedBy != lead || logs[1].ChangedBy != emp1 || *logs[1].FromStatus != "pending" {
		t.Fatalf("%v %+v", got, logs)
	}
}

func TestEndProject(t *testing.T) {
	reset()
	p := newProject(t, 2)
	a := invite(t, p, emp1, emp2, emp3)
	answer(t, emp1, a[0], "accepted", 200)
	answer(t, emp2, a[1], "declined", 200)
	e := decode[core.ProjectResponse](t, call(t, mgr, "POST", p+"/end", nil, 200))
	if e.Status != "completed" || e.EndedAt == nil {
		t.Fatalf("%+v", e)
	}
	want := map[uint]string{emp1: "completed", emp2: "declined", emp3: "cancelled"}
	for _, i := range listAssignments(t, lead, "") {
		if i.Status != want[i.UserID] || (i.CompletedAt != nil) != (i.UserID == emp1) {
			t.Errorf("%+v", i)
		}
	}
	var n int64
	must(db.Model(&core.AssignmentLog{}).Where("changed_by = ?", mgr).Count(&n).Error)
	if n != 2 {
		t.Fatal("end logs", n)
	}
	call(t, mgr, "POST", p+"/end", nil, 409)
	call(t, lead, "PUT", p, body(nil), 409)
	call(t, lead, "DELETE", p, nil, 409)
	call(t, lead, "POST", p+"/assignments", invites(emp1), 409)
	for i, u := range []uint{emp1, emp2, emp3} {
		answer(t, u, a[i], "accepted", 409)
	}
}

func TestConcurrentResponses(t *testing.T) {
	for range 10 {
		reset()
		p := newProject(t, 3)
		a := invite(t, p, emp1, emp2, emp3)
		parallel(t, 3, func(i int) (int, []byte, error) {
			return send(tokenFor(tokens, uint(i+1)), "PUT", a[i], M{"status": "accepted"})
		}, 200, 3)
		wantStatus(t, p, "staffed")
		if n := getProject(t, p).AcceptedCount; n != 3 {
			t.Fatal(n)
		}
	}
}

func TestConcurrentInvitesOnlyOneWins(t *testing.T) {
	reset()
	p := newProject(t, 1)
	parallel(t, 5, func(int) (int, []byte, error) {
		return send(tokenFor(tokens, lead), "POST", p+"/assignments", invites(emp1))
	}, 201, 1)
}

func parallel(t *testing.T, n int, fn func(int) (int, []byte, error), want, times int) {
	t.Helper()
	var wg sync.WaitGroup
	codes := make([]int, n)
	for i := range n {
		wg.Go(func() {
			code, out, err := fn(i)
			codes[i] = code
			if err != nil || code >= 500 {
				t.Errorf("%d %s %v", code, out, err)
			}
		})
	}
	wg.Wait()
	got := 0
	for _, c := range codes {
		if c == want {
			got++
		}
	}
	if got != times {
		t.Fatalf("codes %v: want %d x %d", codes, want, times)
	}
}

func TestSeed(t *testing.T) {
	reset()
	for range 2 {
		if err := Seed(db); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(decode[[]core.ProjectResponse](t, call(t, emp1, "GET", "/projects", nil, 200))); n != 3 {
		t.Fatal(n)
	}
}
