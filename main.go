package main

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/proxy"
)

type ScanResult struct {
	URL        string        `json:"url"`
	OK         bool          `json:"ok"`
	StatusCode int           `json:"status_code,omitempty"`
	Error      string        `json:"error,omitempty"`
	DurationMs int64         `json:"duration_ms"`
	SavedPath  string        `json:"saved_path,omitempty"`
	Timestamp  string        `json:"timestamp"`
}

var (
	reSpace = regexp.MustCompile(`\s+`)
)

func main() {
	
	inputPath := flag.String("in", "targets.yaml", "Path to targets file (one URL per line)")
	socksAddr := flag.String("socks", "127.0.0.1:9050", "Tor SOCKS5 address (9050 or 9150)")
	outDir := flag.String("out", "output", "Output directory")
	timeoutSec := flag.Int("timeout", 25, "Per-request timeout seconds")
	workers := flag.Int("workers", 5, "Number of concurrent workers")
	checkTor := flag.Bool("checktor", true, "Check Tor exit IP via check.torproject.org (over Tor)")
	flag.Parse()

	
	htmlDir := filepath.Join(*outDir, "html")
	logDir := filepath.Join(*outDir, "logs")
	mustMkdirAll(htmlDir)
	mustMkdirAll(logDir)

	reportLogPath := filepath.Join(logDir, "scan_report.log")
	reportJSONPath := filepath.Join(logDir, "scan_report.json")
	reportMetaPath := filepath.Join(logDir, "scan_meta.json")

	logFile, err := os.Create(reportLogPath)
	if err != nil {
		fmt.Println("Cannot create log file:", err)
		os.Exit(1)
	}
	defer logFile.Close()

	logger := func(line string) {
		// both stdout + file
		fmt.Println(line)
		_, _ = logFile.WriteString(line + "\n")
	}

	
	client, err := newTorHTTPClient(*socksAddr, time.Duration(*timeoutSec)*time.Second)
	if err != nil {
		logger(fmt.Sprintf("[FATAL] Tor client init failed: %v", err))
		os.Exit(1)
	}

	
	if *checkTor {
		ip, ok, err := torIPCheck(client)
		if err != nil {
			logger(fmt.Sprintf("[WARN] Tor IP check failed: %v", err))
		} else {
			logger(fmt.Sprintf("[INFO] Tor check: is_tor=%v ip=%s", ok, ip))
			meta := map[string]any{
				"timestamp": time.Now().Format(time.RFC3339),
				"socks":     *socksAddr,
				"tor_ip":    ip,
				"is_tor":    ok,
			}
			_ = writeJSON(reportMetaPath, meta)
		}
	}

	
	targets, err := readTargets(*inputPath)
	if err != nil {
		logger(fmt.Sprintf("[FATAL] Cannot read targets: %v", err))
		os.Exit(1)
	}
	if len(targets) == 0 {
		logger("[FATAL] No targets found in file.")
		os.Exit(1)
	}
	logger(fmt.Sprintf("[INFO] Loaded %d targets from %s", len(targets), *inputPath))

	
	jobs := make(chan string)
	results := make(chan ScanResult)

	var wg sync.WaitGroup
	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for url := range jobs {
				res := scanOne(client, url, htmlDir, time.Duration(*timeoutSec)*time.Second, logger)
				results <- res
			}
		}(i + 1)
	}

	
	go func() {
		for _, t := range targets {
			jobs <- t
		}
		close(jobs)
	}()

	
	all := make([]ScanResult, 0, len(targets))
	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		all = append(all, r)
	}

	
	if err := writeJSON(reportJSONPath, all); err != nil {
		logger(fmt.Sprintf("[WARN] Cannot write JSON report: %v", err))
	} else {
		logger(fmt.Sprintf("[INFO] JSON report written: %s", reportJSONPath))
	}

	
	var okCount, deadCount int
	for _, r := range all {
		if r.OK {
			okCount++
		} else {
			deadCount++
		}
	}
	logger(fmt.Sprintf("[DONE] success=%d dead=%d total=%d", okCount, deadCount, len(all)))
	logger(fmt.Sprintf("[DONE] outputs: %s", *outDir))
}

func newTorHTTPClient(socksAddr string, timeout time.Duration) (*http.Client, error) {
	
	dialer, err := proxy.SOCKS5("tcp", socksAddr, nil, proxy.Direct)
	if err != nil {
		return nil, err
	}

	
	dialContext := func(ctx context.Context, network, addr string) (net.Conn, error) {
		
		type dialRes struct {
			c   net.Conn
			err error
		}
		ch := make(chan dialRes, 1)
		go func() {
			c, e := dialer.Dial(network, addr)
			ch <- dialRes{c: c, err: e}
		}()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case r := <-ch:
			return r.c, r.err
		}
	}

	tr := &http.Transport{
		DialContext:           dialContext,
		ForceAttemptHTTP2:     false, 
		MaxIdleConns:          50,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: timeout,
		ExpectContinueTimeout: 1 * time.Second,
	}

	return &http.Client{
		Transport: tr,
		Timeout:   timeout + 5*time.Second,
	}, nil
}

func readTargets(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		
		if strings.HasPrefix(line, "#") {
			continue
		}
		
		line = strings.TrimSpace(strings.TrimPrefix(line, "-"))
		line = reSpace.ReplaceAllString(line, "")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		out = append(out, normalizeURL(line))
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return dedupe(out), nil
}

func normalizeURL(u string) string {
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		return u
	}
	return "http://" + u
}

func dedupe(in []string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(in))
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func scanOne(client *http.Client, url string, htmlDir string, timeout time.Duration, logger func(string)) ScanResult {
	start := time.Now()
	ts := time.Now().Format(time.RFC3339)

	logger(fmt.Sprintf("[INFO] Scanning: %s", url))

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return ScanResult{URL: url, OK: false, Error: err.Error(), DurationMs: time.Since(start).Milliseconds(), Timestamp: ts}
	}

	
	req.Header.Set("User-Agent", "ThorScraper/1.0 (+CTI Educational)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		logger(fmt.Sprintf("[ERR]  Scanning: %s -> %s", url, err.Error()))
		return ScanResult{URL: url, OK: false, Error: err.Error(), DurationMs: time.Since(start).Milliseconds(), Timestamp: ts}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024)) // 8 bite limitlendirildi güvenlik için.
	if err != nil {
		logger(fmt.Sprintf("[ERR]  Scanning: %s -> read_error: %s", url, err.Error()))
		return ScanResult{URL: url, OK: false, StatusCode: resp.StatusCode, Error: err.Error(), DurationMs: time.Since(start).Milliseconds(), Timestamp: ts}
	}

	ok := resp.StatusCode >= 200 && resp.StatusCode <= 299
	res := ScanResult{
		URL:        url,
		OK:         ok,
		StatusCode: resp.StatusCode,
		DurationMs: time.Since(start).Milliseconds(),
		Timestamp:  ts,
	}

	if ok {
		name := safeFileName(url)
		savePath := filepath.Join(htmlDir, name+".html")
		if err := os.WriteFile(savePath, body, 0644); err != nil {
			logger(fmt.Sprintf("[ERR]  Saving HTML failed: %s -> %s", url, err.Error()))
			res.OK = false
			res.Error = "save_failed: " + err.Error()
		} else {
			res.SavedPath = savePath
			logger(fmt.Sprintf("[OK]   Scanning: %s -> SUCCESS (%d) saved=%s", url, resp.StatusCode, savePath))
		}
	} else {
		logger(fmt.Sprintf("[ERR]  Scanning: %s -> HTTP_%d", url, resp.StatusCode))
		res.Error = fmt.Sprintf("http_status_%d", resp.StatusCode)
	}

	return res
}

func safeFileName(url string) string {
	
	clean := strings.NewReplacer("http://", "", "https://", "", "/", "_", ":", "_", ".", "_").Replace(url)
	if len(clean) > 60 {
		clean = clean[:60]
	}
	h := sha1.Sum([]byte(url))
	return clean + "_" + hex.EncodeToString(h[:6])
}

func torIPCheck(client *http.Client) (ip string, isTor bool, err error) {
	
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	req, _ := http.NewRequestWithContext(ctx, "GET", "https://check.torproject.org/api/ip", nil)
	req.Header.Set("User-Agent", "ThorScraper/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return "", false, err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(io.LimitReader(resp.Body, 1*1024*1024))
	if err != nil {
		return "", false, err
	}

	
	var data struct {
		IsTor bool   `json:"IsTor"`
		IP    string `json:"IP"`
	}
	if err := json.Unmarshal(b, &data); err != nil {
		return "", false, fmt.Errorf("json parse failed: %w", err)
	}
	return data.IP, data.IsTor, nil
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

func mustMkdirAll(p string) {
	if err := os.MkdirAll(p, 0755); err != nil {
		fmt.Println("Cannot create dir:", p, "err:", err)
		os.Exit(1)
	}
}
