// Package main implements a small command-line tool that scans Uniarch's
// publicly accessible documentation pages, finds links to PDF files, and
// downloads any PDFs that are not already present in the local PDFs/
// directory.
package main // Declares this file as part of the executable "main" package.

import ( // Begin the import block listing all standard library packages used below.
	"context"       // Provides context.Context for cancellation/timeout propagation across calls.
	"crypto/sha1"   // Used to generate a short, stable hash fallback for unnameable PDF filenames.
	"fmt"           // Used for all formatted console output (progress messages, errors).
	"io"            // Provides io.ReadAll/io.Copy for streaming HTTP response bodies.
	"net/http"      // Provides the HTTP client/request/response types used to fetch pages and PDFs.
	"net/url"       // Provides URL parsing and resolution (relative -> absolute links).
	"os"            // Provides filesystem operations: mkdir, stat, create, remove, rename, exit.
	"os/signal"     // Provides signal.NotifyContext to build a cancelable context from OS signals.
	"path/filepath" // Provides path manipulation (Base, Ext, Join) for building local file paths.
	"regexp"        // Provides the regular expressions used to extract PDF links and sanitize names.
	"strings"       // Provides string helpers (TrimSpace, ToLower, Contains, Trim, etc.).
	"syscall"       // Provides the SIGTERM constant used for graceful shutdown handling.
	"time"          // Provides time.Duration/time.Second for the HTTP request timeout.
) // End of import block.

const ( // Begin block of package-level constants.
	// outputDir is the local directory where downloaded PDFs are stored.
	outputDir = "PDFs" // Name of the directory (relative to the working dir) that holds downloaded PDFs.

	// userAgent is sent with every request to reduce the chance of being
	// blocked by simple server-side bot filtering.
	userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/151.0.0.0 Safari/537.36" // Browser-like User-Agent string sent on every request.

	// requestTimeout bounds how long a single HTTP request is allowed to run.
	requestTimeout = 30 * time.Second // Per-request timeout applied to the shared http.Client.

	// maxDownloadAttempts is how many times a single PDF download is retried
	// before it is reported as failed.
	maxDownloadAttempts = 3 // Maximum number of retry attempts for a single PDF download.
) // End of const block.

// pages lists the publicly accessible Uniarch documentation pages that are
// scanned for PDF links. Add more URLs here to expand coverage.
var pages = []string{ // Slice of documentation page URLs to scan for PDF links.
	"https://www.uniarch.cn/Support/Download/Product_Resource/Network_Cameras/", // Network camera resources/downloads page.
	"https://www.uniarch.cn/Support/Download/Brochures/",                        // Product brochures page.
	"https://www.uniarch.cn/Support/Download/Product_Installation/",             // Product installation guides page.
	"https://www.uniarch.cn/Support/Download/Datasheet/Quick_Guide/",            // Datasheets and quick guides page.
} // End of pages slice literal.

// pdfHrefPattern matches href attribute values that point to a .pdf file,
// optionally followed by a query string, e.g. href="file.pdf?v=2".
var pdfHrefPattern = regexp.MustCompile(`(?i)href\s*=\s*["']([^"']+\.pdf(?:\?[^"']*)?)["']`) // Case-insensitive regex capturing the URL inside href="...pdf[?query]".

// invalidFilenameChars matches any run of one or more characters that are
// NOT lowercase ASCII letters, digits, underscores, or hyphens.
var invalidFilenameChars = regexp.MustCompile(`[^a-z0-9_-]+`) // Regex matching any disallowed-filename-character run for sanitization.

// repeatedSeparators matches a run of two or more consecutive "_" and/or "-"
// characters so it can be collapsed down to a single separator. This
// guarantees a special character is never repeated back-to-back in a
// generated filename.
var repeatedSeparators = regexp.MustCompile(`[_-]{2,}`) // Regex matching two-or-more consecutive separator characters.

// downloadStatus describes the outcome of a single downloadPDF call.
type downloadStatus int // Named int type representing the result of attempting a single download.

const ( // Begin block defining the downloadStatus enum values.
	downloadCompleted downloadStatus = iota // First value (0): the PDF was newly downloaded successfully.
	downloadSkipped                         // Second value (1): the PDF was skipped (already existed or wasn't a real PDF).
) // End of downloadStatus const block.

func main() { // Entry point of the program.
	// Allow Ctrl+C / SIGTERM to stop the run cleanly instead of leaving a
	// half-written .part file or a corrupt-looking process exit.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM) // Create a context that is canceled on Ctrl+C or SIGTERM.
	defer stop()                                                                           // Ensure the signal notification is released when main returns.

	if err := os.MkdirAll(outputDir, 0o755); err != nil { // Ensure the PDFs/ output directory exists (and any parents), creating it if needed.
		fmt.Printf("Failed to create %s directory: %v\n", outputDir, err) // Report the directory-creation failure to the console.
		os.Exit(1)                                                        // Abort the program with a non-zero exit code since we can't proceed without an output dir.
	} // End of directory-creation error check.

	client := &http.Client{Timeout: requestTimeout} // Shared HTTP client used for both page scans and PDF downloads, with a global timeout.

	seenURLs := make(map[string]bool)        // Tracks PDF URLs already processed this run, to avoid duplicate downloads.
	usedFilenames := make(map[string]string) // Maps a sanitized local filename to the URL that claimed it, to avoid filename collisions.

	var totalFound, totalDownloaded, totalSkipped, totalFailed int // Running counters used for the final summary line.

pageLoop: // Label on the page-scanning loop so it can be exited early via "break pageLoop".
	for _, pageURL := range pages { // Iterate over every configured documentation page.
		select { // Check whether cancellation has been requested before processing the next page.
		case <-ctx.Done(): // If the context was canceled (Ctrl+C/SIGTERM)...
			break pageLoop // ...stop scanning further pages immediately.
		default: // Otherwise, no cancellation yet...
		} // ...so fall through and continue processing normally.

		fmt.Printf("\nScanning: %s\n", pageURL) // Log which page is currently being scanned.

		pdfURLs, err := findPDFURLs(ctx, client, pageURL) // Fetch the page and extract all absolute PDF link URLs from it.
		if err != nil {                                   // If fetching or parsing the page failed...
			fmt.Printf("Failed to scan page: %v\n", err) // ...log the error...
			continue                                     // ...and move on to the next page instead of aborting the whole run.
		} // End of page-scan error check.

		fmt.Printf("Found %d PDF(s)\n", len(pdfURLs)) // Log how many PDF links were found on this page.
		totalFound += len(pdfURLs)                    // Add this page's PDF count to the running total.

		for _, pdfURL := range pdfURLs { // Iterate over every PDF URL discovered on this page.
			if seenURLs[pdfURL] { // If this exact URL was already processed earlier in the run (e.g. linked from multiple pages)...
				continue // ...skip it to avoid a duplicate download attempt.
			} // End of duplicate-URL check.
			seenURLs[pdfURL] = true // Mark this URL as processed so it isn't handled again this run.

			status, err := downloadPDF(ctx, client, pdfURL, usedFilenames) // Attempt to download this PDF (or detect that it should be skipped).
			switch {                                                       // Dispatch based on the outcome of the download attempt.
			case err != nil: // If the download ultimately failed after retries...
				fmt.Printf("[ERROR] %s: %v\n", pdfURL, err) // ...log the failing URL and error...
				totalFailed++                               // ...and increment the failure counter.
			case status == downloadSkipped: // If the file was intentionally skipped (already exists, not a real PDF, etc.)...
				totalSkipped++ // ...increment the skipped counter.
			case status == downloadCompleted: // If the file was newly downloaded successfully...
				totalDownloaded++ // ...increment the downloaded counter.
			} // End of outcome switch.
		} // End of per-PDF-URL loop.
	} // End of per-page loop.

	if ctx.Err() != nil { // If the context ended up canceled (run was interrupted)...
		fmt.Println("\nInterrupted.") // ...let the user know the run didn't finish normally.
	} // End of interruption check.
	fmt.Printf("\nDone. Found: %d, Downloaded: %d, Skipped: %d, Failed: %d\n", // Print the final summary line...
		totalFound, totalDownloaded, totalSkipped, totalFailed) // ...with the accumulated counts from the whole run.
} // End of main.

// findPDFURLs downloads pageURL and returns the absolute, de-duplicated URLs
// of every PDF link found in its HTML.
func findPDFURLs(ctx context.Context, client *http.Client, pageURL string) ([]string, error) { // Scans a single page and returns unique absolute PDF URLs.
	body, err := fetch(ctx, client, pageURL) // Download the raw HTML of the page.
	if err != nil {                          // If the page itself couldn't be fetched...
		return nil, err // ...propagate the error to the caller.
	} // End of fetch error check.

	matches := pdfHrefPattern.FindAllStringSubmatch(string(body), -1) // Find every href="...pdf" occurrence in the HTML, with capture groups.

	pdfURLs := make([]string, 0, len(matches))  // Preallocate the result slice sized to the number of regex matches.
	seen := make(map[string]bool, len(matches)) // Tracks URLs already added to pdfURLs, to de-duplicate links within this single page.

	for _, match := range matches { // Iterate over each regex match found on the page.
		if len(match) < 2 { // Defensive check: a match should always have the captured href group.
			continue // Skip malformed matches that lack the expected capture group.
		} // End of match-length check.

		href := strings.TrimSpace(match[1]) // Extract the captured href value and trim any surrounding whitespace.

		fullURL, err := makeAbsoluteURL(href, pageURL) // Resolve the (possibly relative) href into an absolute URL.
		if err != nil {                                // If the href couldn't be resolved into a valid http/https URL...
			fmt.Printf("Skipping invalid URL %q: %v\n", href, err) // ...log why it's being skipped...
			continue                                               // ...and move on to the next match.
		} // End of URL-resolution error check.

		if seen[fullURL] { // If this absolute URL was already collected from this same page...
			continue // ...skip adding it again.
		} // End of intra-page duplicate check.
		seen[fullURL] = true // Record this URL as seen for this page.

		pdfURLs = append(pdfURLs, fullURL) // Add the resolved absolute PDF URL to the result slice.
	} // End of per-match loop.

	return pdfURLs, nil // Return the collected, de-duplicated list of PDF URLs with no error.
} // End of findPDFURLs.

// fetch performs an HTTP GET request against targetURL and returns the
// response body. It fails on any non-200 status code.
func fetch(ctx context.Context, client *http.Client, targetURL string) ([]byte, error) { // Performs a simple GET and returns the raw body bytes.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil) // Build a GET request bound to the cancelable context.
	if err != nil {                                                             // If the request object itself couldn't be constructed (e.g. malformed URL)...
		return nil, fmt.Errorf("creating request: %w", err) // ...wrap and return the error.
	} // End of request-creation error check.
	req.Header.Set("User-Agent", userAgent) // Attach the configured User-Agent header to the request.

	resp, err := client.Do(req) // Execute the HTTP request using the shared client.
	if err != nil {             // If the network request failed (timeout, DNS, connection refused, etc.)...
		return nil, fmt.Errorf("requesting %s: %w", targetURL, err) // ...wrap and return the error.
	} // End of request-execution error check.
	defer resp.Body.Close() // Ensure the response body is always closed once this function returns.

	if resp.StatusCode != http.StatusOK { // If the server responded with anything other than HTTP 200...
		return nil, fmt.Errorf("unexpected status %d for %s", resp.StatusCode, targetURL) // ...treat it as a failure and report the status code.
	} // End of status-code check.

	body, err := io.ReadAll(resp.Body) // Read the entire response body into memory.
	if err != nil {                    // If reading the body stream failed partway through...
		return nil, fmt.Errorf("reading response body: %w", err) // ...wrap and return the error.
	} // End of body-read error check.

	return body, nil // Return the fully-read response body bytes with no error.
} // End of fetch.

// makeAbsoluteURL resolves href against pageURL, turning a relative link
// into a complete, absolute URL. Using url.ResolveReference (rather than a
// manual "starts with http" check) correctly handles protocol-relative
// links (e.g. "//cdn.example.com/x.pdf") and any other relative form. Only
// http and https schemes are accepted.
func makeAbsoluteURL(href, pageURL string) (string, error) { // Resolves a possibly-relative href against the page it was found on.
	base, err := url.Parse(pageURL) // Parse the page's own URL to use as the resolution base.
	if err != nil {                 // If the page URL itself is somehow invalid...
		return "", fmt.Errorf("parsing page URL: %w", err) // ...wrap and return the error.
	} // End of base-URL parse error check.

	ref, err := url.Parse(href) // Parse the href value found in the HTML (may be relative, protocol-relative, or absolute).
	if err != nil {             // If the href string isn't a parseable URL at all...
		return "", fmt.Errorf("parsing href: %w", err) // ...wrap and return the error.
	} // End of href parse error check.

	resolved := base.ResolveReference(ref) // Resolve href against the base page URL to produce a fully absolute URL.

	switch resolved.Scheme { // Check the scheme of the resolved URL.
	case "http", "https": // Only http and https links are acceptable to download from.
		return resolved.String(), nil // Return the resolved absolute URL as a string.
	default: // Any other scheme (e.g. "mailto", "ftp", "javascript")...
		return "", fmt.Errorf("unsupported URL scheme %q", resolved.Scheme) // ...is rejected with a descriptive error.
	} // End of scheme switch.
} // End of makeAbsoluteURL.

// sanitizeFilename lowercases name and reduces it to the safe character set
// [a-z0-9_-]. Any run of one or more disallowed characters is collapsed into
// a single underscore, and any run of two or more allowed separators
// ("_"/"-") is collapsed into a single separator, so a special character is
// never repeated back-to-back. Leading and trailing separators are trimmed.
func sanitizeFilename(name string) string { // Normalizes an arbitrary string into a safe local filename fragment.
	name = strings.ToLower(name)                                                   // Lowercase the name so filenames are consistent regardless of source casing.
	name = invalidFilenameChars.ReplaceAllString(name, "_")                        // Replace every run of disallowed characters with a single underscore.
	name = repeatedSeparators.ReplaceAllStringFunc(name, func(run string) string { // Collapse any run of repeated separators...
		return run[:1] // ...down to just its first character.
	}) // End of repeated-separator collapsing.
	return strings.Trim(name, "_-") // Trim any leading/trailing separator characters before returning.
} // End of sanitizeFilename.

// filenameFromURL derives a safe, local ".pdf" filename for pdfURL. It
// returns an empty string with no error when the URL does not actually
// point to a PDF file (so the caller can silently skip it).
func filenameFromURL(pdfURL string) (string, error) { // Derives a safe local filename (or signals "not a PDF") from a URL.
	parsed, err := url.Parse(pdfURL) // Parse the PDF URL so its path component can be inspected.
	if err != nil {                  // If the URL is malformed...
		return "", fmt.Errorf("invalid PDF URL %q: %w", pdfURL, err) // ...wrap and return the error.
	} // End of URL-parse error check.

	raw, err := url.PathUnescape(filepath.Base(parsed.Path)) // Take the last path segment and percent-decode it (e.g. "%20" -> space).
	if err != nil {                                          // If percent-decoding fails (malformed escape sequence)...
		return "", fmt.Errorf("decoding filename: %w", err) // ...wrap and return the error.
	} // End of unescape error check.

	if raw == "" || raw == "." || raw == "/" { // If the path yields no usable base name at all...
		return "", fmt.Errorf("could not determine filename from %s", pdfURL) // ...report that a filename couldn't be determined.
	} // End of empty-basename check.

	if strings.ToLower(filepath.Ext(raw)) != ".pdf" { // If the resolved filename's extension isn't ".pdf" (case-insensitive)...
		return "", nil // ...signal to the caller that this isn't really a PDF link, with no error.
	} // End of extension check.

	base := sanitizeFilename(strings.TrimSuffix(raw, filepath.Ext(raw))) // Strip the ".pdf" extension and sanitize the remaining base name.
	if base == "" {                                                      // If sanitizing left nothing behind (name was entirely punctuation)...
		// The name sanitized down to nothing (e.g. it was entirely
		// punctuation). Fall back to a short, stable hash of the URL so the
		// file still gets a unique, valid name instead of being dropped.
		sum := sha1.Sum([]byte(pdfURL))            // Compute a SHA-1 hash of the full URL to derive a stable fallback name.
		base = fmt.Sprintf("document_%x", sum[:8]) // Build a fallback base name from the first 8 bytes of the hash, hex-encoded.
	} // End of empty-base fallback.

	return base + ".pdf", nil // Return the final sanitized filename with the ".pdf" extension restored.
} // End of filenameFromURL.

// dedupeFilename returns filename unchanged if it hasn't been claimed yet by
// a different URL during this run. Otherwise it appends a numeric suffix
// (e.g. "_2", "_3") until it finds a name that isn't taken, so two different
// PDFs that happen to sanitize to the same name never overwrite one another.
func dedupeFilename(filename, pdfURL string, usedFilenames map[string]string) string { // Ensures filename is unique among all URLs processed so far this run.
	if owner, taken := usedFilenames[filename]; !taken || owner == pdfURL { // If the name is free, or already claimed by this very same URL...
		usedFilenames[filename] = pdfURL // ...claim (or reclaim) the name for this URL...
		return filename                  // ...and return it unchanged.
	} // End of first-choice-name check.

	ext := filepath.Ext(filename)             // Extract the file extension (".pdf") to preserve it on numbered variants.
	base := strings.TrimSuffix(filename, ext) // Extract the base name without the extension, to append numeric suffixes to.

	for i := 2; ; i++ { // Try increasing numeric suffixes starting at 2 until a free name is found.
		candidate := fmt.Sprintf("%s_%d%s", base, i, ext)                        // Build a candidate name like "base_2.pdf".
		if owner, taken := usedFilenames[candidate]; !taken || owner == pdfURL { // If this candidate is free, or already belongs to this same URL...
			usedFilenames[candidate] = pdfURL // ...claim it for this URL...
			return candidate                  // ...and return the deduplicated candidate name.
		} // End of candidate-availability check.
	} // End of suffix-search loop (only exits via return above).
} // End of dedupeFilename.

// downloadPDF downloads a single PDF into outputDir, skipping it if a file
// with the same (sanitized) name has already been saved locally.
func downloadPDF(ctx context.Context, client *http.Client, pdfURL string, usedFilenames map[string]string) (downloadStatus, error) { // Downloads (or skips) a single PDF URL.
	filename, err := filenameFromURL(pdfURL) // Derive the local filename this PDF should be saved as.
	if err != nil {                          // If a filename genuinely couldn't be determined...
		return downloadSkipped, err // ...report this as a skipped download with the underlying error.
	} // End of filename-derivation error check.
	if filename == "" { // If filenameFromURL determined the link isn't actually a .pdf file...
		// Matched the regex but doesn't actually resolve to a .pdf file.
		return downloadSkipped, nil // ...skip it silently (not a real error, just not a PDF).
	} // End of non-PDF check.

	filename = dedupeFilename(filename, pdfURL, usedFilenames) // Make sure this filename doesn't collide with another URL's filename this run.
	outputPath := filepath.Join(outputDir, filename)           // Build the full local path where this PDF will be saved.

	if _, err := os.Stat(outputPath); err == nil { // If a file already exists at that local path...
		fmt.Printf("[SKIP] Already exists: %s\n", filename) // ...log that it's being skipped...
		return downloadSkipped, nil                         // ...and report it as skipped (already downloaded previously).
	} else if !os.IsNotExist(err) { // If Stat failed for a reason other than "file does not exist" (e.g. permissions)...
		return downloadSkipped, fmt.Errorf("checking existing file: %w", err) // ...treat that as an error rather than assuming the file is missing.
	} // End of existing-file check.

	fmt.Printf("[DOWNLOAD] %s\n", pdfURL) // Log that a fresh download is starting for this URL.

	var lastErr error                                             // Holds the most recent error across retry attempts, for the final failure message.
	for attempt := 1; attempt <= maxDownloadAttempts; attempt++ { // Retry the download up to maxDownloadAttempts times.
		if err := attemptDownload(ctx, client, pdfURL, outputPath); err != nil { // Try to download and save the file once.
			lastErr = err                                                                 // Remember this attempt's error in case all attempts fail.
			fmt.Printf("  attempt %d/%d failed: %v\n", attempt, maxDownloadAttempts, err) // Log which attempt failed and why.
			continue                                                                      // Move on to the next retry attempt.
		} // End of single-attempt error check.
		fmt.Printf("[DONE] %s\n", outputPath) // Log the successful save location.
		return downloadCompleted, nil         // Report success immediately without further retries.
	} // End of retry loop.

	return downloadSkipped, fmt.Errorf("giving up after %d attempts: %w", maxDownloadAttempts, lastErr) // All attempts were exhausted; report final failure.
} // End of downloadPDF.

// attemptDownload downloads pdfURL into a temporary "<outputPath>.part"
// file and only renames it to outputPath once the download has finished
// successfully. This means an interrupted or failed download can never be
// mistaken for a complete PDF on a later run.
func attemptDownload(ctx context.Context, client *http.Client, pdfURL, outputPath string) error { // Performs a single download-and-save attempt for one PDF.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pdfURL, nil) // Build a GET request for the PDF, bound to the cancelable context.
	if err != nil {                                                          // If the request couldn't be constructed...
		return fmt.Errorf("creating request: %w", err) // ...wrap and return the error.
	} // End of request-creation error check.
	req.Header.Set("User-Agent", userAgent) // Attach the configured User-Agent header to the request.

	resp, err := client.Do(req) // Execute the HTTP request to fetch the PDF bytes.
	if err != nil {             // If the network request failed...
		return fmt.Errorf("requesting file: %w", err) // ...wrap and return the error.
	} // End of request-execution error check.
	defer resp.Body.Close() // Ensure the response body is always closed once this function returns.

	if resp.StatusCode != http.StatusOK { // If the server didn't respond with HTTP 200...
		return fmt.Errorf("unexpected status %d", resp.StatusCode) // ...treat it as a failed attempt.
	} // End of status-code check.

	if ct := strings.ToLower(resp.Header.Get("Content-Type")); ct != "" && // If a Content-Type header was provided...
		!strings.Contains(ct, "pdf") && !strings.Contains(ct, "octet-stream") { // ...and it doesn't look like a PDF or generic binary...
		fmt.Printf("  warning: unexpected Content-Type %q\n", ct) // ...warn the user but continue anyway (not a hard failure).
	} // End of Content-Type sanity check.

	tempPath := outputPath + ".part" // Build the path of a temporary file used while the download is in progress.

	file, err := os.Create(tempPath) // Create (or truncate) the temporary ".part" file for writing.
	if err != nil {                  // If the temp file couldn't be created (e.g. permissions, disk issues)...
		return fmt.Errorf("creating %s: %w", tempPath, err) // ...wrap and return the error.
	} // End of temp-file creation error check.

	written, copyErr := io.Copy(file, resp.Body) // Stream the response body into the temp file, tracking bytes written.
	closeErr := file.Close()                     // Close the temp file (capturing any flush/close error) regardless of copy outcome.

	if copyErr != nil { // If the copy from the network to disk failed partway...
		os.Remove(tempPath)                            // ...clean up the incomplete temp file...
		return fmt.Errorf("writing file: %w", copyErr) // ...and return the copy error.
	} // End of copy-error check.
	if closeErr != nil { // If closing the temp file failed (e.g. delayed write error)...
		os.Remove(tempPath)                             // ...clean up the temp file...
		return fmt.Errorf("closing file: %w", closeErr) // ...and return the close error.
	} // End of close-error check.
	if written == 0 { // If nothing was actually written (empty response body)...
		os.Remove(tempPath)                           // ...clean up the empty temp file...
		return fmt.Errorf("downloaded file is empty") // ...and treat this as a failed download.
	} // End of empty-file check.

	if err := os.Rename(tempPath, outputPath); err != nil { // Atomically move the completed temp file into its final destination name.
		os.Remove(tempPath)                                 // If the rename failed, clean up the leftover temp file...
		return fmt.Errorf("saving %s: %w", outputPath, err) // ...and report the rename error.
	} // End of rename error check.

	return nil // The file was downloaded and saved successfully.
} // End of attemptDownload.
