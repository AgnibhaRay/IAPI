package sample

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/AgnibhaRay/IAPI/internal/domain"
)

type File struct {
	VersionTag    string         `yaml:"version_tag"`
	EffectiveFrom string         `yaml:"effective_from"`
	WeightYear    int            `yaml:"weight_year"`
	Notes         string         `yaml:"notes"`
	OfficialLead  map[string]int `yaml:"official_lead"`
	Sources       []FileSource   `yaml:"sources"`
	Routes        []FileRoute    `yaml:"routes"`
}

type FileSource struct {
	Code        string `yaml:"code"`
	DisplayName string `yaml:"display_name"`
	Class       string `yaml:"class"`
	AdapterKey  string `yaml:"adapter_key"`
}

type FileRoute struct {
	Origin     string `yaml:"origin"`
	Dest       string `yaml:"dest"`
	Market     string `yaml:"market"`
	DOW        []int  `yaml:"dow"`
	Passengers int64  `yaml:"passengers"`
	Direct     bool   `yaml:"direct"`
}

func Load(path string) (File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return File{}, err
	}
	var f File
	if err := yaml.Unmarshal(b, &f); err != nil {
		return File{}, err
	}
	if f.VersionTag == "" {
		return File{}, fmt.Errorf("sample: missing version_tag")
	}
	if f.OfficialLead[domain.MarketDomestic] == 0 {
		f.OfficialLead[domain.MarketDomestic] = 21
	}
	if f.OfficialLead[domain.MarketInternational] == 0 {
		f.OfficialLead[domain.MarketInternational] = 60
	}
	return f, nil
}

func ExpandCells(f File) (leadFor func(market string) int) {
	return func(market string) int {
		if v, ok := f.OfficialLead[market]; ok {
			return v
		}
		return 21
	}
}
