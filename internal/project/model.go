package project

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Ball struct {
	ID     string  `json:"id"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Color  string  `json:"color"`
	Label  string  `json:"label"`
	Radius float64 `json:"radius,omitempty"`
	Stroke string  `json:"stroke,omitempty"`
}

type Arrow struct {
	From  [2]float64 `json:"from"`
	To    [2]float64 `json:"to"`
	Color string     `json:"color,omitempty"`
	Style string     `json:"style,omitempty"`
}

type Table struct {
	Width   float64 `json:"width"`
	Height  float64 `json:"height"`
	Cushion float64 `json:"cushion"`
}

type Diagram struct {
	Title  string  `json:"title"`
	Table  Table   `json:"table"`
	Balls  []Ball  `json:"balls"`
	Arrows []Arrow `json:"arrows"`
}

func Default() Diagram {
	return Diagram{
		Title: "",
		Table: Table{Width: 254, Height: 127, Cushion: 8},
		Balls: []Ball{
			{ID: "white",  X: 63.5,  Y: 63.5, Color: "#ffffff", Label: "", Radius: 4.0, Stroke: "#000000"},
			{ID: "yellow", X: 127.0, Y: 63.5, Color: "#e0a800", Label: "", Radius: 4.0, Stroke: "#000000"},
			{ID: "red",    X: 190.5, Y: 63.5, Color: "#d83a3a", Label: "", Radius: 4.0, Stroke: "#000000"},
		},
		Arrows: []Arrow{},
	}
}
