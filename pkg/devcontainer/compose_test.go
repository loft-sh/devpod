package devcontainer

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	composetypes "github.com/compose-spec/compose-go/v2/types"
	"github.com/loft-sh/devpod/pkg/compose"
	"github.com/loft-sh/devpod/pkg/devcontainer/config"
	"github.com/loft-sh/devpod/pkg/devcontainer/metadata"
	"github.com/loft-sh/devpod/pkg/docker"
	"gopkg.in/yaml.v2"
	"gotest.tools/assert"
)

func TestDockerComposeMetadataLabelRoundTrip(t *testing.T) {
	t.Setenv("DEVPOD_TEST_LABEL", "not the literal label value")
	const label = `[{"customizations":{"example":{"message":"It's $DEVPOD_TEST_LABEL"}}}]`
	const service = "workspace"
	dir := t.TempDir()
	r := &runner{ID: service}
	project := r.generateDockerComposeUpProject(
		&config.SubstitutedConfig{Config: &config.DevContainerConfig{}},
		&config.MergedDevContainerConfig{},
		&compose.ComposeHelper{Docker: &docker.DockerHelper{DockerCommand: filepath.Join(dir, "no-docker")}},
		&composetypes.ServiceConfig{Name: service},
		"", "alpine", &config.ImageDetails{},
		map[string]string{metadata.ImageMetadataLabel: label},
	)
	yamlData, err := yaml.Marshal(project)
	assert.NilError(t, err)
	composeFile := filepath.Join(dir, "compose.yaml")
	assert.NilError(t, os.WriteFile(composeFile, yamlData, 0600))

	loaded, err := compose.LoadDockerComposeProject(context.Background(), []string{composeFile}, nil)
	assert.NilError(t, err)
	got := loaded.Services[service].Labels[metadata.ImageMetadataLabel]
	assert.Assert(t, json.Valid([]byte(got)), "invalid metadata JSON: %s", got)
	assert.Equal(t, got, label)
}
