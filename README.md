# GeoFlip
**Drop. Convert. Go.**

Portable, offline KML ↔ KMZ conversion for Google Earth and Piccolo workflows.

## Status
Development baseline. Windows drag-and-drop GUI plus a dependency-free CLI for Windows, macOS and Linux. Native testing and a cross-platform desktop interface are pending. No production release or license selection yet.

## Usage
Drop KML/KMZ files onto GeoFlip.exe, or run `geoflip file.kml file.kmz`. Outputs appear alongside inputs with collision-safe numbered names. KML is preserved byte for byte. KMZ extra assets are not extracted; warnings are shown. External assets are not packaged. Ambiguous archives and malformed XML are rejected. Maximum KML size: 512 MiB.

## Build
Go 1.23+. `go test ./...`; `go build -tags cli -o geoflip .` for CLI. Windows GUI: `go build -ldflags="-H windowsgui" -o GeoFlip.exe .`.

## Safety
GeoFlip does not validate mission semantics, coordinate order, altitude or flight suitability. Verify converted files in the target application. Use only sanitized files in bug reports. Unsigned binaries may trigger operating system warnings.

## Roadmap
Cross-platform GUI, native testing, draft releases and documentation. MIT license proposed; pending owner approval.
