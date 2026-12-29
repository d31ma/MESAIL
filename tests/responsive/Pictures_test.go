//go:build responsive

package responsive

import (
	"os"
	"testing"
)

const picturesFolderVariable = "MESAIL_PICTURES"

func TestPictures(t *testing.T) {
	folder := os.Getenv(picturesFolderVariable)
	if folder == "" {
		t.Skip(picturesFolderVariable + " is not set")
	}
	requireSuite(t)
	clock := NewPictureClock()
	album := PictureAlbum{Folder: folder, Clock: clock, Site: pictureSite(t, PictureData{Clock: clock})}
	for _, size := range []viewport{{390, 844}, {1280, 800}} {
		album.Take(t, size)
	}
}

func pictureSite(t *testing.T, data PictureData) *Site {
	t.Helper()
	if shared.site.Profile.Name != webAppName {
		return shared.site
	}
	profile := data.Profile()
	site, err := StartSite(distFolder(profile), profile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(site.Close)
	return site
}
