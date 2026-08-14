package main // Defines this file as part of the main executable package.

import ( // Starts the import section for the packages used by the program.
	"fmt"           // Provides formatted printing to the terminal.
	"io"            // Provides functions for reading and copying data streams.
	"net/http"      // Provides HTTP client functionality for downloading web pages and PDFs.
	"net/url"       // Provides URL parsing and URL resolution functionality.
	"os"            // Provides filesystem operations such as creating directories and files.
	"path/filepath" // Provides functions for safely working with filesystem paths.
	"regexp"        // Provides regular-expression functionality for finding PDF links.
	"strings"       // Provides string manipulation functions.
) // Ends the import section.

const baseURL = "https://www.uniarch.cn" // Defines the base website URL used for relative PDF links.

var pages = []string{ // Creates a list containing the Uniarch pages that will be scanned.
	"https://www.uniarch.cn/Support/Download/Product_Resource/Network_Cameras/", // Defines the Network Cameras download page.
	"https://www.uniarch.cn/Support/Download/Brochures/",                        // Defines the Brochures download page.
} // Ends the list of pages.

func main() { // Defines the main function where program execution starts.
	// Create PDFs directory if it doesn't exist. // Explains that the destination directory will be created when necessary.
	if err := os.MkdirAll("PDFs", 0755); err != nil { // Creates the PDFs directory and checks whether an error occurred.
		fmt.Printf("Failed to create PDFs directory: %v\n", err) // Prints the directory creation error.
		return                                                   // Stops the program because downloading cannot continue without the directory.
	} // Ends the directory creation error check.

	seen := make(map[string]bool) // Creates a map for remembering PDF URLs that have already been processed.

	for _, pageURL := range pages { // Loops through every Uniarch page in the pages list.
		fmt.Printf("\nScanning: %s\n", pageURL) // Prints the page currently being scanned.

		pdfURLs, err := findPDFURLs(pageURL) // Downloads the page and extracts all PDF URLs from its HTML.
		if err != nil {                      // Checks whether scanning the page produced an error.
			fmt.Printf("Failed to scan page: %v\n", err) // Prints the scanning error.
			continue                                     // Skips this page and continues with the next page.
		} // Ends the scanning error check.

		fmt.Printf("Found %d PDF(s)\n", len(pdfURLs)) // Displays how many PDFs were found on the page.

		for _, pdfURL := range pdfURLs { // Loops through every PDF URL found on the current page.
			if seen[pdfURL] { // Checks whether this PDF URL was already processed.
				continue // Skips duplicate PDF URLs.
			} // Ends the duplicate URL check.

			seen[pdfURL] = true // Marks this PDF URL as processed.

			if err := downloadPDF(pdfURL); err != nil { // Attempts to download the PDF and checks for errors.
				fmt.Printf("ERROR: %v\n", err) // Prints the download error without stopping the entire program.
			} // Ends the download error check.
		} // Ends the PDF URL loop.
	} // Ends the page loop.
} // Ends the main function.

func findPDFURLs(pageURL string) ([]string, error) { // Defines a function that finds PDF URLs on a webpage.
	client := &http.Client{} // Creates an HTTP client for making the webpage request.

	req, err := http.NewRequest("GET", pageURL, nil) // Creates an HTTP GET request for the supplied page URL.
	if err != nil {                                  // Checks whether creating the request failed.
		return nil, err // Returns the error to the caller.
	} // Ends the request creation error check.

	req.Header.Set("User-Agent", "Mozilla/5.0") // Makes the request look like it came from a normal web browser.

	resp, err := client.Do(req) // Sends the HTTP request to the Uniarch website.
	if err != nil {             // Checks whether the HTTP request failed.
		return nil, err // Returns the HTTP error to the caller.
	} // Ends the HTTP request error check.

	defer resp.Body.Close() // Ensures the HTTP response body is closed when this function finishes.

	if resp.StatusCode != http.StatusOK { // Checks whether the server returned HTTP 200 OK.
		return nil, fmt.Errorf("HTTP status %d", resp.StatusCode) // Returns an error containing the server's HTTP status.
	} // Ends the HTTP status check.

	body, err := io.ReadAll(resp.Body) // Reads the complete HTML response into memory.
	if err != nil {                    // Checks whether reading the HTML failed.
		return nil, err // Returns the read error to the caller.
	} // Ends the HTML reading error check.

	html := string(body) // Converts the downloaded HTML bytes into a string.

	// Find href values ending in .pdf. // Explains that the following regular expression searches for PDF links.
	re := regexp.MustCompile(`(?i)href\s*=\s*["']([^"']+\.pdf(?:\?[^"']*)?)["']`) // Creates a case-insensitive regex that extracts PDF href values.

	matches := re.FindAllStringSubmatch(html, -1) // Searches the entire HTML document for every matching PDF link.

	var pdfURLs []string // Creates an empty list that will contain the discovered PDF URLs.

	for _, match := range matches { // Loops through every regex match found in the HTML.
		if len(match) < 2 { // Makes sure the regex match contains the captured URL.
			continue // Skips invalid matches.
		} // Ends the match validation.

		href := strings.TrimSpace(match[1]) // Gets the PDF href and removes unnecessary whitespace.

		fullURL, err := makeAbsoluteURL(href, pageURL) // Converts relative PDF paths into complete URLs.
		if err != nil {                                // Checks whether URL conversion failed.
			fmt.Printf("Skipping invalid URL %q: %v\n", href, err) // Prints information about the invalid URL.
			continue                                               // Skips the invalid PDF link.
		} // Ends the URL conversion error check.

		alreadyFound := false // Creates a flag used to detect duplicate PDF URLs on the same page.

		for _, existing := range pdfURLs { // Loops through the PDF URLs already discovered.
			if existing == fullURL { // Checks whether this PDF URL was already found.
				alreadyFound = true // Marks the URL as a duplicate.
				break               // Stops searching because the duplicate was found.
			} // Ends the duplicate comparison.
		} // Ends the existing URL loop.

		if !alreadyFound { // Checks whether this PDF URL is new.
			pdfURLs = append(pdfURLs, fullURL) // Adds the new PDF URL to the list.
		} // Ends the new URL check.
	} // Ends the regex match loop.

	return pdfURLs, nil // Returns all discovered PDF URLs without an error.
} // Ends the findPDFURLs function.

func makeAbsoluteURL(href string, pageURL string) (string, error) { // Defines a function that converts relative links into absolute URLs.
	if strings.HasPrefix(strings.ToLower(href), "http://") || // Checks whether the href already starts with HTTP.
		strings.HasPrefix(strings.ToLower(href), "https://") { // Checks whether the href already starts with HTTPS.
		return href, nil // Returns the URL unchanged because it is already absolute.
	} // Ends the absolute URL check.

	base, err := url.Parse(pageURL) // Parses the webpage URL into a URL structure.
	if err != nil {                 // Checks whether parsing the webpage URL failed.
		return "", err // Returns the parsing error.
	} // Ends the webpage URL parsing error check.

	ref, err := url.Parse(href) // Parses the relative PDF path into a URL structure.
	if err != nil {             // Checks whether parsing the PDF path failed.
		return "", err // Returns the parsing error.
	} // Ends the PDF path parsing error check.

	return base.ResolveReference(ref).String(), nil // Combines the website URL with the relative PDF path and returns the complete URL.
} // Ends the makeAbsoluteURL function.

func downloadPDF(pdfURL string) error { // Defines a function that downloads one PDF file.
	parsedURL, err := url.Parse(pdfURL) // Parses the PDF URL so its filename can be extracted.
	if err != nil {                     // Checks whether parsing the PDF URL failed.
		return fmt.Errorf("invalid PDF URL %q: %w", pdfURL, err) // Returns an error containing the invalid URL.
	} // Ends the PDF URL parsing error check.

	filename := filepath.Base(parsedURL.Path) // Extracts the filename from the PDF URL path.

	filename, err = url.PathUnescape(filename) // Decodes URL-encoded characters such as %20 back into normal characters.
	if err != nil {                            // Checks whether decoding the filename failed.
		return fmt.Errorf("failed to decode filename: %w", err) // Returns the filename decoding error.
	} // Ends the filename decoding error check.

	if filename == "" || filename == "." || filename == "/" { // Checks whether a usable filename could not be extracted.
		return fmt.Errorf("could not determine filename from %s", pdfURL) // Returns an error explaining that the filename is missing.
	} // Ends the filename validation.

	if !strings.HasSuffix(strings.ToLower(filename), ".pdf") { // Checks whether the extracted filename actually ends with .pdf.
		return nil // Silently ignores files that are not PDFs.
	} // Ends the PDF extension check.

	outputPath := filepath.Join("PDFs", filename) // Builds the complete local path where the PDF will be stored.

	if _, err := os.Stat(outputPath); err == nil { // Checks whether the PDF already exists in the PDFs directory.
		fmt.Printf("[SKIP] Already exists: %s\n", filename) // Reports that the existing file will not be downloaded again.
		return nil                                          // Stops processing this PDF because it already exists.
	} else if !os.IsNotExist(err) { // Checks whether the file check failed for a reason other than the file not existing.
		return fmt.Errorf("could not check existing file: %w", err) // Returns the filesystem error.
	} // Ends the existing-file check.

	fmt.Printf("[DOWNLOAD] %s\n", pdfURL) // Displays the URL that is about to be downloaded.

	client := &http.Client{} // Creates an HTTP client for downloading the PDF.

	req, err := http.NewRequest("GET", pdfURL, nil) // Creates an HTTP GET request for the PDF.
	if err != nil {                                 // Checks whether creating the PDF request failed.
		return err // Returns the request creation error.
	} // Ends the request creation error check.

	req.Header.Set("User-Agent", "Mozilla/5.0") // Uses a browser-like User-Agent for the PDF request.

	resp, err := client.Do(req) // Sends the PDF download request.
	if err != nil {             // Checks whether the PDF request failed.
		return err // Returns the HTTP request error.
	} // Ends the PDF request error check.

	defer resp.Body.Close() // Ensures the PDF HTTP response body is closed after downloading.

	if resp.StatusCode != http.StatusOK { // Checks whether the server returned HTTP 200 OK.
		return fmt.Errorf("HTTP status %d for %s", resp.StatusCode, pdfURL) // Returns an error if the server returned another status.
	} // Ends the HTTP status check.

	tempPath := outputPath + ".part" // Creates a temporary filename used while the PDF is downloading.

	file, err := os.Create(tempPath) // Creates the temporary file for the downloaded PDF.
	if err != nil {                  // Checks whether creating the temporary file failed.
		return fmt.Errorf("failed to create %s: %w", tempPath, err) // Returns the file creation error.
	} // Ends the temporary file creation error check.

	_, copyErr := io.Copy(file, resp.Body) // Copies the PDF data from the HTTP response directly into the temporary file.
	closeErr := file.Close()               // Closes the temporary file after the download finishes.

	if copyErr != nil { // Checks whether copying the PDF data failed.
		os.Remove(tempPath)                               // Deletes the incomplete temporary download.
		return fmt.Errorf("download failed: %w", copyErr) // Returns the download error.
	} // Ends the download error check.

	if closeErr != nil { // Checks whether closing the temporary file failed.
		os.Remove(tempPath)                                     // Deletes the temporary file because it may not have been safely written.
		return fmt.Errorf("failed to close file: %w", closeErr) // Returns the file closing error.
	} // Ends the file closing error check.

	if err := os.Rename(tempPath, outputPath); err != nil { // Renames the completed temporary file to its final PDF filename.
		os.Remove(tempPath)                                         // Removes the temporary file if the rename operation failed.
		return fmt.Errorf("failed to save %s: %w", outputPath, err) // Returns the rename error.
	} // Ends the rename error check.

	fmt.Printf("[DONE] %s\n", outputPath) // Reports that the PDF was successfully downloaded.

	return nil // Indicates that the PDF download completed successfully.
} // Ends the downloadPDF function.
