package backend

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPluginManifestPermissionsConsistent(t *testing.T) {
	path := filepath.Join("..", "..", "io.github.lithe-idea.java-navigation", "plugin.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read plugin.json: %v", err)
	}
	var manifest struct {
		Permissions     []string `json:"permissions"`
		LanguageServers []struct {
			RequestMethods       []string `json:"requestMethods"`
			ForwardNotifications []string `json:"forwardNotifications"`
		} `json:"languageServers"`
		Backend json.RawMessage `json:"backend"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("parse plugin.json: %v", err)
	}
	has := make(map[string]bool, len(manifest.Permissions))
	for _, perm := range manifest.Permissions {
		if has[perm] {
			t.Errorf("duplicate permission %q in plugin.json", perm)
		}
		has[perm] = true
	}
	if !slices.IsSorted(manifest.Permissions) {
		t.Errorf("permissions %v should be sorted alphabetically", manifest.Permissions)
	}
	if len(manifest.LanguageServers) > 0 && !has["languageServer.launch"] {
		t.Errorf("languageServers requires languageServer.launch permission")
	}
	for _, srv := range manifest.LanguageServers {
		if (len(srv.RequestMethods) > 0 || len(srv.ForwardNotifications) > 0) && !has["languageServer.request"] {
			t.Errorf("requestMethods/forwardNotifications requires languageServer.request permission")
		}
	}
	if len(manifest.Backend) > 0 && string(manifest.Backend) != "null" && !has["backend.launch"] {
		t.Errorf("backend requires backend.launch permission")
	}
	if (has["editor.actions"] || has["editor.providers"]) && !has["documents.read"] {
		t.Errorf("editor.actions/editor.providers requires documents.read permission (Core manifest rule)")
	}
}

func TestPluginManifestDeclaresJavaToolchainDefinition(t *testing.T) {
	path := filepath.Join("..", "..", "io.github.lithe-idea.java-navigation", "plugin.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read plugin.json: %v", err)
	}
	var manifest struct {
		Requires        map[string]int `json:"requires"`
		RequiresTools   []string       `json:"requiresTools"`
		ToolDefinitions []struct {
			ID           string `json:"id"`
			DisplayName  string `json:"displayName"`
			Category     string `json:"category"`
			Audience     string `json:"audience"`
			HomeVariable string `json:"homeVariable"`
			Executables  []struct {
				ID        string   `json:"id"`
				Kind      string   `json:"kind"`
				Layer     string   `json:"layer"`
				Scope     string   `json:"scope"`
				Variable  string   `json:"variable"`
				Command   string   `json:"command"`
				Platforms []string `json:"platforms"`
			} `json:"executables"`
			Exports []struct {
				Name  string `json:"name"`
				Value string `json:"value"`
			} `json:"exports"`
			PathPrepend []string `json:"pathPrepend"`
		} `json:"toolDefinitions"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("parse plugin.json: %v", err)
	}
	if got := manifest.Requires["toolDefinitions"]; got != 1 {
		t.Fatalf("requires.toolDefinitions = %d, want 1", got)
	}
	if !slices.Contains(manifest.RequiresTools, "java") {
		t.Fatalf("requiresTools %v does not contain java", manifest.RequiresTools)
	}
	if len(manifest.ToolDefinitions) != 1 {
		t.Fatalf("toolDefinitions count = %d, want 1", len(manifest.ToolDefinitions))
	}
	java := manifest.ToolDefinitions[0]
	if java.ID != "java" || java.DisplayName != "JDK" || java.Category != "runtime" || java.Audience != "user" || java.HomeVariable != "JAVA_HOME" {
		t.Fatalf("unexpected java tool definition header: %+v", java)
	}
	exports := make(map[string]string, len(java.Exports))
	for _, entry := range java.Exports {
		exports[entry.Name] = entry.Value
	}
	if exports["JAVA_HOME"] != "${home}" || exports["LITHE_JAVA_PATH"] != "${executable}" {
		t.Fatalf("unexpected exports: %+v", java.Exports)
	}
	if !slices.Contains(java.PathPrepend, "${home}/bin") {
		t.Fatalf("pathPrepend %v missing ${home}/bin", java.PathPrepend)
	}
	var hasProjectSetting, hasGlobalSetting, hasUnixEnv, hasWinEnv, hasCommand, hasInstalled bool
	for _, cand := range java.Executables {
		switch {
		case cand.Kind == "setting" && cand.Layer == "project":
			hasProjectSetting = true
		case cand.Kind == "setting" && cand.Layer == "global":
			hasGlobalSetting = true
		case cand.Kind == "environment" && cand.Variable == "JAVA_HOME" && slices.Contains(cand.Platforms, "macos") && slices.Contains(cand.Platforms, "linux"):
			hasUnixEnv = true
		case cand.Kind == "environment" && cand.Variable == "JAVA_HOME" && slices.Contains(cand.Platforms, "windows"):
			hasWinEnv = true
		case cand.Kind == "command" && cand.Command == "java":
			hasCommand = true
		case cand.Kind == "toolchain" && cand.Scope == "installed":
			hasInstalled = true
		}
	}
	if !hasProjectSetting || !hasGlobalSetting || !hasUnixEnv || !hasWinEnv || !hasCommand || !hasInstalled {
		t.Fatalf("missing required executable candidates: project=%v global=%v unixEnv=%v winEnv=%v command=%v installed=%v",
			hasProjectSetting, hasGlobalSetting, hasUnixEnv, hasWinEnv, hasCommand, hasInstalled)
	}
}
