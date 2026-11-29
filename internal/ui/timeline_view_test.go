package ui

import (
	"testing"
	"time"

	"github.com/pengstem/neromancer/internal/domain"
)

func TestTimelineAddButtonStartsACard(t *testing.T) {
	app, cleanup := newAuditTestApp(t)
	defer cleanup()
	app.openTimeline()

	tt := newFastTester(app.RootView, 412, 892)
	settleAudit(tt)
	if err := tt.Click("加一张"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if len(app.TimelineCards) != 1 {
		t.Fatalf("cards = %d", len(app.TimelineCards))
	}
	if app.TimelineCards[0].Title != "写一句" {
		t.Fatalf("title = %q", app.TimelineCards[0].Title)
	}
	if !app.TimelinePostOpen || !tt.HasText("新的一条") {
		t.Fatalf("new card did not open, texts=%v", tt.Texts())
	}
}

func TestTimelineCardOpensTheSamePostAtThatMoment(t *testing.T) {
	app, cleanup := newAuditTestApp(t)
	defer cleanup()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	app.TimelineAxes = []domain.TimelineAxis{
		{ID: "axis_piano", Name: "学钢琴", CreatedAt: now, UpdatedAt: now},
	}
	app.TimelineCards = []domain.TimelineCard{
		{ID: "card_new", AxisID: "axis_piano", Title: "手终于顺了", EventName: "学钢琴", Place: "琴房", Body: "今天把音阶弹顺了。", CapturedAt: now, Seq: 2},
		{ID: "card_old", AxisID: "axis_piano", Title: "还在磕音阶", EventName: "学钢琴", Place: "琴房", Body: "昨天音阶还磕磕绊绊。", CapturedAt: now.Add(-8 * 24 * time.Hour), Seq: 1},
	}
	app.openTimeline()

	tt := newFastTester(app.RootView, 412, 892)
	settleAudit(tt)
	if !tt.HasText("学钢琴") || !tt.HasText("手终于顺了") {
		t.Fatalf("timeline missing axis or card, texts=%v", tt.Texts())
	}
	if err := tt.Click("手终于顺了"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if !tt.HasText("今天把音阶弹顺了。") || !tt.HasText("昨天音阶还磕磕绊绊。") {
		t.Fatalf("one axis should be one post, texts=%v", tt.Texts())
	}
	if !tt.HasText("琴房") {
		t.Fatalf("section title should keep the place, texts=%v", tt.Texts())
	}
}
