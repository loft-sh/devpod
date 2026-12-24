package feature

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/loft-sh/devpod/pkg/devcontainer/config"
	"github.com/loft-sh/log"
)

// Regression test for https://github.com/loft-sh/devpod/issues/1991:
// when devcontainer.json sets "remoteUser" to a non-root user and the base
// image only has root, features must receive _REMOTE_USER=<remoteUser>.
func TestGetExtendedBuildInfoUsesConfiguredRemoteUser(t *testing.T) {
	dir := t.TempDir()
	featureDir := filepath.Join(dir, "feature")
	if err := os.MkdirAll(featureDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(featureDir, config.DEVCONTAINER_FEATURE_FILE_NAME), []byte(`{"id":"test-feature","version":"1.0.0","name":"test"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(featureDir, "install.sh"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	cfg := &config.DevContainerConfig{
		Origin: filepath.Join(dir, "devcontainer.json"),
	}
	cfg.RemoteUser = "vscode"
	cfg.Features = map[string]interface{}{"./feature": map[string]interface{}{}}
	imageBuildInfo := &config.ImageBuildInfo{
		User:     "root",
		Metadata: &config.ImageMetadataConfig{},
	}

	info, err := GetExtendedBuildInfo(&config.SubstitutionContext{}, imageBuildInfo, "python:3.14-trixie", &config.SubstitutedConfig{Config: cfg, Raw: cfg}, log.Discard, false)
	if err != nil {
		t.Fatal(err)
	}
	if info.FeaturesBuildInfo == nil {
		t.Fatal("expected features build info")
	}

	builtinEnv, err := os.ReadFile(filepath.Join(dir, config.DevPodContextFeatureFolder, "devcontainer-features.builtin.env"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(builtinEnv), "_REMOTE_USER=vscode\n") {
		t.Errorf("expected _REMOTE_USER=vscode in builtin env, got:\n%s", builtinEnv)
	}
	if !strings.Contains(info.FeaturesBuildInfo.DockerfileContent, "getent passwd vscode ") {
		t.Errorf("expected feature Dockerfile to resolve home of vscode, got:\n%s", info.FeaturesBuildInfo.DockerfileContent)
	}
}
