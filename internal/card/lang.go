package card

import (
	"fmt"

	"github.com/fre5h/day-of-war-telegram-bot/internal/util"
)

// Lang holds the texts of the images in one language.
type Lang struct {
	DayNumber func(n int) string // the big day number: "1763-й", "1763rd"
	Day       string             // the word after it

	Days     func(n int) string           // a number of days: "1763 дні"
	Duration func(d util.Duration) string // "4 роки, 9 місяців, 29 днів"

	SinceInvasion string             // "від початку повномасштабного вторгнення"
	InWar         string             // "в російсько-українській війні"
	CrimeaDay     func(n int) string // "4689-й день від вторгнення у Крим"

	// Timeline titles.
	WW1, WW2, Afghanistan, Invasion, War string
	// Two-line labels under timeline points.
	CrimeaLabel, InvasionLabel, AfghanistanLabel [2]string
}

// Ukrainian is the language of /day and /infographics.
var Ukrainian = &Lang{
	DayNumber: func(n int) string { return fmt.Sprintf("%d-й", n) },
	Day:       "день",
	Days:      util.Days,
	Duration:  util.Duration.String,

	SinceInvasion: "від початку повномасштабного вторгнення",
	InWar:         "в російсько-українській війні",
	CrimeaDay:     func(n int) string { return fmt.Sprintf("%d-й день від вторгнення у Крим", n) },

	WW1:         "Перша світова війна",
	WW2:         "Друга світова війна",
	Afghanistan: "Радянсько-афганська війна",
	Invasion:    "Повномасштабне вторгнення",
	War:         "Російсько-українська війна",

	CrimeaLabel:      [2]string{"вторгнення", "у Крим"},
	InvasionLabel:    [2]string{"повномасштабне", "вторгнення"},
	AfghanistanLabel: [2]string{"вторгнення радянських", "військ в Афганістан"},
}

// English is the language of /day_en and /infographics_en.
var English = &Lang{
	DayNumber: util.OrdinalEnglish,
	Day:       "day",
	Days:      util.DaysEnglish,
	Duration:  util.Duration.English,

	SinceInvasion: "since the start of the full-scale invasion",
	InWar:         "in the Russo-Ukrainian war",
	CrimeaDay:     func(n int) string { return util.OrdinalEnglish(n) + " day since the invasion of Crimea" },

	WW1:         "World War I",
	WW2:         "World War II",
	Afghanistan: "Soviet–Afghan War",
	Invasion:    "Full-scale invasion",
	War:         "Russo-Ukrainian War",

	CrimeaLabel:      [2]string{"invasion", "of Crimea"},
	InvasionLabel:    [2]string{"full-scale", "invasion"},
	AfghanistanLabel: [2]string{"Soviet invasion", "of Afghanistan"},
}
