// Draws a workbook-style billiards table: white background, black thin frame
// with mitered corners, dashed grid aligned to diamond positions, and small
// filled diamond markers on the rails.
//
// Coordinate system: top-left origin, +x right, +y down — same as the GUI
// canvas, so coordinates from the GUI translate 1:1.

#let FRAME       = rgb("#000000")
#let DIAMOND     = rgb("#000000")
#let GRID_MAJOR  = rgb("#1f1f1f")  // at diamond positions
#let GRID_MINOR  = rgb("#2a2a2a")  // half-step between diamonds

#let draw-table(
  width: 254,           // playing surface width in cm
  height: 127,          // playing surface height in cm
  cushion: 8,           // cushion (rail) thickness in cm
) = {
  let total-w = width + cushion * 2
  let total-h = height + cushion * 2

  // Outer frame (white bg, black border) — inset by half the stroke so the
  // entire stroke remains inside the page boundary (otherwise typst clips the
  // outer half and the border looks half as thick as expected).
  let outer-w = 1.2cm
  place(top + left, dx: outer-w / 2, dy: outer-w / 2,
    rect(
      width: total-w * 1cm - outer-w,
      height: total-h * 1cm - outer-w,
      fill: white,
      stroke: outer-w + FRAME,
    )
  )

  // Inner playing-surface border
  place(top + left, dx: cushion * 1cm, dy: cushion * 1cm,
    rect(
      width: width * 1cm,
      height: height * 1cm,
      fill: white,
      stroke: 0.8cm + FRAME,
    )
  )

  // Mitered corner lines (outer corner → inner corner)
  let chamfer = 0.8cm + FRAME
  place(top + left,
    line(start: (0pt, 0pt),
         end: (cushion * 1cm, cushion * 1cm), stroke: chamfer))
  place(top + left,
    line(start: (total-w * 1cm, 0pt),
         end: ((total-w - cushion) * 1cm, cushion * 1cm), stroke: chamfer))
  place(top + left,
    line(start: (0pt, total-h * 1cm),
         end: (cushion * 1cm, (total-h - cushion) * 1cm), stroke: chamfer))
  place(top + left,
    line(start: (total-w * 1cm, total-h * 1cm),
         end: ((total-w - cushion) * 1cm, (total-h - cushion) * 1cm), stroke: chamfer))

  // Dashed grid: minor (half-step) lines drawn first so major lines render on top.
  let minor-stroke = (
    paint: GRID_MINOR,
    thickness: 0.18cm,
    dash: (array: (0.25cm, 0.22cm), phase: 0pt),
  )
  let major-stroke = (
    paint: GRID_MAJOR,
    thickness: 0.38cm,
    dash: (array: (0.85cm, 0.7cm), phase: 0pt),
  )
  // Vertical minors: at width/16 * (2i+1) for i in 0..7
  for i in range(0, 8) {
    let x = cushion + (width / 16) * (2 * i + 1)
    place(top + left,
      line(start: (x * 1cm, cushion * 1cm),
           end:   (x * 1cm, (cushion + height) * 1cm), stroke: minor-stroke))
  }
  // Horizontal minors: at height/8 * (2i+1) for i in 0..3
  for i in range(0, 4) {
    let y = cushion + (height / 8) * (2 * i + 1)
    place(top + left,
      line(start: (cushion * 1cm,          y * 1cm),
           end:   ((cushion + width) * 1cm, y * 1cm), stroke: minor-stroke))
  }
  // Vertical majors: at diamond x-positions
  for i in range(1, 8) {
    let x = cushion + (width / 8) * i
    place(top + left,
      line(start: (x * 1cm, cushion * 1cm),
           end:   (x * 1cm, (cushion + height) * 1cm), stroke: major-stroke))
  }
  // Horizontal majors
  for i in range(1, 4) {
    let y = cushion + (height / 4) * i
    place(top + left,
      line(start: (cushion * 1cm,          y * 1cm),
           end:   ((cushion + width) * 1cm, y * 1cm), stroke: major-stroke))
  }

  // Diamond markers (small filled circles centered on the rail midline)
  let r = 0.8
  for i in range(1, 8) {
    let x = cushion + (width / 8) * i
    place(top + left, dx: (x - r) * 1cm, dy: (cushion / 2 - r) * 1cm,
      circle(radius: r * 1cm, fill: DIAMOND))
    place(top + left, dx: (x - r) * 1cm, dy: (cushion + height + cushion / 2 - r) * 1cm,
      circle(radius: r * 1cm, fill: DIAMOND))
  }
  for i in range(1, 4) {
    let y = cushion + (height / 4) * i
    place(top + left, dx: (cushion / 2 - r) * 1cm, dy: (y - r) * 1cm,
      circle(radius: r * 1cm, fill: DIAMOND))
    place(top + left, dx: (cushion + width + cushion / 2 - r) * 1cm, dy: (y - r) * 1cm,
      circle(radius: r * 1cm, fill: DIAMOND))
  }
}

#let table-origin(cushion: 8) = (cushion, cushion)
