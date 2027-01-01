// SPDX-License-Identifier: MIT

package claude

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/sessionbus/claude-peer/wrappers/claude/interactive"
	"github.com/sessionbus/peer-common/modelcatalog"
)

func (*Wrapper) Models(ctx context.Context) ([]string, error) {
	path, err := interactive.NativePath(interactive.Environment(os.Environ()), ".")
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(path) {
		// Execute the path already selected by NativePath without a second PATH lookup.
		path = "." + string(os.PathSeparator) + path
	}
	cmd := modelcatalog.Command(ctx, path, "-p", "--input-format", "stream-json",
		"--output-format", "stream-json", "--verbose", "--no-session-persistence", "--strict-mcp-config")
	response, err := modelcatalog.Control(ctx, cmd, "initialize")
	if err != nil {
		return nil, err
	}
	var catalog struct {
		Models []struct {
			Value string `json:"value"`
		} `json:"models"`
	}
	if json.Unmarshal(response, &catalog) != nil || catalog.Models == nil {
		return nil, errors.New("invalid Claude model catalog")
	}
	models := make([]string, 0, len(catalog.Models))
	for _, model := range catalog.Models {
		models = append(models, model.Value)
	}
	return models, nil
}
