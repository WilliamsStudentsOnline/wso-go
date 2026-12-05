package wms

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

const (
	userAgent       = "Mozilla/5.0 (compatible; WSO-Backend/1.0; +https://github.com/WilliamsStudentsOnline/wso-go)"
	maxFeedBytes    = 10 << 20
	outputFileMode  = 0644
	maxErrBodyBytes = 512
)

func Fetch(client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(res.Body, maxErrBodyBytes))
		return nil, fmt.Errorf("unexpected status %d: %s", res.StatusCode, snippet)
	}
	return io.ReadAll(io.LimitReader(res.Body, maxFeedBytes))
}

func AtomicWrite(dest string, b []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(dest), "."+filepath.Base(dest)+".tmp.*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(outputFileMode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dest)
}

func AtomicSymlink(target, link string) error {
	tmp := fmt.Sprintf("%s.tmp.%d", link, os.Getpid())
	_ = os.Remove(tmp)
	if err := os.Symlink(target, tmp); err != nil {
		return err
	}
	return os.Rename(tmp, link)
}
