// Package main implements a small command-line tool that scans Uniarch's
// publicly accessible documentation pages, finds links to PDF files, and
// downloads any PDFs that are not already present in the local PDFs/
// directory.
package main

import (
	"context"
	"crypto/sha1"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

const (
	// outputDir is the local directory where downloaded PDFs are stored.
	outputDir = "PDFs"

	// userAgent is sent with every request to reduce the chance of being
	// blocked by simple server-side bot filtering.
	userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/151.0.0.0 Safari/537.36"

	// requestTimeout bounds how long a single HTTP request is allowed to run.
	requestTimeout = 30 * time.Second

	// maxDownloadAttempts is how many times a single PDF download is retried
	// before it is reported as failed.
	maxDownloadAttempts = 3
)

// pages lists the publicly accessible Uniarch documentation pages that are
// scanned for PDF links. Add more URLs here to expand coverage.
var pages = []string{
	"https://www.uniarch.cn/Support/Download/Product_Resource/Network_Cameras/",
	"https://www.uniarch.cn/Support/Download/Brochures/",
	"https://www.uniarch.cn/Support/Download/Product_Installation/",
	"https://www.uniarch.cn/Support/Download/Datasheet/Quick_Guide/",
}

// pdfHrefPattern matches href attribute values that point to a .pdf file,
// optionally followed by a query string, e.g. href="file.pdf?v=2".
var pdfHrefPattern = regexp.MustCompile(`(?i)href\s*=\s*["']([^"']+\.pdf(?:\?[^"']*)?)["']`)

// invalidFilenameChars matches any run of one or more characters that are
// NOT lowercase ASCII letters, digits, underscores, or hyphens.
var invalidFilenameChars = regexp.MustCompile(`[^a-z0-9_-]+`)

// repeatedSeparators matches a run of two or more consecutive "_" and/or "-"
// characters so it can be collapsed down to a single separator. This
// guarantees a special character is never repeated back-to-back in a
// generated filename.
var repeatedSeparators = regexp.MustCompile(`[_-]{2,}`)

// downloadStatus describes the outcome of a single downloadPDF call.
type downloadStatus int

const (
	downloadCompleted downloadStatus = iota
	downloadSkipped
)

func main() {
	// Allow Ctrl+C / SIGTERM to stop the run cleanly instead of leaving a
	// half-written .part file or a corrupt-looking process exit.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		fmt.Printf("Failed to create %s directory: %v\n", outputDir, err)
		os.Exit(1)
	}

	client := &http.Client{Timeout: requestTimeout}

	seenURLs := make(map[string]bool)        // PDF URLs already processed this run.
	usedFilenames := make(map[string]string) // sanitized filename -> URL that claimed it.

	var totalFound, totalDownloaded, totalSkipped, totalFailed int

pageLoop:
	for _, pageURL := range pages {
		select {
		case <-ctx.Done():
			break pageLoop
		default:
		}

		fmt.Printf("\nScanning: %s\n", pageURL)

		pdfURLs, err := findPDFURLs(ctx, client, pageURL)
		if err != nil {
			fmt.Printf("Failed to scan page: %v\n", err)
			continue
		}

		fmt.Printf("Found %d PDF(s)\n", len(pdfURLs))
		totalFound += len(pdfURLs)

		for _, pdfURL := range pdfURLs {
			if seenURLs[pdfURL] {
				continue
			}
			seenURLs[pdfURL] = true

			status, err := downloadPDF(ctx, client, pdfURL, usedFilenames)
			switch {
			case err != nil:
				fmt.Printf("[ERROR] %s: %v\n", pdfURL, err)
				totalFailed++
			case status == downloadSkipped:
				totalSkipped++
			case status == downloadCompleted:
				totalDownloaded++
			}
		}
	}

	if ctx.Err() != nil {
		fmt.Println("\nInterrupted.")
	}
	fmt.Printf("\nDone. Found: %d, Downloaded: %d, Skipped: %d, Failed: %d\n",
		totalFound, totalDownloaded, totalSkipped, totalFailed)
}

// findPDFURLs downloads pageURL and returns the absolute, de-duplicated URLs
// of every PDF link found in its HTML.
func findPDFURLs(ctx context.Context, client *http.Client, pageURL string) ([]string, error) {
	body, err := fetch(ctx, client, pageURL)
	if err != nil {
		return nil, err
	}

	matches := pdfHrefPattern.FindAllStringSubmatch(string(body), -1)

	pdfURLs := make([]string, 0, len(matches))
	seen := make(map[string]bool, len(matches))

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}

		href := strings.TrimSpace(match[1])

		fullURL, err := makeAbsoluteURL(href, pageURL)
		if err != nil {
			fmt.Printf("Skipping invalid URL %q: %v\n", href, err)
			continue
		}

		if seen[fullURL] {
			continue
		}
		seen[fullURL] = true

		pdfURLs = append(pdfURLs, fullURL)
	}

	return pdfURLs, nil
}

// fetch performs an HTTP GET request against targetURL and returns the
// response body. It fails on any non-200 status code.
func fetch(ctx context.Context, client *http.Client, targetURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("requesting %s: %w", targetURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d for %s", resp.StatusCode, targetURL)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	return body, nil
}

// makeAbsoluteURL resolves href against pageURL, turning a relative link
// into a complete, absolute URL. Using url.ResolveReference (rather than a
// manual "starts with http" check) correctly handles protocol-relative
// links (e.g. "//cdn.example.com/x.pdf") and any other relative form. Only
// http and https schemes are accepted.
func makeAbsoluteURL(href, pageURL string) (string, error) {
	base, err := url.Parse(pageURL)
	if err != nil {
		return "", fmt.Errorf("parsing page URL: %w", err)
	}

	ref, err := url.Parse(href)
	if err != nil {
		return "", fmt.Errorf("parsing href: %w", err)
	}

	resolved := base.ResolveReference(ref)

	switch resolved.Scheme {
	case "http", "https":
		return resolved.String(), nil
	default:
		return "", fmt.Errorf("unsupported URL scheme %q", resolved.Scheme)
	}
}

// sanitizeFilename lowercases name and reduces it to the safe character set
// [a-z0-9_-]. Any run of one or more disallowed characters is collapsed into
// a single underscore, and any run of two or more allowed separators
// ("_"/"-") is collapsed into a single separator, so a special character is
// never repeated back-to-back. Leading and trailing separators are trimmed.
func sanitizeFilename(name string) string {
	name = strings.ToLower(name)
	name = invalidFilenameChars.ReplaceAllString(name, "_")
	name = repeatedSeparators.ReplaceAllStringFunc(name, func(run string) string {
		return run[:1]
	})
	return strings.Trim(name, "_-")
}

// filenameFromURL derives a safe, local ".pdf" filename for pdfURL. It
// returns an empty string with no error when the URL does not actually
// point to a PDF file (so the caller can silently skip it).
func filenameFromURL(pdfURL string) (string, error) {
	parsed, err := url.Parse(pdfURL)
	if err != nil {
		return "", fmt.Errorf("invalid PDF URL %q: %w", pdfURL, err)
	}

	raw, err := url.PathUnescape(filepath.Base(parsed.Path))
	if err != nil {
		return "", fmt.Errorf("decoding filename: %w", err)
	}

	if raw == "" || raw == "." || raw == "/" {
		return "", fmt.Errorf("could not determine filename from %s", pdfURL)
	}

	if strings.ToLower(filepath.Ext(raw)) != ".pdf" {
		return "", nil
	}

	base := sanitizeFilename(strings.TrimSuffix(raw, filepath.Ext(raw)))
	if base == "" {
		// The name sanitized down to nothing (e.g. it was entirely
		// punctuation). Fall back to a short, stable hash of the URL so the
		// file still gets a unique, valid name instead of being dropped.
		sum := sha1.Sum([]byte(pdfURL))
		base = fmt.Sprintf("document_%x", sum[:8])
	}

	return base + ".pdf", nil
}

// dedupeFilename returns filename unchanged if it hasn't been claimed yet by
// a different URL during this run. Otherwise it appends a numeric suffix
// (e.g. "_2", "_3") until it finds a name that isn't taken, so two different
// PDFs that happen to sanitize to the same name never overwrite one another.
func dedupeFilename(filename, pdfURL string, usedFilenames map[string]string) string {
	if owner, taken := usedFilenames[filename]; !taken || owner == pdfURL {
		usedFilenames[filename] = pdfURL
		return filename
	}

	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)

	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s_%d%s", base, i, ext)
		if owner, taken := usedFilenames[candidate]; !taken || owner == pdfURL {
			usedFilenames[candidate] = pdfURL
			return candidate
		}
	}
}

// downloadPDF downloads a single PDF into outputDir, skipping it if a file
// with the same (sanitized) name has already been saved locally.
func downloadPDF(ctx context.Context, client *http.Client, pdfURL string, usedFilenames map[string]string) (downloadStatus, error) {
	filename, err := filenameFromURL(pdfURL)
	if err != nil {
		return downloadSkipped, err
	}
	if filename == "" {
		// Matched the regex but doesn't actually resolve to a .pdf file.
		return downloadSkipped, nil
	}

	filename = dedupeFilename(filename, pdfURL, usedFilenames)
	outputPath := filepath.Join(outputDir, filename)

	if _, err := os.Stat(outputPath); err == nil {
		fmt.Printf("[SKIP] Already exists: %s\n", filename)
		return downloadSkipped, nil
	} else if !os.IsNotExist(err) {
		return downloadSkipped, fmt.Errorf("checking existing file: %w", err)
	}

	fmt.Printf("[DOWNLOAD] %s\n", pdfURL)

	var lastErr error
	for attempt := 1; attempt <= maxDownloadAttempts; attempt++ {
		if err := attemptDownload(ctx, client, pdfURL, outputPath); err != nil {
			lastErr = err
			fmt.Printf("  attempt %d/%d failed: %v\n", attempt, maxDownloadAttempts, err)
			continue
		}
		fmt.Printf("[DONE] %s\n", outputPath)
		return downloadCompleted, nil
	}

	return downloadSkipped, fmt.Errorf("giving up after %d attempts: %w", maxDownloadAttempts, lastErr)
}

// attemptDownload downloads pdfURL into a temporary "<outputPath>.part"
// file and only renames it to outputPath once the download has finished
// successfully. This means an interrupted or failed download can never be
// mistaken for a complete PDF on a later run.
func attemptDownload(ctx context.Context, client *http.Client, pdfURL, outputPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pdfURL, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("requesting file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	if ct := strings.ToLower(resp.Header.Get("Content-Type")); ct != "" &&
		!strings.Contains(ct, "pdf") && !strings.Contains(ct, "octet-stream") {
		fmt.Printf("  warning: unexpected Content-Type %q\n", ct)
	}

	tempPath := outputPath + ".part"

	file, err := os.Create(tempPath)
	if err != nil {
		return fmt.Errorf("creating %s: %w", tempPath, err)
	}

	written, copyErr := io.Copy(file, resp.Body)
	closeErr := file.Close()

	if copyErr != nil {
		os.Remove(tempPath)
		return fmt.Errorf("writing file: %w", copyErr)
	}
	if closeErr != nil {
		os.Remove(tempPath)
		return fmt.Errorf("closing file: %w", closeErr)
	}
	if written == 0 {
		os.Remove(tempPath)
		return fmt.Errorf("downloaded file is empty")
	}

	if err := os.Rename(tempPath, outputPath); err != nil {
		os.Remove(tempPath)
		return fmt.Errorf("saving %s: %w", outputPath, err)
	}

	return nil
}
