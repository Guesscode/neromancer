package domain

import (
	"strings"
	"time"
	"unicode"
)

// TimelineAxis is one thread shown on the timeline page.
// Naming and filling the thread belong to grouping, which this page does not do.
type TimelineAxis struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TimelineCard is one moment on an axis. Title is the spoken line. Body is the original words.
type TimelineCard struct {
	ID         string    `json:"id"`
	AxisID     string    `json:"axis_id"`
	EvidenceID string    `json:"evidence_id"`
	Title      string    `json:"title"`
	EventName  string    `json:"event_name"`
	Place      string    `json:"place,omitempty"`
	Body       string    `json:"body"`
	ImagePath  string    `json:"image_path,omitempty"`
	CapturedAt time.Time `json:"captured_at"`
	Seq        int       `json:"seq"`
}

// CardGapDIP is the vertical gap between two moments.
// Under 7 days is 16, 7 is 48, 14 is 96, 30 is 128, and it stops growing after that.
func CardGapDIP(newer, older time.Time) float32 {
	d := newer.Sub(older)
	if d < 0 {
		d = -d
	}
	switch {
	case d >= 30*24*time.Hour:
		return 128
	case d >= 14*24*time.Hour:
		return 96
	case d >= 7*24*time.Hour:
		return 48
	default:
		return 16
	}
}

// SectionTitle is the long-post heading: time and place, or time and the event name when place is empty.
func (c TimelineCard) SectionTitle() string {
	when := c.CapturedAt.Format("1月2日 15:04")
	if place := strings.TrimSpace(c.Place); place != "" {
		return when + " · " + place
	}
	if event := strings.TrimSpace(c.EventName); event != "" {
		return when + " · " + event
	}
	return when
}

// FirstMatchingAxis returns the first axis whose name fuzzy-matches query.
func FirstMatchingAxis(axes []TimelineAxis, query string) (TimelineAxis, bool) {
	q := compactAxisName(query)
	if q == "" {
		return TimelineAxis{}, false
	}
	for _, axis := range axes {
		name := compactAxisName(axis.Name)
		if name == "" {
			continue
		}
		if strings.Contains(name, q) || runeSubsequence(name, q) {
			return axis, true
		}
	}
	return TimelineAxis{}, false
}

func compactAxisName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if unicode.IsSpace(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func runeSubsequence(name, query string) bool {
	i := 0
	nr := []rune(name)
	for _, r := range query {
		for i < len(nr) && nr[i] != r {
			i++
		}
		if i >= len(nr) {
			return false
		}
		i++
	}
	return true
}

// CardsOnAxis returns one axis's cards, newest first.
func CardsOnAxis(cards []TimelineCard, axisID string) []TimelineCard {
	var out []TimelineCard
	for _, card := range cards {
		if card.AxisID == axisID {
			out = append(out, card)
		}
	}
	for i := 1; i < len(out); i++ {
		j := i
		for j > 0 && cardNewer(out[j], out[j-1]) {
			out[j], out[j-1] = out[j-1], out[j]
			j--
		}
	}
	return out
}

func cardNewer(a, b TimelineCard) bool {
	if !a.CapturedAt.Equal(b.CapturedAt) {
		return a.CapturedAt.After(b.CapturedAt)
	}
	if a.Seq != b.Seq {
		return a.Seq > b.Seq
	}
	return a.ID > b.ID
}
