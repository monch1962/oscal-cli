package componentdef

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// BuildTree walks a provider directory tree of per-service JSON files and
// returns one TreeDoc per top-level provider directory, in lexicographic
// provider order. Within a provider, files are aggregated in lexicographic
// relative-path order so the output is deterministic. A file placed directly
// under root (not in a provider dir) is an error.
func BuildTree(root string) ([]TreeDoc, error) {
	return BuildTreeWith(root, BuildOptions{})
}

// BuildTreeWith is BuildTree with an explicit default control source, applied to
// service files that do not carry their own. The Provider field is set per
// directory and ignored here.
func BuildTreeWith(root string, opts BuildOptions) ([]TreeDoc, error) {
	providerFiles, err := walk(root)
	if err != nil {
		return nil, err
	}
	providers := make([]string, 0, len(providerFiles))
	for name := range providerFiles {
		providers = append(providers, name)
	}
	sort.Strings(providers)

	docs := make([]TreeDoc, 0, len(providers))
	for _, provider := range providers {
		files := providerFiles[provider]
		m := Manifest{}
		for _, rel := range files {
			path := filepath.Join(root, rel)
			data, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			mc, err := parseManifestControl(data, rel)
			if err != nil {
				return nil, err
			}
			m = append(m, mc)
		}
		scoped := opts
		scoped.Provider = provider
		doc, err := BuildWith(m, scoped)
		if err != nil {
			return nil, err
		}
		docs = append(docs, TreeDoc{Provider: provider, Document: doc})
	}
	return docs, nil
}

// walk returns, per top-level provider dir, the sorted list of relative JSON
// file paths beneath it. A .json file directly under root is an error.
func walk(root string) (map[string][]string, error) {
	out := map[string][]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(d.Name()) != ".json" {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		parts := strings.Split(rel, string(filepath.Separator))
		if len(parts) < 2 {
			return fmt.Errorf("componentdef: file %s is not under a provider directory", rel)
		}
		provider := parts[0]
		out[provider] = append(out[provider], rel)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for p := range out {
		sort.Strings(out[p])
	}
	return out, nil
}

// parseManifestControl reads one per-service file. The `name` may be omitted
// in the file and default to the base filename (sans .json) so the tree reads
// naturally; controls/capability/type are optional.
func parseManifestControl(data []byte, rel string) (ManifestControl, error) {
	var mc ManifestControl
	if err := json.Unmarshal(data, &mc); err != nil {
		return mc, fmt.Errorf("componentdef: parse %s: %w", rel, err)
	}
	if mc.Name == "" {
		mc.Name = strings.TrimSuffix(filepath.Base(rel), ".json")
	}
	if mc.Name == "" {
		return mc, fmt.Errorf("componentdef: %s has no name", rel)
	}
	return mc, nil
}
