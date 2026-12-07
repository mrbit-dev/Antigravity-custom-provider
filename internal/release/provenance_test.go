package release

import (
	"strings"
	"testing"
	"time"
)

func TestBuildReleaseMetadata(t *testing.T) {
	prov := BuildProvenance("1", "source", time.Unix(0, 0))
	if prov.Project != "arg-luna" || prov.Version != "1" || prov.Source != "source" || prov.GoVersion == "" {
		t.Fatalf("%#v", prov)
	}
	sbom := BuildSBOM("1")
	data, err := MarshalMetadata(sbom)
	if err != nil || !strings.Contains(string(data), "SPDX-2.3") || !strings.Contains(string(data), "MIT") {
		t.Fatalf("%s err=%v", data, err)
	}
}
