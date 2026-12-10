package web

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
)

// assetVersions maps each static file's name to a short hash of its content. Pages link the
// files with it, so a new build's stylesheet and scripts have new URLs and never come from a
// browser's or the service worker's copy of the old ones.
var assetVersions = func() map[string]string {
	versions := map[string]string{}
	err := fs.WalkDir(staticFiles, "static", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := staticFiles.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		versions[path[len("static/"):]] = hex.EncodeToString(sum[:6])
		return nil
	})
	if err != nil {
		panic(err) // the embedded directory is part of the build
	}
	return versions
}()

// asset is the URL of the static file name, with its content's hash.
func asset(name string) (string, error) {
	v, ok := assetVersions[name]
	if !ok {
		return "", fmt.Errorf("no static file %q in internal/web/static", name)
	}
	return "/static/" + name + "?v=" + v, nil
}
