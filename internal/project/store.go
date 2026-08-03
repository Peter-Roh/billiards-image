package project

import (
	"encoding/json"
	"os"
)

func Save(path string, d Diagram) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(d)
}

func Load(path string) (Diagram, error) {
	f, err := os.Open(path)
	if err != nil {
		return Diagram{}, err
	}
	defer f.Close()
	var d Diagram
	if err := json.NewDecoder(f).Decode(&d); err != nil {
		return Diagram{}, err
	}
	if d.Balls == nil {
		d.Balls = []Ball{}
	}
	if d.Arrows == nil {
		d.Arrows = []Arrow{}
	}
	return d, nil
}
