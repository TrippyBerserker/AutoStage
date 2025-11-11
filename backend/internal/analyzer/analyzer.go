package analyzer

import (
	"archive/zip"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func tryDownloadZip(repoURL string, branch string) (string, error) {
	zipURL := repoURL + "/archive/refs/heads/" + branch + ".zip"

	resp, err := http.Get(zipURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", errors.New("zip not found on branch " + branch)
	}

	tmpZip := branch + ".zip"
	out, err := os.Create(tmpZip)
	if err != nil {
		return "", err
	}
	defer out.Close()
	io.Copy(out, resp.Body)

	return tmpZip, nil
}

// -----------------------------------

func DetectStack(repoURL string) (string, error) {

	// 1) try main
	zipPath, err := tryDownloadZip(repoURL, "main")
	if err != nil {
		// 2) fallback master
		zipPath, err = tryDownloadZip(repoURL, "master")
		if err != nil {
			return "", errors.New("repo not accessible on main or master")
		}
	}
	defer os.Remove(zipPath)

	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", err
	}
	defer r.Close()

	for _, f := range r.File {
		name := filepath.Base(f.Name)

		switch name {
		case "package.json":
			return "node", nil
		case "requirements.txt", "pyproject.toml":
			return "python", nil
		case "go.mod":
			return "go", nil
		case "pom.xml", "build.gradle":
			return "java", nil
		}
	}

	return "unknown", nil
}