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
	"go_talent/document/core"
	projectAdapters "go_talent/project/adapters"
	projectCore "go_talent/project/core"
	userAdapters "go_talent/user/adapters"
	userCore "go_talent/user/core"

	embedded "github.com/fergusstrange/embedded-postgres"
	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const testKey = "unit-test-only"

var (
	db     *gorm.DB
	app    *fiber.App
	store  = &fakeStorage{objects: map[string]int64{}}
	svc    core.DocumentService
	tokens = userAdapters.NewJwtTokenService(testKey, time.Hour)
)

const (
	emp  = uint(1)
	lead = uint(2)
	mgr  = uint(3)
)

var roles = map[uint]uint{emp: 1, lead: 2, mgr: 3}

type M = map[string]any

// fakeStorage แทน Supabase Storage — "อัปโหลด" คือใส่ path ลง objects
type fakeStorage struct {
	mu      sync.Mutex
	objects map[string]int64
}

func (f *fakeStorage) SignedUploadURL(p string) (string, string, error) {
	return "https://storage.test/upload/" + p + "?token=t", "t", nil
}
func (f *fakeStorage) SignedURL(p string, exp int, name string) (string, error) {
	return fmt.Sprintf("https://storage.test/sign/%s?exp=%d&download=%s", p, exp, name), nil
}
func (f *fakeStorage) ObjectSize(p string) (int64, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	size, ok := f.objects[p]
	return size, ok, nil
}
func (f *fakeStorage) Remove(paths []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range paths {
		delete(f.objects, p)
	}
	return nil
}
func (f *fakeStorage) put(p string, size int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.objects[p] = size
}
func (f *fakeStorage) has(p string) bool {
	_, ok, _ := f.ObjectSize(p)
	return ok
}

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
	must(db.AutoMigrate(&userCore.User{}))
	must(db.Exec("CREATE TABLE job_position (id bigserial PRIMARY KEY, name text, is_active boolean DEFAULT true)").Error)
	must(db.Exec("INSERT INTO job_position (name) VALUES ('Engineer')").Error)
	for id := emp; id <= mgr; id++ {
		must(db.Create(&userCore.User{ID: id, Email: fmt.Sprint(id), FirstName: "Daniel", LastName: "Kim", RoleID: roles[id]}).Error)
	}
	must(projectAdapters.Migrate(db))
	must(Migrate(db))
	must(Migrate(db)) // ต้องรันซ้ำได้

	svc = core.NewDocumentService(NewGormDocumentRepository(db), store)
	app = fiber.New()
	NewHttpDocumentHandler(svc).RegisterRoutes(app, auth.RequireAuth(testKey))
	return m.Run()
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func newProject(t *testing.T, status string) uint {
	t.Helper()
	p := projectCore.Project{Name: "P", JobPositionID: 1, TeamSize: 1, Priority: "high", Status: status, OwnerID: lead}
	must(db.Create(&p).Error)
	return p.ID
}

func call(t *testing.T, user uint, method, path string, body any, want int) []byte {
	t.Helper()
	var buf []byte
	if s, ok := body.(string); ok {
		buf = []byte(s)
	} else if body != nil {
		buf, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	if user != 0 {
		tok, _, err := tokens.Generate(userCore.User{ID: user, RoleID: roles[user]})
		must(err)
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	res, err := app.Test(req, fiber.TestConfig{Timeout: 20 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	if res.StatusCode != want {
		t.Fatalf("%s %s: got %d want %d: %s", method, path, res.StatusCode, want, out)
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

func folder(t *testing.T, project uint, name string, parent *uint) core.Folder {
	t.Helper()
	return decode[core.Folder](t, call(t, lead, "POST", fmt.Sprintf("/projects/%d/folders", project), M{"name": name, "parent_id": parent}, 201))
}

type uploadResp struct {
	Document    core.Document `json:"document"`
	UploadURL   string        `json:"upload_url"`
	UploadToken string        `json:"upload_token"`
	Path        string        `json:"path"`
}

// upload ทำครบทั้ง 2 ขั้น คืน document และ storage path
func upload(t *testing.T, project uint, folderID *uint, fileName string) (core.Document, string) {
	t.Helper()
	r := decode[uploadResp](t, call(t, lead, "POST", fmt.Sprintf("/projects/%d/documents", project),
		M{"file_name": fileName, "size": 10, "mime_type": "application/pdf", "folder_id": folderID, "name": "Doc"}, 201))
	store.put(r.Path, 10)
	return decode[core.Document](t, call(t, lead, "POST", fmt.Sprintf("/documents/%d/complete", r.Document.ID), nil, 200)), r.Path
}

func fields(t *testing.T, b []byte) map[string]string {
	t.Helper()
	return decode[struct{ Fields map[string]string }](t, b).Fields
}

func TestPermissions(t *testing.T) {
	p := newProject(t, "matching")
	f := folder(t, p, "Contracts", nil)
	d, _ := upload(t, p, nil, "a.pdf")
	pp, fp, dp := fmt.Sprintf("/projects/%d", p), fmt.Sprintf("/folders/%d", f.ID), fmt.Sprintf("/documents/%d", d.ID)

	writes := []struct {
		method, path string
		body         any
	}{
		{"POST", pp + "/documents", M{"file_name": "b.pdf", "size": 1, "name": "b"}},
		{"POST", pp + "/folders", M{"name": "New"}},
		{"POST", dp + "/complete", nil},
		{"PATCH", dp, M{"name": "x"}},
		{"DELETE", dp, nil},
		{"PATCH", fp, M{"name": "x"}},
		{"DELETE", fp, nil},
	}
	for _, w := range writes {
		call(t, 0, w.method, w.path, w.body, 401)
		call(t, emp, w.method, w.path, w.body, 403)
	}
	// employee ดู / เปิดได้
	call(t, emp, "GET", pp+"/documents", nil, 200)
	call(t, emp, "GET", dp+"/url", nil, 200)

	must(db.Exec("UPDATE projects SET status = 'completed' WHERE id = ?", p).Error)
	for _, w := range writes {
		if b := call(t, mgr, w.method, w.path, w.body, 409); !strings.Contains(string(b), "Project has ended") {
			t.Errorf("%s %s: %s", w.method, w.path, b)
		}
	}
	call(t, emp, "GET", pp+"/documents", nil, 200) // ยังดูได้หลังจบ

	call(t, lead, "GET", "/projects/999999/documents", nil, 404)
	call(t, lead, "POST", "/projects/999999/folders", M{"name": "x"}, 404)
	call(t, lead, "GET", "/documents/999999/url", nil, 404)
	call(t, lead, "DELETE", "/folders/999999", nil, 404)
	call(t, lead, "GET", "/documents/abc/url", nil, 400)
	must(db.Exec("UPDATE projects SET deleted_at = now() WHERE id = ?", p).Error)
	call(t, emp, "GET", pp+"/documents", nil, 404)
	call(t, emp, "GET", dp+"/url", nil, 404)
}

func TestUploadFlow(t *testing.T) {
	p := newProject(t, "matching")
	f := folder(t, p, "Contracts", nil)
	pp := fmt.Sprintf("/projects/%d", p)

	for field, body := range map[string]M{
		"size":      {"file_name": "a.pdf", "size": core.MaxFileSize + 1, "name": "a"},
		"name":      {"file_name": "a.pdf", "size": 1, "name": "  "},
		"file_name": {"file_name": "", "size": 1, "name": "a"},
		"category":  {"file_name": "a.pdf", "size": 1, "name": "a", "category": "x"},
	} {
		if got := fields(t, call(t, lead, "POST", pp+"/documents", body, 422)); got[field] == "" {
			t.Errorf("%s: %v", field, got)
		}
	}
	call(t, lead, "POST", pp+"/documents", "{bad", 400)

	r := decode[uploadResp](t, call(t, lead, "POST", pp+"/documents",
		M{"file_name": "../สัญญา v2.pdf", "size": 100, "mime_type": "application/pdf", "folder_id": f.ID, "name": " Signed "}, 201))
	want := fmt.Sprintf("projects/%d/%d/_______v2.pdf", p, r.Document.ID)
	if r.Path != want || r.UploadToken != "t" || r.Document.FileName != "../สัญญา v2.pdf" || r.Document.Name != "Signed" ||
		r.Document.Category != "other" || r.Document.UploadedByName != "Daniel Kim" || r.Document.UploadedAt.Location() != time.UTC {
		t.Fatalf("%+v %s", r.Document, r.Path)
	}
	list := decode[core.Listing](t, call(t, emp, "GET", pp+"/documents", nil, 200))
	if len(list.Documents) != 0 || len(list.Folders) != 1 || list.Folders[0].CreatedByName != "Daniel Kim" {
		t.Fatalf("pending must be hidden: %+v", list)
	}
	dp := fmt.Sprintf("/documents/%d", r.Document.ID)
	call(t, emp, "GET", dp+"/url", nil, 404) // ยัง pending
	call(t, lead, "POST", dp+"/complete", nil, 409)
	store.put(r.Path, 99)
	call(t, lead, "POST", dp+"/complete", nil, 409) // ขนาดไม่ตรง
	store.put(r.Path, 100)
	call(t, lead, "POST", dp+"/complete", nil, 200)
	call(t, lead, "POST", dp+"/complete", nil, 200) // เรียกซ้ำได้
	if l := decode[core.Listing](t, call(t, emp, "GET", pp+"/documents", nil, 200)); len(l.Documents) != 1 {
		t.Fatal(l)
	}

	u := decode[core.SignedURL](t, call(t, emp, "GET", dp+"/url?download=true", nil, 200))
	if u.ExpiresIn != 300 || !strings.HasSuffix(u.URL, "download=../สัญญา v2.pdf") {
		t.Fatal(u)
	}
	if u := decode[core.SignedURL](t, call(t, emp, "GET", dp+"/url", nil, 200)); !strings.HasSuffix(u.URL, "download=") {
		t.Fatal(u)
	}

	// PATCH: ไม่ส่ง folder_id = คงเดิม, null = ชั้นบนสุด
	d := decode[core.Document](t, call(t, lead, "PATCH", dp, M{"name": "Contract", "category": "contract"}, 200))
	if d.Name != "Contract" || d.Category != "contract" || d.FolderID == nil || *d.FolderID != f.ID {
		t.Fatalf("%+v", d)
	}
	if d = decode[core.Document](t, call(t, lead, "PATCH", dp, M{"folder_id": nil}, 200)); d.FolderID != nil {
		t.Fatalf("%+v", d)
	}
	call(t, lead, "PATCH", dp, M{"category": "bad"}, 422)
	call(t, lead, "PATCH", dp, M{"name": ""}, 422)

	// folder_id ข้ามโปรเจกต์ถูกปฏิเสธ
	other := folder(t, newProject(t, "matching"), "Elsewhere", nil)
	if got := fields(t, call(t, lead, "PATCH", dp, M{"folder_id": other.ID}, 422)); got["folder_id"] == "" {
		t.Fatal(got)
	}
	call(t, lead, "POST", pp+"/documents", M{"file_name": "a", "size": 1, "name": "a", "folder_id": other.ID}, 422)

	call(t, lead, "DELETE", dp, nil, 204)
	if store.has(r.Path) {
		t.Fatal("file must be removed from storage")
	}
	call(t, lead, "DELETE", dp, nil, 404)
}

func TestFolders(t *testing.T) {
	p := newProject(t, "matching")
	pp := fmt.Sprintf("/projects/%d", p)
	top := folder(t, p, "2026", nil)

	dup := fields(t, call(t, lead, "POST", pp+"/folders", M{"name": " 2026 "}, 422))
	if dup["name"] != "A folder with this name is already here." {
		t.Fatal(dup)
	}
	call(t, lead, "POST", pp+"/folders", M{"name": strings.Repeat("ก", 81)}, 422)
	sub := folder(t, p, "2026", &top.ID) // ชื่อเดียวกันต่างระดับได้
	deep := folder(t, p, "Q1", &sub.ID)
	folder(t, newProject(t, "matching"), "2026", nil) // ต่างโปรเจกต์ได้
	other := folder(t, newProject(t, "matching"), "X", nil)
	call(t, lead, "POST", pp+"/folders", M{"name": "y", "parent_id": other.ID}, 422)

	b := folder(t, p, "B", nil)
	call(t, lead, "PATCH", fmt.Sprintf("/folders/%d", b.ID), M{"name": "2026"}, 422)
	renamed := decode[core.Folder](t, call(t, lead, "PATCH", fmt.Sprintf("/folders/%d", b.ID), M{"name": "Budget"}, 200))
	if renamed.Name != "Budget" || !renamed.UpdatedAt.After(b.UpdatedAt) {
		t.Fatalf("%+v", renamed)
	}

	_, p1 := upload(t, p, &top.ID, "a.pdf")
	_, p2 := upload(t, p, &deep.ID, "b.pdf")
	_, keep := upload(t, p, &b.ID, "c.pdf")
	res := decode[core.FolderDeleteResult](t, call(t, lead, "DELETE", fmt.Sprintf("/folders/%d", top.ID), nil, 200))
	if res.DeletedFolders != 3 || res.DeletedDocuments != 2 {
		t.Fatal(res)
	}
	if store.has(p1) || store.has(p2) || !store.has(keep) {
		t.Fatal("storage files of deleted folders must be removed, others kept")
	}
	l := decode[core.Listing](t, call(t, emp, "GET", pp+"/documents", nil, 200))
	if len(l.Folders) != 1 || len(l.Documents) != 1 {
		t.Fatalf("%+v", l)
	}
}

func TestCleanupPending(t *testing.T) {
	p := newProject(t, "matching")
	old := decode[uploadResp](t, call(t, lead, "POST", fmt.Sprintf("/projects/%d/documents", p), M{"file_name": "a", "size": 1, "name": "a"}, 201))
	fresh := decode[uploadResp](t, call(t, lead, "POST", fmt.Sprintf("/projects/%d/documents", p), M{"file_name": "b", "size": 1, "name": "b"}, 201))
	store.put(old.Path, 1)
	must(db.Exec("UPDATE project_documents SET uploaded_at = now() - interval '25 hours' WHERE id = ?", old.Document.ID).Error)

	if n, err := svc.CleanupPending(time.Now()); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if store.has(old.Path) {
		t.Fatal("expired upload must be removed from storage")
	}
	call(t, lead, "POST", fmt.Sprintf("/documents/%d/complete", old.Document.ID), nil, 404)
	store.put(fresh.Path, 1)
	call(t, lead, "POST", fmt.Sprintf("/documents/%d/complete", fresh.Document.ID), nil, 200)
}

func TestStorageFileName(t *testing.T) {
	for in, want := range map[string]string{
		"report.pdf": "report.pdf", "../../etc/passwd": "_._etc_passwd", `a\b/c.txt`: "a_b_c.txt",
		"x\x00y": "x_y", "..": "file", "": "file", "สัญญา.docx": "_____.docx",
	} {
		if got := core.StorageFileName(in); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}
