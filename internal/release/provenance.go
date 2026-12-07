package release

import (
	"encoding/json"
	"fmt"
	"runtime"
	"time"
)

type Provenance struct {
	Project   string `json:"project"`
	Version   string `json:"version"`
	GoVersion string `json:"goVersion"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	Source    string `json:"source"`
	Generated string `json:"generatedAt"`
}

type SBOM struct {
	SPDXVersion string        `json:"spdxVersion"`
	DataLicense string        `json:"dataLicense"`
	Name        string        `json:"name"`
	VersionInfo string        `json:"versionInfo"`
	Packages    []SBOMPackage `json:"packages"`
}

type SBOMPackage struct {
	Name             string `json:"name"`
	VersionInfo      string `json:"versionInfo"`
	LicenseConcluded string `json:"licenseConcluded"`
}

func BuildProvenance(version, source string, now time.Time) Provenance {
	return Provenance{Project: "arg-luna", Version: version, GoVersion: runtime.Version(), OS: runtime.GOOS, Arch: runtime.GOARCH, Source: source, Generated: now.UTC().Format(time.RFC3339Nano)}
}

func BuildSBOM(version string) SBOM {
	return SBOM{SPDXVersion: "SPDX-2.3", DataLicense: "CC0-1.0", Name: "arg-luna", VersionInfo: version, Packages: []SBOMPackage{{Name: "arg-luna", VersionInfo: version, LicenseConcluded: "MIT"}}}
}

func MarshalMetadata(value any) ([]byte, error) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal release metadata: %w", err)
	}
	return append(data, '\n'), nil
}
