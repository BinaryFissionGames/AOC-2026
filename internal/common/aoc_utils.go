package common

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type AOCSolutionID struct {
	Year int
	Day  int
	Part int
}

func (id AOCSolutionID) String() string {
	return fmt.Sprintf("(Year: %d / Day: %d / Part: %d)", id.Year, id.Day, id.Part)
}

type AOCSolutionIDSlice []AOCSolutionID

func (x AOCSolutionIDSlice) Len() int { return len(x) }

func (x AOCSolutionIDSlice) Less(i, j int) bool {
	if x[i].Year < x[j].Year {
		return true
	}

	if x[i].Year > x[j].Year {
		return false
	}

	if x[i].Day < x[j].Day {
		return true
	}

	if x[i].Day > x[j].Day {
		return false
	}

	if x[i].Part < x[j].Part {
		return true
	}

	if x[i].Part > x[j].Part {
		return false
	}

	return false
}

func (x AOCSolutionIDSlice) Swap(i, j int) { x[i], x[j] = x[j], x[i] }

type AOCSolutionFunc func([]byte) (string, error)

func NewSolutionID(year, day, part int) AOCSolutionID {
	return AOCSolutionID{
		Year: year,
		Day:  day,
		Part: part,
	}
}

// GetData gets the input data for the given day/year.
// It will cache the data after it is retrieved in a temporary directory.
// If cached data is found, it will always be used, regardless of the session it was retrieved for (assumes same user always)
func GetData(id AOCSolutionID, session string) ([]byte, error) {
	cacheFile := CacheFilePath(id.Year, id.Day)

	if _, err := os.Stat(cacheFile); err == nil {
		f, err := os.OpenFile(cacheFile, os.O_RDONLY, 0666)
		if err != nil {
			return nil, fmt.Errorf("failed to open cache file: %w", err)
		}
		defer f.Close()

		return io.ReadAll(f)
	}

	// Make request to get the data, it could not be found locally.
	aocUrl := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", id.Year, id.Day)

	req, err := http.NewRequest("GET", aocUrl, nil)
	if err != nil {
		return nil, err
	}

	req.AddCookie(&http.Cookie{
		Name:  "session",
		Value: session,
	})

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("request got bad status code: %d", resp.StatusCode)
	}

	input, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	err = os.MkdirAll(CacheFileDir(id.Year, id.Day), 0777)
	if err != nil {
		return nil, fmt.Errorf("failed to create dir for cache file: %w", err)
	}

	f, err := os.Create(cacheFile)
	if err != nil {
		return nil, fmt.Errorf("failed to create cache file: %w", err)
	}
	defer f.Close()

	_, err = f.Write(input)
	if err != nil {
		return nil, err
	}

	return input, nil
}

func CacheFileDir(year, day int) string {
	tmpDir := os.TempDir()
	yearStr := fmt.Sprintf("%d", year)
	dayStr := fmt.Sprintf("%d", day)
	return filepath.Join(tmpDir, "AOCcache", yearStr, dayStr)
}

func CacheFilePath(year, day int) string {
	return filepath.Join(CacheFileDir(year, day), "input.txt")
}

func ClearCacheForIDs(ids []AOCSolutionID) error {
	for _, id := range ids {
		dir := CacheFileDir(id.Year, id.Day)
		err := os.RemoveAll(dir)
		if err != nil {
			return err
		}
	}
	return nil
}
