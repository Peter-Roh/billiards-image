// Renders balls + optional trajectory arrows on top of an already-drawn table.
//
// Each ball record (from data.json):
//   { id, x, y, color, label, radius?, stroke? }
//
// Each arrow record:
//   { from: [x,y], to: [x,y], style?: "solid"|"dashed", color? }

#let draw-ball(
  x, y,
  color: "#ffffff",
  label: "",
  radius: 4.0,           // cm — oversized vs. real carom (~4.075cm radius) for readability
  stroke-color: "#000000",
  ox: 0, oy: 0,          // offset of drawing region (e.g. cushion)
) = {
  let cx = (ox + x) * 1cm
  let cy = (oy + y) * 1cm
  let r  = radius * 1cm

  // Subtle shadow
  place(top + left,
    dx: cx - r + 0.15cm,
    dy: cy - r + 0.15cm,
    circle(radius: r, fill: rgb(0, 0, 0, 60))
  )
  // Ball
  place(top + left,
    dx: cx - r,
    dy: cy - r,
    circle(radius: r, fill: rgb(color), stroke: 0.8cm + rgb(stroke-color))
  )
  // Highlight (gloss)
  place(top + left,
    dx: cx - r * 0.45,
    dy: cy - r * 0.65,
    circle(radius: r * 0.22, fill: rgb(255, 255, 255, 130))
  )
  // Label
  if label != "" {
    place(top + left,
      dx: cx - r,
      dy: cy - 0.35cm,
      box(width: r * 2, align(center, text(size: 0.7em, weight: "bold",
        fill: rgb("#111"), label)))
    )
  }
}

#let draw-balls(balls, ox: 0, oy: 0) = {
  for b in balls {
    draw-ball(
      b.x, b.y,
      color: b.at("color", default: "#ffffff"),
      label: b.at("label", default: ""),
      radius: b.at("radius", default: 4.0),
      stroke-color: b.at("stroke", default: "#000000"),
      ox: ox, oy: oy,
    )
  }
}

#let draw-arrows(arrows, ox: 0, oy: 0) = {
  for a in arrows {
    let from = a.from
    let to = a.to
    let color = a.at("color", default: "#ffeb3b")
    let style = a.at("style", default: "solid")
    let dash = if style == "dashed" { "dashed" } else { none }
    place(top + left,
      line(
        start: ((ox + from.at(0)) * 1cm, (oy + from.at(1)) * 1cm),
        end:   ((ox + to.at(0))   * 1cm, (oy + to.at(1))   * 1cm),
        stroke: (paint: rgb(color), thickness: 3pt, dash: dash),
      )
    )
    // arrowhead
    let dx = to.at(0) - from.at(0)
    let dy = to.at(1) - from.at(1)
    let len = calc.sqrt(dx * dx + dy * dy)
    if len > 0.01 {
      let ux = dx / len
      let uy = dy / len
      let head = 1.2 // cm
      let wing = 0.6
      let tipx = ox + to.at(0)
      let tipy = oy + to.at(1)
      let leftx = tipx - ux * head - uy * wing
      let lefty = tipy - uy * head + ux * wing
      let rightx = tipx - ux * head + uy * wing
      let righty = tipy - uy * head - ux * wing
      place(top + left,
        polygon(
          fill: rgb(color),
          (tipx * 1cm, tipy * 1cm),
          (leftx * 1cm, lefty * 1cm),
          (rightx * 1cm, righty * 1cm),
        )
      )
    }
  }
}
