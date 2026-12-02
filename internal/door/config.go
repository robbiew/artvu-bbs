package door

import (
	"encoding/json"
	"os"
)

type Config struct {
	BrowserTitle string `json:"browser_title"`
}

func LoadConfig(path string) (Config, error) {
	c := Config{BrowserTitle: "ArtVu Gallery v1.0"}
	if path == "" {
		return c, nil
	}
	b, e := os.ReadFile(path)
	if e != nil {
		return c, e
	}
	if e = json.Unmarshal(b, &c); e != nil {
		return c, e
	}
	return c, nil
}
