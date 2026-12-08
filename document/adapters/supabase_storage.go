package adapters

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"go_talent/document/core"
)

// SupabaseStorage เรียก Storage REST API ของ Supabase ด้วย service role key (ห้ามส่ง key นี้ไป frontend)
type SupabaseStorage struct {
	base   string // https://<project>.supabase.co/storage/v1
	key    string
	bucket string
	client *http.Client
}

func NewSupabaseStorage(supabaseURL, serviceKey, bucket string) *SupabaseStorage {
	return &SupabaseStorage{
		base:   strings.TrimRight(supabaseURL, "/") + "/storage/v1",
		key:    serviceKey,
		bucket: bucket,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// do ส่ง request แล้ว decode JSON ลง out (out = nil คือไม่สนใจ body)
func (s *SupabaseStorage) do(method, endpoint string, body, out any) error {
	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(buf)
	}
	req, err := http.NewRequest(method, s.base+endpoint, reader)
	if err != nil {
		return err
	}
	// ใช้ได้ทั้ง legacy service_role (JWT) และ sb_secret_… — key แบบใหม่ gateway ของ Supabase
	// จะแปลง Authorization ที่ตรงกับ apikey เป็น JWT ให้เอง (แบบเดียวกับ supabase-js)
	req.Header.Set("apikey", s.key)
	req.Header.Set("Authorization", "Bearer "+s.key)
	req.Header.Set("Content-Type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		return fmt.Errorf("supabase storage %s %s: %d %s", method, endpoint, res.StatusCode, data)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}

// EnsureBucket สร้าง bucket แบบ private ถ้ายังไม่มี หรือปรับค่าให้ตรงถ้ามีแล้ว
func (s *SupabaseStorage) EnsureBucket() error {
	cfg := map[string]any{"id": s.bucket, "name": s.bucket, "public": false, "file_size_limit": core.MaxFileSize}
	if err := s.do(http.MethodPost, "/bucket", cfg, nil); err == nil {
		return nil
	}
	return s.do(http.MethodPut, "/bucket/"+s.bucket, cfg, nil)
}

func (s *SupabaseStorage) SignedUploadURL(p string) (string, string, error) {
	var out struct {
		URL string `json:"url"`
	}
	// Supabase ปฏิเสธ request ที่เป็น JSON แต่ body ว่าง (supabase-js ก็ส่ง {})
	if err := s.do(http.MethodPost, "/object/upload/sign/"+s.bucket+"/"+p, map[string]any{}, &out); err != nil {
		return "", "", err
	}
	u, err := url.Parse(out.URL)
	if err != nil {
		return "", "", err
	}
	return s.base + out.URL, u.Query().Get("token"), nil
}

func (s *SupabaseStorage) SignedURL(p string, expiresIn int, downloadName string) (string, error) {
	var out struct {
		SignedURL string `json:"signedURL"`
	}
	if err := s.do(http.MethodPost, "/object/sign/"+s.bucket+"/"+p, map[string]int{"expiresIn": expiresIn}, &out); err != nil {
		return "", err
	}
	signed := s.base + out.SignedURL
	if downloadName != "" {
		signed += "&download=" + url.QueryEscape(downloadName)
	}
	return signed, nil
}

func (s *SupabaseStorage) ObjectSize(p string) (int64, bool, error) {
	dir, name := path.Split(p)
	var items []struct {
		Name     string `json:"name"`
		Metadata *struct {
			Size int64 `json:"size"`
		} `json:"metadata"`
	}
	req := map[string]any{"prefix": dir, "search": name, "limit": 100}
	if err := s.do(http.MethodPost, "/object/list/"+s.bucket, req, &items); err != nil {
		return 0, false, err
	}
	for _, it := range items {
		if it.Name == name && it.Metadata != nil {
			return it.Metadata.Size, true, nil
		}
	}
	return 0, false, nil
}

func (s *SupabaseStorage) Remove(paths []string) error {
	for len(paths) > 0 {
		n := min(len(paths), 1000) // Supabase ลบได้ครั้งละไม่เกิน 1000
		if err := s.do(http.MethodDelete, "/object/"+s.bucket, map[string]any{"prefixes": paths[:n]}, nil); err != nil {
			return err
		}
		paths = paths[n:]
	}
	return nil
}
