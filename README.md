# Uniarch CN Documentation

> **Preserve the documentation. Understand the hardware. Improve interoperability. Extend the life of existing devices.**

[![Go](https://img.shields.io/badge/Go-1.20%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

A community-driven project for **preserving, organizing, and making Uniarch network-camera documentation easier to access**.

The project also provides a lightweight Go utility for automatically collecting PDF documentation from publicly accessible Uniarch resource pages.

---

## Table of Contents

- [Why This Project Exists](#why-this-project-exists)
- [Project Goals](#project-goals)
  - [1. Safer and Easier Installation](#1-safer-and-easier-installation)
  - [2. Better Understanding and Usage](#2-better-understanding-and-usage)
  - [3. Documentation Preservation](#3-documentation-preservation)
  - [4. Interoperability](#4-interoperability)
  - [5. Research and Reverse Engineering](#5-research-and-reverse-engineering)
  - [6. Affordable and Longer-Lived Hardware](#6-affordable-and-longer-lived-hardware)
- [What This Repository Contains](#what-this-repository-contains)
- [Documentation Sources](#documentation-sources)
- [Downloader Features](#downloader-features)
- [Requirements](#requirements)
- [Installation](#installation)
- [Usage](#usage)
- [How the Downloader Works](#how-the-downloader-works)
- [Duplicate Handling](#duplicate-handling)
- [Safe Download Handling](#safe-download-handling)
- [Adding Documentation Sources](#adding-documentation-sources)
- [Building a Standalone Executable](#building-a-standalone-executable)
- [Dependencies](#dependencies)
- [Project Structure](#project-structure)
- [Interoperability and Research](#interoperability-and-research)
- [Responsible Research](#responsible-research)
- [What This Project Is Not](#what-this-project-is-not)
- [Why Interoperability Matters](#why-interoperability-matters)
- [Why Documentation Preservation Matters](#why-documentation-preservation-matters)
- [Environmental Benefits](#environmental-benefits)
- [Long-Term Vision](#long-term-vision)
- [Contributing](#contributing)
- [License](#license)
- [Disclaimer](#disclaimer)
- [Official Resources](#official-resources)
- [Support the Project](#support-the-project)
- [The Bigger Idea](#the-bigger-idea)

---

## Why This Project Exists

Network cameras are increasingly capable and affordable, but getting the most out of them can still be unnecessarily difficult.

Important information can be spread across:

- Product pages
- Datasheets
- User manuals
- Installation guides
- Brochures
- Firmware documentation
- Network documentation
- Protocol documentation
- Technical specifications

Over time, websites change, products are discontinued, URLs are reorganized, and older documentation can become difficult to locate.

That creates a problem for people who already own the hardware. A camera may still work perfectly, but finding the documentation required to install, configure, troubleshoot, integrate, or understand it can become difficult.

This repository exists to help solve that problem.

> **The goal is to make useful camera documentation easier to find, preserve, understand, and use.**

---

## Project Goals

### 1. Safer and Easier Installation

Installing a network camera should not require guesswork. Having access to the correct documentation can help users understand:

- Power requirements
- PoE requirements
- Network requirements
- IP configuration
- Initial setup
- Factory-reset procedures
- Mounting requirements
- Environmental specifications
- Supported accessories
- Storage requirements
- Network ports and services
- Installation precautions

Good documentation can reduce installation mistakes and help users configure equipment correctly.

### 2. Better Understanding and Usage

A network camera is often capable of much more than simply displaying a video stream. Depending on the model, documentation may describe:

- RTSP streaming
- ONVIF support
- Video codecs
- Multiple video streams
- Resolution and frame-rate settings
- Audio
- Motion detection
- Events and alarms
- Recording
- Storage
- Image configuration
- Network configuration
- Time synchronization
- User management
- Web interfaces
- APIs
- Integration options

Making this information easier to access helps people use the hardware they already own more effectively.

### 3. Documentation Preservation

Websites change. Products are discontinued. Pages are redesigned. URLs disappear. Documentation can become difficult or impossible to find.

Preserving publicly available documentation can help prevent useful technical information from disappearing. This repository is intended to provide an additional, community-accessible archive of documentation that can be referenced in the future.

**The objective is preservation, not replacement.** The manufacturer's official documentation remains the authoritative source whenever it is available. This project simply makes publicly available information easier to collect and preserve.

### 4. Interoperability

Network cameras commonly use established networking, video, and device-management protocols. Understanding those protocols can make it possible to integrate cameras with software other than the manufacturer's applications. Examples include:

- **RTSP** — Real Time Streaming Protocol
- **ONVIF** — Open Network Video Interface Forum standards
- **RTP** — Real-time Transport Protocol
- **HTTP / HTTPS**
- **TCP / UDP**
- **DHCP**
- **DNS**
- **NTP**

Better documentation can help developers build integrations for:

- Open-source NVR software
- Home automation
- Video-management systems
- Custom applications
- Monitoring platforms
- Recording systems
- Network-management tools
- Automation systems

The goal is to encourage **interoperability and user choice**.

### 5. Research and Reverse Engineering

This repository can also serve as a starting point for legitimate technical research. Documentation can help researchers and developers understand:

- Camera capabilities
- Hardware specifications
- Supported protocols
- Network interfaces
- Configuration options
- Software interfaces
- Product differences
- Integration possibilities

For hardware that you own or are authorized to test, this information can be combined with controlled experimentation to better understand how the device works. Potential areas include:

- Network protocol research
- Hardware research
- Firmware research
- Protocol interoperability
- Open-source integrations
- Security research
- Device longevity
- Digital preservation

**Why does this matter?** Understanding existing hardware can lead to better software, better integrations, better security, and longer device lifetimes.

### 6. Affordable and Longer-Lived Hardware

One of the broader goals of this project is to improve the value of affordable camera hardware. A camera should not necessarily become obsolete simply because:

- A product has been discontinued.
- A manufacturer's software has changed.
- A proprietary application is no longer maintained.
- Documentation becomes difficult to find.
- A cloud service changes or disappears.
- A user wants to integrate the device with different software.

If existing hardware can continue to be used safely and effectively, unnecessary replacement can potentially be avoided. Better documentation and interoperability can therefore contribute to:

- Longer hardware lifetimes
- Less electronic waste
- More software choices
- Better competition
- More reusable hardware
- Lower overall system costs

> **The objective is not merely to collect PDFs. The objective is to help people understand, use, integrate, maintain, and extend the life of hardware they already own.**

---

## What This Repository Contains

The repository currently contains a small Go-based documentation downloader. Its primary job is to:

1. Visit specified Uniarch documentation pages.
2. Download the page HTML.
3. Find links pointing to PDF files.
4. Convert relative URLs into complete URLs.
5. Detect duplicate PDF URLs.
6. Check whether the PDF already exists locally.
7. Download missing documents.
8. Store the documents inside `PDFs/`.
9. Use temporary files during downloads.
10. Preserve successfully downloaded files.

The program intentionally uses only the Go standard library.

---

## Documentation Sources

The downloader currently scans the following Uniarch pages:

- **Network Cameras** — `https://www.uniarch.cn/Support/Download/Product_Resource/Network_Cameras/`
- **Brochures** — `https://www.uniarch.cn/Support/Download/Brochures/`

Additional publicly accessible documentation pages can be added to the configuration in `main.go`.

---

## Downloader Features

| Feature                      | Description                                           |
| ---------------------------- | ----------------------------------------------------- |
| PDF discovery                | Automatically finds PDF links in HTML                 |
| URL resolution               | Converts relative paths into complete URLs            |
| Duplicate detection          | Prevents the same URL from being processed repeatedly |
| Existing-file detection      | Skips PDFs that already exist locally                 |
| Automatic directory creation | Creates `PDFs/` when necessary                        |
| Temporary downloads          | Uses `.part` files during downloads                   |
| Browser-like User-Agent      | Helps avoid simple server-side request filtering      |
| Standard library only        | No third-party Go dependencies                        |
| Repeatable execution         | Can safely be run again to find new documents         |

---

## Requirements

You need:

- Go 1.20 or newer
- Internet access
- Access to the Uniarch website

Check your Go installation:

```bash
go version
```

Example:

```text
go version go1.24.0 linux/amd64
```

The exact Go version is not important as long as it is compatible with the code.

---

## Installation

Clone the repository:

```bash
git clone https://github.com/prajwalkoirala638/uniarch-cn-documentation.git
```

Enter the project directory:

```bash
cd uniarch-cn-documentation
```

---

## Usage

Run the downloader directly with:

```bash
go run main.go
```

The program automatically creates `PDFs/` if it does not already exist. Downloaded documents will be stored there.

Example:

```text
PDFs/
├── Uniarch Product Catalog.pdf
├── Network Camera Datasheet.pdf
├── Installation Guide.pdf
├── Product Brochure.pdf
└── ...
```

### Example Output

A typical execution may look like:

```text
Scanning: https://www.uniarch.cn/Support/Download/Product_Resource/Network_Cameras/
Found 25 PDF(s)

[DOWNLOAD] https://www.uniarch.cn/res/202602/04/example.pdf
[DONE] PDFs/example.pdf

[SKIP] Already exists: another-document.pdf

Scanning: https://www.uniarch.cn/Support/Download/Brochures/
Found 12 PDF(s)

[DOWNLOAD] https://www.uniarch.cn/res/202602/04/catalog.pdf
[DONE] PDFs/catalog.pdf
```

The number of documents will change as Uniarch updates its website.

---

## How the Downloader Works

The downloader follows a straightforward process:

```text
                    ┌─────────────────────┐
                    │   Uniarch Website    │
                    └──────────┬──────────┘
                               │
                               ▼
                    ┌─────────────────────┐
                    │   Download HTML      │
                    └──────────┬──────────┘
                               │
                               ▼
                    ┌─────────────────────┐
                    │   Find PDF links     │
                    └──────────┬──────────┘
                               │
                               ▼
                    ┌─────────────────────┐
                    │   Resolve URLs       │
                    └──────────┬──────────┘
                               │
                               ▼
                    ┌─────────────────────┐
                    │   Duplicate URL?     │
                    └──────────┬──────────┘
                               │
                               ▼
                    ┌─────────────────────┐
                    │ File already exists? │
                    └──────────┬──────────┘
                               │
                 ┌─────────────┴─────────────┐
                 │                           │
                YES                          NO
                 │                           │
                 ▼                           ▼
              ┌──────┐             ┌─────────────────┐
              │ Skip │             │  Download PDF    │
              └──────┘             └────────┬────────┘
                                             │
                                             ▼
                                    ┌─────────────────┐
                                    │  Save as .part   │
                                    └────────┬────────┘
                                             │
                                             ▼
                                    ┌─────────────────┐
                                    │ Download done?   │
                                    └────────┬────────┘
                                             │
                                             ▼
                                    ┌─────────────────┐
                                    │  Rename to .pdf  │
                                    └─────────────────┘
```

---

## Duplicate Handling

The downloader protects against duplicate downloads in two ways.

### Existing Files

Before downloading a PDF, it checks whether the corresponding filename already exists in `PDFs/`.

If it exists:

```text
[SKIP] Already exists: document.pdf
```

The file is not downloaded again. This makes it possible to run the downloader repeatedly.

### Duplicate URLs

A PDF can sometimes appear on more than one page. The program maintains an in-memory set of URLs that have already been processed during the current execution. This prevents the same URL from being downloaded twice during one run.

---

## Safe Download Handling

Instead of immediately writing to the final filename, the downloader first creates a temporary file:

```text
document.pdf.part
```

The PDF is downloaded into that file. Only after the download completes successfully does the program rename it:

```text
document.pdf
```

This provides an additional safeguard against incomplete downloads. If the download is interrupted, the incomplete `.part` file will not be mistaken for a completed PDF.

---

## Adding Documentation Sources

The source URLs are defined in `main.go`:

```go
var pages = []string{
    "https://www.uniarch.cn/Support/Download/Product_Resource/Network_Cameras/",
    "https://www.uniarch.cn/Support/Download/Brochures/",
}
```

You can add another publicly accessible documentation page:

```go
var pages = []string{
    "https://www.uniarch.cn/Support/Download/Product_Resource/Network_Cameras/",
    "https://www.uniarch.cn/Support/Download/Brochures/",
    "https://www.uniarch.cn/Support/Download/Product_Resource/",
}
```

Then run:

```bash
go run main.go
```

---

## Building a Standalone Executable

Instead of using `go run`, you can build the program.

### Linux

```bash
go build -o uniarch-downloader main.go
./uniarch-downloader
```

### Windows

```powershell
go build -o uniarch-downloader.exe main.go
.\uniarch-downloader.exe
```

### macOS

```bash
go build -o uniarch-downloader main.go
./uniarch-downloader
```

---

## Dependencies

The downloader uses only the Go standard library. There are no third-party Go dependencies.

The program uses packages including:

- `fmt`
- `io`
- `net/http`
- `net/url`
- `os`
- `path/filepath`
- `regexp`
- `strings`

Keeping the program dependency-free makes it easier to build, inspect, maintain, and distribute.

---

## Project Structure

```text
uniarch-cn-documentation/
│
├── .gitignore
├── LICENSE
├── README.md
├── main.go
│
└── PDFs/
    ├── documentation-1.pdf
    ├── documentation-2.pdf
    └── ...
```

The `PDFs/` directory may not exist until the downloader is executed.

---

## Interoperability and Research

The documentation preserved by this project may be useful for more than installation. It can also provide a foundation for legitimate research into how network-camera hardware works.

### Network Protocols

Depending on the camera model, documentation may provide information relevant to:

- RTSP
- ONVIF
- RTP
- HTTP
- HTTPS
- TCP
- UDP
- DHCP
- DNS
- NTP

Understanding these protocols can help developers build compatible software.

### Software Integration

Documentation can help developers integrate cameras with:

- NVR systems
- Home-automation platforms
- Video-management software
- Recording applications
- Monitoring systems
- Custom software
- Network-management systems

### Hardware Research

Product documentation can provide useful information about:

- Image sensors
- Resolution
- Lens specifications
- Frame rates
- Power requirements
- PoE
- Environmental ratings
- Storage
- Audio
- Interfaces
- Product variants
- Supported features

This information can help users make informed decisions when purchasing, installing, repairing, or reusing hardware.

### Reverse Engineering

Reverse engineering can be valuable when performed responsibly and lawfully. Studying hardware that you own can help answer questions such as:

- How does the device communicate?
- Which protocols does it implement?
- What interfaces does it expose?
- How can it interoperate with other software?
- What functionality does the hardware actually provide?
- Can older hardware be integrated into modern systems?
- Can existing hardware continue to be useful without proprietary software?

The goal is understanding and interoperability, not unauthorized access.

---

## Responsible Research

Only research devices and systems that you own or are explicitly authorized to test.

When performing technical or security research:

- Use equipment you own or have permission to test.
- Prefer an isolated test network where appropriate.
- Do not access cameras belonging to other people.
- Do not attempt to bypass authentication without authorization.
- Do not disrupt devices or networks you do not control.
- Do not collect or expose private information.
- Follow applicable laws and regulations.
- Respect software licenses and intellectual-property rights.
- Follow responsible vulnerability-disclosure practices.

Documentation in this repository does not provide authorization to access or modify any device.

---

## What This Project Is Not

This repository is **not**:

- An official Uniarch project
- Affiliated with Uniarch
- A replacement for official Uniarch support
- A credential repository
- A collection of private camera information
- A tool for unauthorized camera access
- A tool for compromising third-party systems

Its purpose is documentation preservation, education, interoperability, and legitimate research.

---

## Why Interoperability Matters

Proprietary ecosystems can make hardware harder to reuse. When users have access to documentation and standard protocols, they have more opportunities to:

- Choose their own software.
- Build their own integrations.
- Use open-source tools.
- Continue using older hardware.
- Repair and maintain equipment.
- Understand the capabilities of products they own.
- Reduce unnecessary hardware replacement.

Interoperability gives users more control over the technology they purchase.

---

## Why Documentation Preservation Matters

Documentation is part of the history and usefulness of hardware.

Consider an older camera that still works perfectly. The hardware may be functional, but the original product page might have disappeared. Without documentation, a future owner may not know:

- Which power supply is required.
- Whether PoE is supported.
- Which protocols are available.
- How to reset the device.
- What its specifications are.
- Which features it supports.
- How to configure it correctly.

Preserving documentation helps prevent useful hardware knowledge from disappearing.

---

## Environmental Benefits

Extending the life of existing hardware can also reduce unnecessary electronic waste.

If better documentation and interoperability allow someone to keep using an existing camera for several more years, replacing that camera may no longer be necessary.

This project is therefore also motivated by a simple principle:

> Use existing hardware for as long as it remains safe, useful, and appropriate.

---

## Long-Term Vision

The current project is intentionally small, but it can grow into a broader documentation and interoperability resource. Potential future improvements include:

- [ ] Searchable documentation archive
- [ ] Camera model index
- [ ] Product specification database
- [ ] Protocol compatibility information
- [ ] RTSP configuration references
- [ ] ONVIF compatibility information
- [ ] Installation guides
- [ ] Troubleshooting guides
- [ ] NVR compatibility information
- [ ] Open-source integration documentation
- [ ] Hardware research
- [ ] Responsible security research
- [ ] Automated documentation updates
- [ ] Documentation metadata extraction
- [ ] Better PDF organization
- [ ] Checksums for archived documents
- [ ] Automated tests for the downloader

The long-term objective is to make information about existing camera hardware easier to access, understand, and use.

---

## Contributing

Contributions are welcome. You can contribute by:

- Improving the downloader
- Adding documentation sources
- Reporting broken URLs
- Improving error handling
- Adding automated tests
- Improving the README
- Adding camera model information
- Documenting supported protocols
- Testing compatibility
- Building integrations
- Sharing legitimate technical research
- Improving documentation organization

Before submitting security-related research, ensure that the research was performed on equipment you own or are authorized to test.

---

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE) for the complete license text.

---

## Disclaimer

This is an independent community project and is not affiliated with, sponsored by, or endorsed by Uniarch. Uniarch and its product names are trademarks of their respective owners.

This project retrieves documents from publicly accessible sources. Users are responsible for complying with applicable copyright laws, licenses, website terms, and other applicable requirements when downloading, storing, modifying, or redistributing documentation.

Nothing in this repository grants permission to access, modify, or interfere with any camera, computer system, network, or other device.

The maintainers are not responsible for how users choose to use the information or software contained in this repository.

---

## Official Resources

For official product information and support, refer to Uniarch's website:

**Uniarch** — <https://www.uniarch.cn/>

This repository should be considered an independent community resource rather than an official source.

---

## Support the Project

If this project is useful to you, consider:

- ⭐ Starring the repository
- 🐛 Reporting bugs
- 💡 Suggesting improvements
- 🔧 Submitting pull requests
- 📚 Contributing documentation
- 🧪 Testing the downloader
- 🔬 Sharing legitimate interoperability research
- 📖 Helping document older hardware

Every contribution helps preserve technical knowledge and improve access to existing hardware.

---

## The Bigger Idea

A camera should not become useless simply because a webpage disappears.

A device should not necessarily need to be replaced because its original software changes.

A product owner should be able to understand the hardware they purchased.

An installer should be able to find the information required to configure equipment correctly.

A developer should be able to build integrations.

A researcher should be able to study hardware they are authorized to examine.

And older hardware should have the opportunity to remain useful for as long as it is safe and practical to use.

**Preserve the documentation. Understand the hardware. Improve interoperability. Support responsible research. Extend the life of existing devices. Reduce unnecessary replacement. Make technology more accessible and affordable for everyone.**

---

## Repository

<https://github.com/prajwalkoirala638/uniarch-cn-documentation>

## Official Uniarch Website

<https://www.uniarch.cn/>
