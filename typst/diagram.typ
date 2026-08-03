// Entry point. Reads data.json (written by the Go backend) and renders one
// page sized to the table. The PNG/PDF that comes out is what the GUI shows
// in the preview pane and what gets exported.

#import "table.typ": draw-table, table-origin
#import "balls.typ": draw-balls, draw-arrows

#let data = json("data.json")

#let table = data.table
#let cushion = table.at("cushion", default: 8)
#let total-w = table.width + cushion * 2
#let total-h = table.height + cushion * 2

#set page(
  width: total-w * 1cm,
  height: total-h * 1cm,
  margin: 0pt,
  fill: white,
)

#draw-table(
  width: table.width,
  height: table.height,
  cushion: cushion,
)

#let origin = table-origin(cushion: cushion)
#draw-arrows(data.at("arrows", default: ()), ox: origin.at(0), oy: origin.at(1))
#draw-balls(data.at("balls", default: ()), ox: origin.at(0), oy: origin.at(1))

#if data.at("title", default: "") != "" [
  #place(bottom + center, dy: -0.4cm,
    text(size: 10pt, weight: "bold", fill: rgb("#1a1a1a"), data.title))
]
