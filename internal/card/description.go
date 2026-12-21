package card

// The description picture is shown in an empty chat with the bot, above the description.
// BotFather asks for 640×360.
const descWidth, descHeight = 640, 360

// RenderDescriptionPNG draws the bot description picture: the blood calendar
// in the center of the Ukrainian flag.
func RenderDescriptionPNG() ([]byte, error) {
	c := newCanvas(descWidth, descHeight, 1)

	c.rect(uaBlue, 0, 0, descWidth, descHeight/2)
	c.rect(uaYellow, 0, descHeight/2, descWidth, descHeight)

	// The calendar keeps the avatar proportions (380×400), 280 px high.
	const h = 280.0
	const w = h * 380 / 400
	x, y := (descWidth-w)/2, (descHeight-h)/2
	drawCalendar(c, x, y, x+w, y+h)
	return c.png()
}
