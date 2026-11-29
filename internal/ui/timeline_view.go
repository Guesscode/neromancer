package ui

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
	"github.com/pengstem/neromancer/internal/domain"
)

var timelineQuestions = []string{
	"我下一步可以怎么学",
	"我接下来的任务有哪些",
	"我前面的学习方法有什么问题",
}

func (a *App) timelineHasAxis(id string) bool {
	for _, axis := range a.TimelineAxes {
		if axis.ID == id {
			return true
		}
	}
	return false
}

func (a *App) currentTimelineAxis() (domain.TimelineAxis, bool) {
	for _, axis := range a.TimelineAxes {
		if axis.ID == a.TimelineAxisID {
			return axis, true
		}
	}
	return domain.TimelineAxis{}, false
}

func (a *App) openTimeline() {
	a.WorkbenchOpen = false
	a.closeOrbDials()
	a.TimelineOpen = true
	a.TimelinePostOpen = false
	a.TimelineDrawerOpen = false
	a.TimelinePortraitAsk = false
	if !a.timelineHasAxis(a.TimelineAxisID) && len(a.TimelineAxes) > 0 {
		a.TimelineAxisID = a.TimelineAxes[0].ID
	}
}

func (a *App) closeTimeline() {
	a.flushTitleDrafts()
	a.TimelineOpen = false
	a.TimelinePostOpen = false
	a.TimelineDrawerOpen = false
	a.TimelineSearchOpen = false
	a.TimelinePortraitAsk = false
}

func (a *App) openTimelinePost(cardID string) {
	a.TimelinePostOpen = true
	a.TimelineFocusCardID = cardID
	a.TimelinePostScroll.Y = 0
}

func (a *App) renderTimeline(c *ui.Context) {
	if !a.TimelineOpen {
		return
	}
	pal := a.Palette()
	top, _, bottom, _ := c.SafeArea()
	ui.Column(c).Key("timeline_page").Absolute().Fill().ZIndex(80).Background(pal.Canvas).Children(func() {
		if a.TimelinePostOpen {
			a.renderTimelinePost(c, pal, top, bottom)
			return
		}
		a.renderTimelineAxisPage(c, pal, top, bottom)
	})
	a.renderTimelineDrawer(c, pal)
}

func (a *App) renderTimelineAxisPage(c *ui.Context, pal SurfacePalette, top, bottom float32) {
	axis, ok := a.currentTimelineAxis()
	name := "时间线"
	if ok {
		name = axis.Name
	}
	ui.Column(c).Fill().Padding(top+12, 16, 0, 16).Gap(12).Children(func() {
		a.renderTimelineChrome(c, pal, name, false)
		ui.Scroll(c).Key("timeline_axis_scroll").Grow(1).FillWidth().MinHeight(0).TrackScroll(&a.TimelineScroll).Children(func() {
			cards := domain.CardsOnAxis(a.TimelineCards, a.TimelineAxisID)
			if len(cards) == 0 {
				ui.Text(c, "卡片还没放进来。").
					FontSize(FontBody).LineHeight(1.6).TextColor(pal.InkSecondary).Padding(24, 8)
				return
			}
			ui.Column(c).FillWidth().Padding(8, 0, 24, 0).Children(func() {
				for i, card := range cards {
					if i > 0 {
						gap := domain.CardGapDIP(cards[i-1].CapturedAt, card.CapturedAt)
						ui.Row(c).Key("tl_gap_" + card.ID).FillWidth().Height(gap).AlignItems(ui.Stretch).Children(func() {
							ui.Box(c).Grow(1)
							ui.Box(c).Width(2).Background(pal.Border)
							ui.Box(c).Grow(1)
						})
					}
					a.renderTimelineCard(c, pal, card, i)
				}
			})
		})
		ui.Row(c).FillWidth().Padding(8, 0, 12+bottom, 0).Gap(8).AlignItems(ui.Center).Children(func() {
			a.renderTimelineAddButton(c, pal)
			ui.Box(c).Grow(1)
			if GhostIconAction(c, "timeline_ask", IconBubble, "问一句", false).Clicked() {
				mygo.Haptics.Selection()
				a.TimelineDrawerOpen = true
			}
		})
	})
}

func (a *App) renderTimelineChrome(c *ui.Context, pal SurfacePalette, title string, post bool) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		if post {
			if GhostIconAction(c, "timeline_back", IconChevronLeft, "回到时间线", false).Clicked() {
				a.flushTitleDrafts()
				a.TimelinePostOpen = false
			}
		} else if a.TimelineSearchOpen {
			field := ui.TextInputBase(c.Key("timeline_search"), &a.TimelineSearch).
				Placeholder("轴的名字").
				PlaceholderColor(pal.InkMuted).
				TextColor(pal.Ink).
				FontSize(FontBody).
				Label("轴的名字").
				Search().
				Grow(1).MinWidth(0)
			if field.Submitted() {
				a.jumpTimelineSearch()
			}
		} else if GhostIconAction(c, "timeline_search_open", IconSearch, "找一根轴", false).Clicked() {
			a.TimelineSearchOpen = true
		}
		if !a.TimelineSearchOpen || post {
			ui.Text(c, title).FontSize(FontTitle).Bold().TextColor(pal.Ink).Grow(1).MinWidth(0).SingleLine()
		}
		if post && GhostIconAction(c, "timeline_add_post", IconPlus, "加一张", false).Clicked() {
			mygo.Haptics.Selection()
			a.addTimelineCard()
		}
		if GhostIconAction(c, "timeline_close", IconClose, "离开时间线", false).Clicked() {
			mygo.Haptics.Selection()
			a.closeTimeline()
		}
	})
}

func (a *App) renderTimelineAddButton(c *ui.Context, pal SurfacePalette) {
	add := ui.ButtonBase(c).Key("timeline_add").
		Padding(8, 12).Radius(RadiusControl).Gap(6).AlignItems(ui.Center).
		Background(pal.SoftPanel).Cursor(ui.CursorPointer).Label("加一张")
	mobile.Ink(add)
	add.OnClick(func() {
		mygo.Haptics.Selection()
		a.addTimelineCard()
	}).Children(func() {
		ui.Icon(c, IconPlus).Size(16, 16).TextColor(pal.Ink)
		ui.Text(c, "加一张").FontSize(FontMeta).Bold().TextColor(pal.Ink)
	})
}

func (a *App) addTimelineCard() {
	now := time.Now()
	if !a.timelineHasAxis(a.TimelineAxisID) {
		id := "axis_" + now.Format("20060102150405.000")
		a.TimelineAxes = append(a.TimelineAxes, domain.TimelineAxis{
			ID: id, Name: "新的一条", CreatedAt: now, UpdatedAt: now,
		})
		a.TimelineAxisID = id
	}
	seq := 1
	for _, card := range a.TimelineCards {
		if card.Seq >= seq {
			seq = card.Seq + 1
		}
	}
	axis, _ := a.currentTimelineAxis()
	card := domain.TimelineCard{
		ID:         "card_" + now.Format("20060102150405.000"),
		AxisID:     a.TimelineAxisID,
		Title:      "写一句",
		EventName:  axis.Name,
		CapturedAt: now,
		Seq:        seq,
	}
	a.TimelineCards = append(a.TimelineCards, card)
	a.openTimelinePost(card.ID)
}

func (a *App) jumpTimelineSearch() {
	if strings.TrimSpace(a.TimelineSearch) == "" {
		a.TimelineSearchOpen = false
		return
	}
	axis, ok := domain.FirstMatchingAxis(a.TimelineAxes, a.TimelineSearch)
	if !ok {
		a.setErrorBanner("没有对上的轴")
		return
	}
	a.TimelineAxisID = axis.ID
	a.TimelinePostOpen = false
	a.TimelineScroll.Y = 0
	a.TimelineSearchOpen = false
	a.TimelineSearch = ""
}

func (a *App) renderTimelineCard(c *ui.Context, pal SurfacePalette, card domain.TimelineCard, index int) {
	left := index%2 == 0
	ui.Row(c).Key("tl_row_" + card.ID).FillWidth().AlignItems(ui.Center).Children(func() {
		if left {
			a.renderTimelineCardFace(c, pal, card)
			ui.Box(c).Size(10, 10).Radius(5).Background(pal.Ink).Shrink(0).Margin(0, 6)
			ui.Box(c).Grow(1)
			return
		}
		ui.Box(c).Grow(1)
		ui.Box(c).Size(10, 10).Radius(5).Background(pal.Ink).Shrink(0).Margin(0, 6)
		a.renderTimelineCardFace(c, pal, card)
	})
}

func (a *App) renderTimelineCardFace(c *ui.Context, pal SurfacePalette, card domain.TimelineCard) {
	btn := ui.ButtonBase(c).Key("tl_card_"+card.ID).
		Width(168).Radius(RadiusCard).Clip().
		Background(pal.SoftPanel).Border(1, pal.Border.Alpha(0.7)).
		Cursor(ui.CursorPointer).Label(card.Title)
	mobile.Ink(btn)
	btn.OnClick(func() {
		mygo.Haptics.Selection()
		a.openTimelinePost(card.ID)
	}).Children(func() {
		src := a.loadCachedImage(card.ImagePath)
		if src != nil {
			ui.Image(c, src).FillWidth().Height(112).Fit(ui.Cover)
			ui.Text(c, card.Title).FontSize(FontBody).LineHeight(1.45).TextColor(pal.Ink).
				Padding(8, 10, 10, 10).MaxLines(3)
			return
		}
		ui.Text(c, card.Title).FontSize(FontHero).LineHeight(1.35).TextColor(pal.Ink).
			Padding(16, 12).MaxLines(4)
	})
}

func (a *App) renderTimelinePost(c *ui.Context, pal SurfacePalette, top, bottom float32) {
	a.maybeScrollToTimelineCard(c)
	axis, _ := a.currentTimelineAxis()
	title := axis.Name
	if title == "" {
		title = "这一篇"
	}
	cards := domain.CardsOnAxis(a.TimelineCards, a.TimelineAxisID)
	ui.Column(c).Fill().Padding(top+12, 16, bottom+12, 16).Gap(12).Children(func() {
		a.renderTimelineChrome(c, pal, title, true)
		ui.Scroll(c).Key("timeline_post_scroll").Grow(1).FillWidth().MinHeight(0).TrackScroll(&a.TimelinePostScroll).Children(func() {
			ui.Column(c).FillWidth().Gap(22).Padding(4, 0, 12, 0).Children(func() {
				for _, card := range cards {
					a.renderTimelineSection(c, pal, card)
				}
			})
		})
	})
}

func (a *App) maybeScrollToTimelineCard(c *ui.Context) {
	id := a.TimelineFocusCardID
	if id == "" {
		return
	}
	section := a.timelineSectionHandle(id).Bounds(c)
	viewport := a.TimelinePostScroll.Bounds(c)
	if section.H <= 0 || viewport.H <= 0 {
		return
	}
	y := a.TimelinePostScroll.Y + (section.Y - viewport.Y)
	if y < 0 {
		y = 0
	}
	a.TimelinePostScroll.ScrollTo(0, y, ui.Animation{Duration: 280 * time.Millisecond})
	a.TimelineFocusCardID = ""
}

func (a *App) timelineSectionHandle(id string) *ui.Handle {
	if a.TimelineSectionHandles == nil {
		a.TimelineSectionHandles = map[string]*ui.Handle{}
	}
	if a.TimelineSectionHandles[id] == nil {
		a.TimelineSectionHandles[id] = &ui.Handle{}
	}
	return a.TimelineSectionHandles[id]
}

func (a *App) renderTimelineSection(c *ui.Context, pal SurfacePalette, card domain.TimelineCard) {
	ui.Column(c).Key("tl_section_" + card.ID).Bind(a.timelineSectionHandle(card.ID)).FillWidth().Gap(8).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, card.SectionTitle()).FontSize(FontCardTitle).Bold().TextColor(pal.Ink).Grow(1).MinWidth(0)
			if GhostIconAction(c, "tl_jump_"+card.ID, IconShare, "看原始记录", false).Clicked() {
				a.openTimelineEvidence(card)
			}
		})
		field := ui.TextInputBase(c.Key("tl_title_"+card.ID), a.cardTitlePtr(card)).
			FontSize(FontBody).
			TextColor(pal.Ink).
			Placeholder("卡片上的那句").
			Label("卡片上的那句").
			FillWidth()
		_ = field
		if strings.TrimSpace(card.Body) != "" {
			ui.Text(c, card.Body).FontSize(FontBody).LineHeight(1.65).TextColor(pal.Ink)
		}
	})
}

func (a *App) cardTitlePtr(card domain.TimelineCard) *string {
	if a.TimelineTitlePtrs == nil {
		a.TimelineTitlePtrs = map[string]*string{}
	}
	if p := a.TimelineTitlePtrs[card.ID]; p != nil {
		return p
	}
	text := card.Title
	a.TimelineTitlePtrs[card.ID] = &text
	return a.TimelineTitlePtrs[card.ID]
}

func (a *App) flushTitleDrafts() {
	byID := make(map[string]int, len(a.TimelineCards))
	for i, card := range a.TimelineCards {
		byID[card.ID] = i
	}
	for id, text := range a.TimelineTitlePtrs {
		if text == nil {
			continue
		}
		i, ok := byID[id]
		if !ok || strings.TrimSpace(*text) == a.TimelineCards[i].Title {
			continue
		}
		a.TimelineCards[i].Title = strings.TrimSpace(*text)
	}
}

func (a *App) openTimelineEvidence(card domain.TimelineCard) {
	a.flushTitleDrafts()
	for _, ev := range a.AllEvidences {
		if ev.ID == card.EvidenceID {
			a.SelectNode(ev.NodeID)
			break
		}
	}
	a.FocusEvidenceID = card.EvidenceID
	a.EvidenceModalOpen = true
}

func (a *App) renderTimelineDrawer(c *ui.Context, pal SurfacePalette) {
	if !a.TimelineOpen {
		a.TimelineDrawerOpen = false
		return
	}
	sheetBg := pal.Card
	mobile.Sheet(c, &a.TimelineDrawerOpen, mobile.SheetOptions{
		Detents:    []float32{0.78, 0.5},
		Background: &sheetBg,
		Label:      "问一句",
	}, func() {
		ui.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Padding(14, 18, 16, 18).Gap(12).Children(func() {
			RenderSheetHeader(c, pal, SheetHeaderProps{
				Icon:     IconBubble,
				Title:    "问一句",
				CloseKey: "timeline_drawer_close",
				OnClose: func() {
					a.TimelineDrawerOpen = false
					a.TimelinePortraitAsk = false
				},
			})
			ui.Scroll(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(10).Children(func() {
					for i, question := range timelineQuestions {
						q := question
						btn := ui.ButtonBase(c).Key("tl_q_"+string(rune('a'+i))).
							FillWidth().Padding(10, 12).Radius(RadiusControl).
							Background(pal.SoftPanel).AlignItems(ui.Start).
							Cursor(ui.CursorPointer).Label(q)
						mobile.Ink(btn)
						btn.OnClick(func() {
							a.askTimeline(q)
						}).Children(func() {
							ui.Text(c, q).FontSize(FontBody).TextColor(pal.Ink)
						})
					}
					ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
						ui.TextInputBase(c.Key("timeline_chat_draft"), &a.TimelineChatDraft).
							Placeholder("或者自己问").
							Label("自己问").
							Grow(1).MinWidth(0)
						send := ui.ButtonBase(c).Key("timeline_chat_send").
							Padding(8, 12).Radius(RadiusControl).
							Background(pal.Ink).Cursor(ui.CursorPointer).Label("发送")
						mobile.Ink(send)
						send.OnClick(func() {
							a.askTimeline(a.TimelineChatDraft)
						}).Children(func() {
							ui.Text(c, "发送").FontSize(FontMeta).Bold().TextColor(pal.Card)
						})
					})
					if strings.TrimSpace(a.TimelineChatAnswer) != "" {
						ui.Text(c, a.TimelineChatAnswer).FontSize(FontBody).LineHeight(1.6).TextColor(pal.Ink)
					}
					ui.Box(c).FillWidth().Height(1).Background(pal.Border.Alpha(0.75))
					a.renderTimelinePortraitAsk(c, pal)
				})
			})
		})
	})
}

func (a *App) renderTimelinePortraitAsk(c *ui.Context, pal SurfacePalette) {
	ui.Text(c, "画像不会自己写。要写的话，用的是各条线上你的原话。").
		FontSize(FontMeta).LineHeight(1.5).TextColor(pal.InkSecondary)
	if strings.TrimSpace(a.TimelinePortrait) != "" && !a.TimelinePortraitAsk {
		ui.Text(c, a.TimelinePortrait).FontSize(FontBody).LineHeight(1.6).TextColor(pal.Ink)
	}
	if !a.TimelinePortraitAsk {
		btn := ui.ButtonBase(c).Key("timeline_portrait_open").
			Padding(8, 12).Radius(RadiusControl).
			Background(pal.SoftPanel).Cursor(ui.CursorPointer).Label("写一段画像")
		mobile.Ink(btn)
		btn.OnClick(func() {
			a.TimelinePortraitAsk = true
		}).Children(func() {
			ui.Text(c, "写一段画像").FontSize(FontBody).TextColor(pal.Ink)
		})
		return
	}
	ui.Text(c, "用各条时间线上你的原话，写一段画像？").FontSize(FontBody).TextColor(pal.Ink)
	ui.Row(c).Gap(8).Children(func() {
		allow := ui.ButtonBase(c).Key("timeline_portrait_allow").
			Padding(8, 12).Radius(RadiusControl).
			Background(pal.Ink).Cursor(ui.CursorPointer).Label("允许")
		mobile.Ink(allow)
		allow.OnClick(func() {
			a.TimelinePortraitAsk = false
			a.writeTimelinePortrait()
		}).Children(func() {
			ui.Text(c, "允许").FontSize(FontMeta).Bold().TextColor(pal.Card)
		})
		skip := ui.ButtonBase(c).Key("timeline_portrait_skip").
			Padding(8, 12).Radius(RadiusControl).
			Background(pal.SoftPanel).Cursor(ui.CursorPointer).Label("先不用")
		mobile.Ink(skip)
		skip.OnClick(func() {
			a.TimelinePortraitAsk = false
		}).Children(func() {
			ui.Text(c, "先不用").FontSize(FontMeta).TextColor(pal.Ink)
		})
	})
}

func (a *App) askTimeline(question string) {
	question = strings.TrimSpace(question)
	if question == "" {
		return
	}
	a.TimelineChatDraft = ""
	a.TimelineChatAnswer = "整理还没接上。"
}

func (a *App) writeTimelinePortrait() {
	a.TimelinePortrait = "画像还没接上。"
}
