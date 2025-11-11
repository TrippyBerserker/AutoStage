package analyzer

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"AutoStage/internal/config"
	"github.com/bmatcuk/doublestar/v4"
)

const maxReadPerFile = 512 * 1024 // 512 KB cap per file

type stackWeights struct {
	FilePatterns      int `json:"file_patterns"`
	Lockfiles         int `json:"lockfiles"`
	BuildTools        int `json:"build_tools"`
	PkgMgr            int `json:"pkg_mgr"`
	Keywords          int `json:"keywords"`
	FrameworkFlags    int `json:"framework_flags"`
	TypeScriptVariant int `json:"typescript_variant"`
}

type nodeTSVariant struct {
	TSSignals []string `json:"ts_signals"`
}

type stackSignature struct {
	Weights           stackWeights            `json:"weights"`
	FilePatterns      []string                `json:"file_patterns"`
	Lockfiles         []string                `json:"lockfiles"`
	BuildTools        []string                `json:"build_tools"`
	PkgMgr            []string                `json:"pkg_mgr"`
	Keywords          []string                `json:"keywords"`
	FrameworkFlags    map[string][]string     `json:"framework_flags"`
	TypeScriptVariant nodeTSVariant           `json:"typescript_variant"`
}

type analyzeResult struct {
	Name       string   `json:"name"`
	Score      int      `json:"score"`
	Percent    int      `json:"percent"`
	Variant    string   `json:"variant,omitempty"`
	Frameworks []string `json:"frameworks,omitempty"`
}

type metaScoring struct {
	NormalizeTo100 bool `json:"normalize_to_100"`
	MaxPerStack    int  `json:"max_per_stack"`
}

func getMetaScoring() metaScoring {
	m := metaScoring{NormalizeTo100: true, MaxPerStack: 200}
	if raw, ok := config.Signatures["_meta"]; ok {
		b, _ := json.Marshal(raw)
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func toStackSigs() (map[string]stackSignature, error) {
	out := map[string]stackSignature{}
	for k, v := range config.Signatures {
		if k == "_meta" {
			continue
		}
		b, _ := json.Marshal(v)
		var s stackSignature
		if err := json.Unmarshal(b, &s); err != nil {
			return nil, err
		}
		out[k] = s
	}
	return out, nil
}

func tryDownloadZipAnyBranch(repoURL string, branches []string) (string, error) {
	for _, br := range branches {
		path, err := tryDownloadZip(repoURL, br)
		if err == nil {
			return path, nil
		}
	}
	return "", errors.New("failed to download any branch")
}

func isTextLike(name string, head []byte) bool {
	ext := strings.ToLower(filepath.Ext(name))
	textExts := []string{".txt", ".md", ".py", ".js", ".jsx", ".ts", ".tsx", ".go", ".java", ".rs", ".php", ".json", ".yml", ".yaml", ".toml", ".ini", ".cfg", ".gradle", ".kts", ".xml"}
	for _, e := range textExts {
		if ext == e {
			return true
		}
	}
	m := mime.TypeByExtension(ext)
	if strings.HasPrefix(m, "text/") || strings.Contains(m, "json") || strings.Contains(m, "xml") {
		return true
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return false
	}
	return true
}

func matchAny(globs []string, path string) bool {
	for _, g := range globs {
		ok, _ := doublestar.PathMatch(g, path)
		if ok {
			return true
		}
	}
	return false
}

func AnalyzeRepoDynamic(repoURL string) ([]analyzeResult, error) {
	sigs, err := toStackSigs()
	if err != nil {
		return nil, err
	}
	meta := getMetaScoring()

	branches := []string{"main", "master", "develop"}
	zipPath, err := tryDownloadZipAnyBranch(repoURL, branches)
	if err != nil {
		return nil, err
	}
	defer os.Remove(zipPath)

	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	score := map[string]int{}
	frameworks := map[string]map[string]bool{}
	variant := map[string]string{}

	for name := range sigs {
		score[name] = 0
		frameworks[name] = map[string]bool{}
	}

	for _, f := range zr.File {
		pathInZip := f.Name

		for stack, sig := range sigs {
			if matchAny(sig.FilePatterns, pathInZip) {
				score[stack] += sig.Weights.FilePatterns
			}
			if matchAny(sig.Lockfiles, pathInZip) {
				score[stack] += sig.Weights.Lockfiles
			}
			if matchAny(sig.BuildTools, pathInZip) {
				score[stack] += sig.Weights.BuildTools
			}
			if stack == "node" && matchAny(sig.TypeScriptVariant.TSSignals, pathInZip) {
				score[stack] += sig.Weights.TypeScriptVariant
				variant[stack] = "typescript"
			}
			if score[stack] > meta.MaxPerStack {
				score[stack] = meta.MaxPerStack
			}
		}

		if f.UncompressedSize64 == 0 || f.UncompressedSize64 > 8*1024*1024 {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		limited := io.LimitReader(rc, maxReadPerFile)
		buf, _ := io.ReadAll(limited)
		rc.Close()

		if !isTextLike(pathInZip, buf[:min(len(buf), 256)]) {
			continue
		}
		content := string(buf)

		for stack, sig := range sigs {
			for _, kw := range sig.Keywords {
				if kw != "" && strings.Contains(content, kw) {
					score[stack] += sig.Weights.Keywords
				}
			}
			for fw, kws := range sig.FrameworkFlags {
				for _, kw := range kws {
					if kw != "" && strings.Contains(content, kw) {
						score[stack] += sig.Weights.FrameworkFlags
						frameworks[stack][fw] = true
						break
					}
				}
			}
			if stack == "node" && (strings.Contains(pathInZip, ".ts") || strings.Contains(pathInZip, ".tsx")) {
				score[stack] += sig.Weights.TypeScriptVariant
				variant[stack] = "typescript"
			}
			if score[stack] > meta.MaxPerStack {
				score[stack] = meta.MaxPerStack
			}
		}
	}

	results := []analyzeResult{}
	totalPositive := 0
	for _, sc := range score {
		if sc > 0 {
			totalPositive += sc
		}
	}

	for name, sc := range score {
		if sc == 0 {
			continue
		}
		fws := []string{}
		for fw := range frameworks[name] {
			fws = append(fws, fw)
		}
		sort.Strings(fws)

		results = append(results, analyzeResult{
			Name:       name,
			Score:      sc,
			Percent:    0,
			Variant:    variant[name],
			Frameworks: fws,
		})
	}

	if meta.NormalizeTo100 && len(results) > 0 && totalPositive > 0 {
		for i := range results {
			results[i].Percent = int(float64(results[i].Score) / float64(totalPositive) * 100.0)
			if results[i].Percent == 0 && results[i].Score > 0 {
				results[i].Percent = 1
			}
		}
	}

	sort.Slice(results, func(i, j int) bool { return results[i].Score > results[j].Score })

	return results, nil
}

func min(a, b int) int {
	if a < b { return a }
	return b
}
