package desktopbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"encrypinv/internal/gitscan"
)

func TestValidateServerURL(t *testing.T) {
	if _, err := ValidateServerURL("https://encrypp.com", false); err != nil {
		t.Fatalf("expected valid https url, got %v", err)
	}
	if _, err := ValidateServerURL("http://encrypp.com", false); err == nil {
		t.Fatal("expected error for http non-localhost")
	}
	if _, err := ValidateServerURL("http://127.0.0.1:8080", false); err == nil {
		t.Fatal("expected error for http localhost without flag")
	}
	if got, err := ValidateServerURL("http://127.0.0.1:8080/", true); err != nil || got != "http://127.0.0.1:8080" {
		t.Fatalf("expected allowed localhost url, got %q, %v", got, err)
	}
	if _, err := ValidateServerURL("https://user:pass@encrypp.com", false); err == nil {
		t.Fatal("expected error for userinfo")
	}
	if _, err := ValidateServerURL("https://encrypp.com?x=1", false); err == nil {
		t.Fatal("expected error for query")
	}
}

func TestResolveFolders(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "notadir.txt")
	if err := os.WriteFile(file, []byte("hi"), 0o600); err != nil {
		t.Fatal(err)
	}
	folders, err := ResolveFolders([]string{"repo=" + dir})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(folders) != 1 || folders[0].ID != "repo" {
		t.Fatalf("unexpected folders: %+v", folders)
	}
	if _, err := ResolveFolders([]string{"repo=" + dir, "repo=" + dir}); err == nil {
		t.Fatal("expected error for duplicate folder ID")
	}
	if _, err := ResolveFolders([]string{"f=" + file}); err == nil {
		t.Fatal("expected error for non-directory path")
	}
}

func TestExtractAndSanitize(t *testing.T) {
	raw := `{
		"schema": "encryp-inv/findings/v1",
		"findings": [{
			"path": "C:\\Users\\alice\\secret\\src\\app.go",
			"line": 42,
			"function": "encrypt\nSecret",
			"rule": "crypto.md5",
			"algorithm": "MD5",
			"status": "resolved",
			"flags": ["weak"],
			"evidence": "called",
			"snippet": "SECRET_KEY_BYTES_MUST_NOT_LEAK"
		}],
		"coverage_gaps": [{
			"file": "/home/alice/repo/skip.bin",
			"reason": "binary"
		}]
	}`
	payload, err := ExtractAndSanitize([]byte(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if payload.Summary.TotalFindings != 1 || payload.Summary.WeakCount != 1 || payload.Summary.CoverageGaps != 1 {
		t.Fatalf("unexpected summary: %+v", payload.Summary)
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	s := string(encoded)
	if strings.Contains(s, "SECRET_KEY_BYTES_MUST_NOT_LEAK") {
		t.Fatal("snippet leaked into payload")
	}
	if strings.Contains(s, "C:") || strings.Contains(s, "\\") {
		t.Fatalf("windows drive/backslash not sanitized: %s", s)
	}
	if strings.Contains(s, "Users") || strings.Contains(s, "alice") || strings.Contains(s, "function") || strings.Contains(s, "skip.bin") {
		t.Fatalf("local path or function name leaked: %s", s)
	}
	if strings.Contains(s, "\n") {
		t.Fatalf("newline not sanitized: %s", s)
	}
}

func TestRunFailsClosedWithoutShareResults(t *testing.T) {
	dir := t.TempDir()
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	err := Run(context.Background(), Config{
		ServerURL:      srv.URL,
		AllowLocalhost: true,
		PairCode:       "CODE123",
		FolderSpecs:    []string{"app=" + dir},
		ShareResults:   false,
		Scanner:        func(ctx context.Context, p string) ([]byte, error) { return []byte(`{}`), nil },
	}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("expected error when ShareResults is false")
	}
	if called {
		t.Fatal("server should not be contacted when ShareResults is false")
	}
}

func TestRunEndToEndFlow(t *testing.T) {
	dir := t.TempDir()
	const token = "super-secret-device-token"

	var (
		mu             sync.Mutex
		gotFolderBody  string
		gotComplete    string
		gotAuthHeader  string
		jobsServedOnce bool
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/desktop/pair/claim":
			_ = json.NewEncoder(w).Encode(map[string]string{
				"device_token": token,
				"device_id":    "dev-1",
			})
		case r.Method == http.MethodPost && r.URL.Path == "/desktop/folders":
			gotAuthHeader = r.Header.Get("Authorization")
			buf := new(bytes.Buffer)
			_, _ = buf.ReadFrom(r.Body)
			gotFolderBody = buf.String()
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/desktop/jobs":
			if !jobsServedOnce {
				jobsServedOnce = true
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jobs": []map[string]string{{"scan_id": "scan-42", "folder_id": "app"}},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"jobs": []any{}})
		case r.Method == http.MethodPost && r.URL.Path == "/desktop/jobs/scan-42/complete":
			buf := new(bytes.Buffer)
			_, _ = buf.ReadFrom(r.Body)
			gotComplete = buf.String()
			w.WriteHeader(http.StatusOK)
			cancel()
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	var logs bytes.Buffer
	err := Run(ctx, Config{
		ServerURL:      srv.URL,
		AllowLocalhost: true,
		PairCode:       "PAIR-99",
		FolderSpecs:    []string{"app=" + dir},
		ShareResults:   true,
		PollInterval:   10 * time.Millisecond,
		Scanner: func(ctx context.Context, p string) ([]byte, error) {
			return []byte(`{"schema":"encryp-inv/findings/v1","findings":[{"file":"a.go","line":1,"algorithm":"RSA","flags":["quantum-vulnerable"],"snippet":"DO_NOT_SEND"}],"coverage_gaps":[]}`), nil
		},
		Approve: func(_ context.Context, _ Job, _ ResultPayload) bool { return true },
	}, &logs)
	if err != context.Canceled {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if strings.Contains(logs.String(), token) {
		t.Fatal("device token leaked into logs")
	}
	if gotAuthHeader != "Bearer "+token {
		t.Fatalf("unexpected auth header: %q", gotAuthHeader)
	}
	if strings.Contains(gotFolderBody, dir) {
		t.Fatalf("local path leaked in folder registration: %s", gotFolderBody)
	}
	if strings.Contains(gotComplete, "DO_NOT_SEND") {
		t.Fatalf("snippet leaked in completion payload: %s", gotComplete)
	}
	if !strings.Contains(gotComplete, `"quantum_vulnerable_count":1`) {
		t.Fatalf("expected summary count in completion payload: %s", gotComplete)
	}
	if !strings.Contains(gotComplete, `"coverage":{"gaps":0}`) {
		t.Fatalf("expected aggregate coverage object in completion payload: %s", gotComplete)
	}
}

func TestRunDeclinedReportIsNotUploaded(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var completed, declined bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/desktop/pair/claim":
			_ = json.NewEncoder(w).Encode(map[string]string{"device_token": "device-secret", "device_id": "d1"})
		case r.URL.Path == "/desktop/folders":
			w.WriteHeader(http.StatusOK)
		case r.URL.Path == "/desktop/jobs":
			_ = json.NewEncoder(w).Encode(map[string]any{"jobs": []map[string]string{{"scan_id": "job1", "folder_id": "repo"}}})
		case r.URL.Path == "/desktop/jobs/job1/fail":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			declined = body["reason"] == "sharing_declined"
			w.WriteHeader(http.StatusOK)
			cancel()
		case r.URL.Path == "/desktop/jobs/job1/complete":
			completed = true
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	_ = Run(ctx, Config{
		ServerURL: srv.URL, AllowLocalhost: true, PairCode: "PAIR", ShareResults: true,
		FolderSpecs: []string{"repo=" + dir}, PollInterval: 10 * time.Millisecond,
		Scanner: func(context.Context, string) ([]byte, error) {
			return []byte(`{"schema":"encryp-inv/findings/v1","findings":[{"file":"a.go","line":1,"rule":"crypto.md5"}]}`), nil
		},
		Approve: func(context.Context, Job, ResultPayload) bool { return false },
	}, io.Discard)
	if !declined || completed {
		t.Fatalf("declined=%v completed=%v", declined, completed)
	}
}

func TestRunGitHubOnlyNoFoldersAndCommitCleanup(t *testing.T) {
	// Requiring folders when AcceptGitHub is false stays intact.
	errNoFolder := Run(context.Background(), Config{
		ServerURL:      "https://encrypp.com",
		PairCode:       "PAIR-ONLY",
		ShareResults:   true,
		AcceptGitHub:   false,
		Scanner:        func(context.Context, string) ([]byte, error) { return nil, nil },
		Approve:        func(context.Context, Job, ResultPayload) bool { return true },
	}, io.Discard)
	if errNoFolder == nil || !strings.Contains(errNoFolder.Error(), "--folder") {
		t.Fatalf("expected missing folder error, got %v", errNoFolder)
	}

	const expectedSHA = "0123456789abcdef0123456789abcdef01234567"
	var (
		mu             sync.Mutex
		gotAcceptGH    bool
		foldersCalled  bool
		gotComplete    string
		jobsServedOnce bool
		cleaned        bool
	)

	cloneDir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/desktop/pair/claim":
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			gotAcceptGH, _ = req["accept_github"].(bool)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"device_token":  "dev-secret-token",
				"device_id":     "dev-gh-1",
				"accept_github": true,
			})
		case r.Method == http.MethodPost && r.URL.Path == "/desktop/folders":
			foldersCalled = true
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/desktop/jobs":
			if !jobsServedOnce {
				jobsServedOnce = true
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jobs": []map[string]string{{
						"scan_id":  "scan-gh-1",
						"job_type": "github",
						"target":   "https://github.com/acme/repo",
						"ref":      "main",
					}},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"jobs": []any{}})
		case r.Method == http.MethodPost && r.URL.Path == "/desktop/jobs/scan-gh-1/complete":
			buf := new(bytes.Buffer)
			_, _ = buf.ReadFrom(r.Body)
			gotComplete = buf.String()
			w.WriteHeader(http.StatusOK)
			cancel()
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	err := Run(ctx, Config{
		ServerURL:       srv.URL,
		AllowLocalhost:  true,
		PairCode:        "PAIR-GH",
		AcceptGitHub:    true,
		ScannerVersion:  "0.9.9-test",
		ShareResults:    true,
		PollInterval:    5 * time.Millisecond,
		MaxIdleInterval: 20 * time.Millisecond,
		DisableJitter:   true,
		GitHubFetch: func(_ context.Context, target, ref string) (*GitHubCheckout, error) {
			if target != "https://github.com/acme/repo" || ref != "main" {
				t.Fatalf("unexpected github fetch target=%q ref=%q", target, ref)
			}
			return &GitHubCheckout{
				Dir:        cloneDir,
				HeadCommit: expectedSHA,
				Remove:     func() error { cleaned = true; return nil },
			}, nil
		},
		Scanner: func(_ context.Context, p string) ([]byte, error) {
			if p != cloneDir {
				t.Fatalf("expected cloneDir %q, got %q", cloneDir, p)
			}
			return []byte(`{"schema":"encryp-inv/findings/v1","findings":[{"file":"crypto.go","line":7,"algorithm":"MD5","flags":["weak"]}],"coverage_gaps":[]}`), nil
		},
		Approve: func(_ context.Context, job Job, payload ResultPayload) bool {
			return job.Type() == JobTypeGitHub && payload.Commit == expectedSHA && payload.Summary.ScannerVersion == "0.9.9-test"
		},
	}, io.Discard)
	if err != context.Canceled {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if !gotAcceptGH || foldersCalled || !cleaned {
		t.Fatalf("gotAcceptGH=%v foldersCalled=%v cleaned=%v", gotAcceptGH, foldersCalled, cleaned)
	}
	if !strings.Contains(gotComplete, expectedSHA) || !strings.Contains(gotComplete, `"scanner_version":"0.9.9-test"`) {
		t.Fatalf("missing commit or scanner_version in upload: %s", gotComplete)
	}
}

func TestRunGitHubInvalidTargetAndCanceledConflict(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var (
		mu             sync.Mutex
		failedReasons  []string
		serveStep      int
		conflictDone   bool
		clonesDir      = t.TempDir()
		realCloner     = gitscan.New(clonesDir)
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.URL.Path == "/desktop/pair/claim":
			_ = json.NewEncoder(w).Encode(map[string]any{"device_token": "tok-1234", "device_id": "d2", "accept_github": true})
		case r.URL.Path == "/desktop/jobs":
			serveStep++
			if serveStep == 1 {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"jobs": []map[string]string{
						{"scan_id": "bad-url", "job_type": "github", "target": "https://user:pass@evil.example/repo"},
						{"scan_id": "canceled-job", "job_type": "github", "target": "https://github.com/acme/repo"},
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"jobs": []any{}})
		case r.URL.Path == "/desktop/jobs/bad-url/fail":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			failedReasons = append(failedReasons, body["reason"])
			w.WriteHeader(http.StatusOK)
		case r.URL.Path == "/desktop/jobs/canceled-job/complete":
			conflictDone = true
			w.WriteHeader(http.StatusConflict)
			cancel()
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	// Exercise cloneGitHubForJob directly against invalid URL (must fail before spawning git).
	if _, err := cloneGitHubForJob(context.Background(), realCloner, "https://user:pass@github.com/a/b", ""); err == nil {
		t.Fatal("expected invalid URL error")
	}

	err := Run(ctx, Config{
		ServerURL: srv.URL, AllowLocalhost: true, PairCode: "PAIR", AcceptGitHub: true,
		ShareResults: true, PollInterval: 5 * time.Millisecond, DisableJitter: true,
		GitHubFetch: func(ctx context.Context, target, ref string) (*GitHubCheckout, error) {
			if strings.Contains(target, "evil.example") {
				return cloneGitHubForJob(ctx, realCloner, target, ref)
			}
			return &GitHubCheckout{Dir: t.TempDir(), Remove: func() error { return nil }}, nil
		},
		Scanner: func(context.Context, string) ([]byte, error) {
			return []byte(`{"schema":"encryp-inv/findings/v1","findings":[]}`), nil
		},
		Approve: func(context.Context, Job, ResultPayload) bool { return true },
	}, io.Discard)
	if err != context.Canceled {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if !conflictDone || len(failedReasons) != 1 || failedReasons[0] != "github_repo_unavailable" {
		t.Fatalf("conflictDone=%v failedReasons=%v", conflictDone, failedReasons)
	}
}

func TestCloneRealLocalGitRepoAndHeadCommitCleanup(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git binary unavailable")
	}
	tmp := t.TempDir()
	bare := filepath.Join(tmp, "origin.git")
	work := filepath.Join(tmp, "work")
	run := func(dir string, args ...string) string {
		cmd := exec.Command("git", args...)
		if dir != "" {
			cmd.Dir = dir
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	run("", "init", "--bare", "-b", "main", bare)
	run("", "clone", bare, work)
	run(work, "config", "user.email", "test@example.invalid")
	run(work, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(work, "app.py"), []byte("import hashlib\nhashlib.md5(b'x')\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run(work, "add", "app.py")
	run(work, "commit", "-m", "init")
	run(work, "push", "origin", "HEAD:main")
	expectedSHA := run(work, "rev-parse", "HEAD")

	clonesDir := filepath.Join(tmp, "clones")
	cloner := gitscan.New(clonesDir)
	cloner.AllowFileProtocol = true
	cloner.RemoteURL = func(gitscan.Repo) string { return bare }

	checkout, err := cloneGitHubForJob(context.Background(), cloner, "https://github.com/acme/sample", "")
	if err != nil {
		t.Fatalf("cloneGitHubForJob failed: %v", err)
	}
	if checkout.HeadCommit != expectedSHA {
		_ = checkout.Remove()
		t.Fatalf("HeadCommit=%q want %q", checkout.HeadCommit, expectedSHA)
	}
	if err := checkout.Remove(); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}
	entries, err := os.ReadDir(clonesDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected clonesDir empty after Remove, found %d entries", len(entries))
	}
}
