package openmensa

import (
	"runtime/debug"
	"testing"
)

func TestVersionFromBuildInfo(t *testing.T) {
	tests := []struct {
		name string
		bi   *debug.BuildInfo
		want string
	}{
		{
			name: "dependency version",
			bi:   &debug.BuildInfo{Deps: []*debug.Module{{Path: modulePath, Version: "v2.1.0"}}},
			want: "2.1.0",
		},
		{
			name: "devel dependency is skipped",
			bi:   &debug.BuildInfo{Deps: []*debug.Module{{Path: modulePath, Version: "(devel)"}}},
			want: "",
		},
		{
			name: "unrelated dependency",
			bi:   &debug.BuildInfo{Deps: []*debug.Module{{Path: "example.com/other", Version: "v1.2.3"}}},
			want: "",
		},
		{
			name: "library built as the main module",
			bi:   &debug.BuildInfo{},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := versionFromBuildInfo(tt.bi); got != tt.want {
				t.Errorf("versionFromBuildInfo() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolvedVersionFallback(t *testing.T) {
	// The test binary is built from the library's own module with no
	// injected version and no recorded dependency, so resolution must
	// fall back to the source default.
	if got := ResolvedVersion(); got != fallbackVersion {
		t.Errorf("ResolvedVersion() = %q, want %q", got, fallbackVersion)
	}
}

func TestValidBuildVersion(t *testing.T) {
	if validBuildVersion("") {
		t.Error("empty version should be invalid")
	}
	if validBuildVersion("(devel)") {
		t.Error("(devel) should be invalid")
	}
	if !validBuildVersion("v2.0.0") {
		t.Error("v2.0.0 should be valid")
	}
}
