// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateDependabotStructure(t *testing.T) {
	assert.Contains(t, generateDependabotCmd.Use, "dependabot")
	assert.NotEmpty(t, generateDependabotCmd.Short)
	assert.NotNil(t, generateDependabotCmd.RunE)
	assert.Equal(t, "monthly", depUpdateInterval)
}

func TestRunGenerateDependabot(t *testing.T) {
	tmpDir := t.TempDir()

	// Switch to tmpDir
	cwd, _ := os.Getwd()
	require.NoError(t, os.Chdir(tmpDir))
	defer os.Chdir(cwd)

	// Create a dummy repository structure to get coverage for directory scanning
	_ = os.MkdirAll(filepath.Join(tmpDir, ".github"), 0o755)
	_ = os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module github.com/test/repo"), 0o644)
	_ = os.WriteFile(filepath.Join(tmpDir, "package.json"), []byte("{}"), 0o644)

	origOut := generateOutput
	origInterval := depUpdateInterval
	defer func() {
		generateOutput = origOut
		depUpdateInterval = origInterval
	}()

	// Default monthly interval omits schedule.day
	outPath := filepath.Join(tmpDir, ".github", "dependabot.yml")
	generateOutput = outPath
	depUpdateInterval = "monthly"
	require.NoError(t, generateDependabotCmd.RunE(generateDependabotCmd, []string{}))

	monthlyBytes, err := os.ReadFile(outPath)
	require.NoError(t, err)
	monthlyStr := string(monthlyBytes)
	assert.Contains(t, monthlyStr, `interval: "monthly"`)
	assert.NotContains(t, monthlyStr, `day:`)

	// Weekly interval includes schedule.day
	depUpdateInterval = "weekly"
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	generateOutput = ""
	runErr := generateDependabotCmd.RunE(generateDependabotCmd, []string{})
	_ = w.Close()
	os.Stdout = origStdout
	require.NoError(t, runErr)

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	_ = r.Close()
	assert.Contains(t, buf.String(), `interval: "weekly"`)
	assert.Contains(t, buf.String(), `day: "monday"`)
}
