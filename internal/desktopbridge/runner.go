package desktopbridge

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"encrypinv/internal/gitscan"
)

const (
	// DefaultActivePollInterval is the active poll interval used after pairing or job activity.
	DefaultActivePollInterval = 3 * time.Second
	// DefaultMaxIdleInterval is the maximum adaptive poll interval when idle.
	DefaultMaxIdleInterval = 45 * time.Second
	jitterNumerator        = 20
	jitterDenominator      = 100
)

// ScanFunc runs the local scanner in-process for a canonical directory path
// and returns the JSON findings report bytes.
type ScanFunc func(ctx context.Context, folderPath string) ([]byte, error)

// ApprovalFunc previews the exact reduced payload and obtains consent for one job.
type ApprovalFunc func(ctx context.Context, job Job, payload ResultPayload) bool

// GitHubCheckout represents a cloned temporary repository directory and cleanup hook.
type GitHubCheckout struct {
	Dir        string
	HeadCommit string
	Remove     func() error
}

// GitHubFetchFunc clones a validated GitHub target for one job and returns its checkout and cleanup.
type GitHubFetchFunc func(ctx context.Context, target, ref string) (*GitHubCheckout, error)

// Config configures a desktop-connect session.
type Config struct {
	ServerURL       string
	AllowLocalhost  bool
	PairCode        string
	FolderSpecs     []string
	AcceptGitHub    bool
	DeviceLabel     string
	ScannerVersion  string
	ClonesDir       string
	ShareResults    bool
	PollInterval    time.Duration
	MaxIdleInterval time.Duration
	DisableJitter   bool
	HTTPTimeout     time.Duration
	MaxBackoff      time.Duration
	Scanner         ScanFunc
	GitHubFetch     GitHubFetchFunc
	Approve         ApprovalFunc
}

// Run validates configuration (failing closed if ShareResults is false),
// pairs with the hosted server, registers folders without local paths, and
// executes folder and/or GitHub jobs until ctx is canceled.
func Run(ctx context.Context, cfg Config, logOut io.Writer) error {
	if !cfg.ShareResults {
		return errors.New("refusing to pair: explicit --share-results is required to upload bounded scan summaries")
	}
	if cfg.Scanner == nil {
		return errors.New("scanner function is required")
	}
	if cfg.Approve == nil {
		return errors.New("per-scan result approval is required")
	}
	baseURL, err := ValidateServerURL(cfg.ServerURL, cfg.AllowLocalhost)
	if err != nil {
		return err
	}
	if !cfg.AcceptGitHub && len(cfg.FolderSpecs) == 0 {
		return errors.New("at least one --folder ID=PATH is required unless --accept-github is set")
	}
	var folders []Folder
	if len(cfg.FolderSpecs) > 0 {
		folders, err = ResolveFolders(cfg.FolderSpecs)
		if err != nil {
			return err
		}
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = DefaultActivePollInterval
	}
	if cfg.MaxIdleInterval <= 0 {
		cfg.MaxIdleInterval = DefaultMaxIdleInterval
	}
	if cfg.MaxIdleInterval < cfg.PollInterval {
		cfg.MaxIdleInterval = cfg.PollInterval
	}
	if cfg.MaxBackoff <= 0 {
		cfg.MaxBackoff = 60 * time.Second
	}
	if cfg.AcceptGitHub && cfg.GitHubFetch == nil {
		clonesDir := strings.TrimSpace(cfg.ClonesDir)
		if clonesDir == "" {
			clonesDir = filepath.Join(os.TempDir(), "encrypp-bridge-clones")
		}
		cloner := gitscan.New(clonesDir)
		cfg.GitHubFetch = func(fctx context.Context, target, ref string) (*GitHubCheckout, error) {
			return cloneGitHubForJob(fctx, cloner, target, ref)
		}
	}

	folderMap := make(map[string]Folder, len(folders))
	for _, f := range folders {
		folderMap[f.ID] = f
	}

	client := NewClient(baseURL, cfg.HTTPTimeout)
	if err := client.PairClaimWithOptions(ctx, cfg.PairCode, PairOptions{
		AcceptGitHub: cfg.AcceptGitHub,
		Label:        cfg.DeviceLabel,
	}); err != nil {
		return err
	}
	if logOut != nil {
		fmt.Fprintf(logOut, "paired device %s with %s (accept_github=%v)\n", client.DeviceID(), baseURL, cfg.AcceptGitHub)
	}

	for _, f := range folders {
		if err := client.RegisterFolder(ctx, f); err != nil {
			return err
		}
		if logOut != nil {
			fmt.Fprintf(logOut, "registered folder %s (%s)\n", f.ID, f.Label)
		}
	}

	completed := make(map[string]struct{})
	errorBackoff := cfg.PollInterval
	idleInterval := cfg.PollInterval

	for {
		jobs, err := client.GetJobs(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if logOut != nil {
				fmt.Fprintf(logOut, "poll error: %v (retrying in %s)\n", err, errorBackoff)
			}
			if !sleepCtx(ctx, maybeJitter(errorBackoff, cfg.DisableJitter)) {
				return ctx.Err()
			}
			errorBackoff *= 2
			if errorBackoff > cfg.MaxBackoff {
				errorBackoff = cfg.MaxBackoff
			}
			continue
		}
		errorBackoff = cfg.PollInterval

		if len(jobs) == 0 {
			wait := maybeJitter(idleInterval, cfg.DisableJitter)
			if !sleepCtx(ctx, wait) {
				return ctx.Err()
			}
			idleInterval *= 2
			if idleInterval > cfg.MaxIdleInterval {
				idleInterval = cfg.MaxIdleInterval
			}
			continue
		}
		idleInterval = cfg.PollInterval

		for _, job := range jobs {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if _, done := completed[job.ScanID]; done {
				continue
			}
			handleSingleJob(ctx, client, &cfg, folderMap, completed, job, logOut)
		}

		if !sleepCtx(ctx, maybeJitter(cfg.PollInterval, cfg.DisableJitter)) {
			return ctx.Err()
		}
	}
}

func handleSingleJob(
	ctx context.Context,
	client *Client,
	cfg *Config,
	folderMap map[string]Folder,
	completed map[string]struct{},
	job Job,
	logOut io.Writer,
) {
	markHandled := func() {
		if len(completed) > 1024 {
			clear(completed)
		}
		completed[job.ScanID] = struct{}{}
	}
	failWith := func(reason string) {
		if err := client.FailJob(ctx, job.ScanID, reason); err == nil || errors.Is(err, ErrJobNotActive) {
			markHandled()
		}
	}

	var (
		scanDir string
		headSHA string
	)
	switch job.Type() {
	case JobTypeFolder:
		folder, ok := folderMap[job.FolderID]
		if !ok {
			failWith("folder_unavailable")
			if logOut != nil {
				fmt.Fprintf(logOut, "skipping job %s: unknown folder_id %q\n", job.ScanID, job.FolderID)
			}
			return
		}
		scanDir = folder.Path
	case JobTypeGitHub:
		if !cfg.AcceptGitHub || cfg.GitHubFetch == nil {
			failWith("unsupported_job_type")
			return
		}
		checkout, err := cfg.GitHubFetch(ctx, job.Target, job.Ref)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			reason := classifyGitHubError(err)
			if logOut != nil {
				fmt.Fprintf(logOut, "github fetch error for job %s (%s): %v\n", job.ScanID, reason, err)
			}
			failWith(reason)
			return
		}
		if checkout.Remove != nil {
			defer func() {
				if rerr := checkout.Remove(); rerr != nil && logOut != nil {
					fmt.Fprintf(logOut, "warning: clone cleanup failed for %s: %v\n", job.ScanID, rerr)
				}
			}()
		}
		scanDir = checkout.Dir
		headSHA = ValidateCommitSHA(checkout.HeadCommit)
	default:
		failWith("unsupported_job_type")
		return
	}

	rawJSON, err := cfg.Scanner(ctx, scanDir)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		if logOut != nil {
			fmt.Fprintf(logOut, "scan error for job %s: %v\n", job.ScanID, err)
		}
		failWith("scanner_failed")
		return
	}
	payload, err := ExtractAndSanitize(rawJSON)
	if err != nil {
		if logOut != nil {
			fmt.Fprintf(logOut, "sanitize error for job %s: %v\n", job.ScanID, err)
		}
		failWith("scanner_failed")
		return
	}
	if headSHA != "" {
		payload.Commit = headSHA
	}
	if ver := sanitizeField(cfg.ScannerVersion, 64); ver != "" {
		payload.Summary.ScannerVersion = ver
	}
	if !cfg.Approve(ctx, job, payload) {
		failWith("sharing_declined")
		return
	}
	if err := client.CompleteJob(ctx, job.ScanID, payload); err != nil {
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, ErrJobNotActive) {
			markHandled()
			if logOut != nil {
				fmt.Fprintf(logOut, "job %s was canceled or no longer active; skipping upload\n", job.ScanID)
			}
			return
		}
		if logOut != nil {
			fmt.Fprintf(logOut, "complete error for job %s: %v\n", job.ScanID, err)
		}
		return
	}
	markHandled()
	if logOut != nil {
		fmt.Fprintf(logOut, "completed job %s (type=%s findings=%d coverage_gaps=%d)\n",
			job.ScanID, job.Type(), payload.Summary.TotalFindings, payload.Summary.CoverageGaps)
	}
}

func cloneGitHubForJob(ctx context.Context, cloner *gitscan.Cloner, target, ref string) (*GitHubCheckout, error) {
	repo, err := gitscan.ParseURL(target)
	if err != nil {
		return nil, &gitscan.Error{Kind: gitscan.KindInvalid, Msg: err.Error(), Err: err}
	}
	fetchURL := repo.CloneURL()
	fetchURL = strings.TrimSuffix(fetchURL, ".git")
	cleanedRef := strings.TrimSpace(strings.TrimPrefix(ref, "refs/heads/"))
	if cleanedRef != "" {
		fetchURL += "/tree/" + cleanedRef
		if _, err := gitscan.ParseURL(fetchURL); err != nil {
			return nil, &gitscan.Error{Kind: gitscan.KindInvalid, Msg: err.Error(), Err: err}
		}
	}
	clone, err := cloner.Fetch(ctx, fetchURL, gitscan.Options{})
	if err != nil {
		return nil, err
	}
	headSHA, headErr := clone.HeadCommit(ctx)
	if headErr != nil {
		_ = clone.Remove()
		return nil, &gitscan.Error{Kind: gitscan.KindFailed, Msg: headErr.Error(), Err: headErr}
	}
	return &GitHubCheckout{
		Dir:        clone.Dir,
		HeadCommit: headSHA,
		Remove:     clone.Remove,
	}, nil
}

func classifyGitHubError(err error) string {
	var ge *gitscan.Error
	if !errors.As(err, &ge) {
		return "github_clone_failed"
	}
	switch ge.Kind {
	case gitscan.KindAuthRequired, gitscan.KindAuthRejected:
		return "github_auth_required"
	case gitscan.KindInvalid, gitscan.KindNotFound:
		return "github_repo_unavailable"
	case gitscan.KindTimeout:
		return "scan_timed_out"
	default:
		return "github_clone_failed"
	}
}

func maybeJitter(d time.Duration, disabled bool) time.Duration {
	if disabled || d <= 0 {
		return d
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return d
	}
	span := (d * jitterNumerator) / jitterDenominator
	if span <= 0 {
		return d
	}
	offset := int64(binary.LittleEndian.Uint64(b[:]) % uint64(span*2+1))
	out := d - span + time.Duration(offset)
	if out < time.Millisecond {
		return time.Millisecond
	}
	return out
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
