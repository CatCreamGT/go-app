package native

import (
	"encoding/json"
	"fmt"
	"math"
	"rolive/internal/native/icons"
	"rolive/internal/native/kit"
	"strings"
	"time"

	"rolive/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type price struct{ IDR, USD, PayPal string }

type planData struct {
	Prices   map[string]price
	Contacts struct{ PayPal, Discord string }
}

type planForm struct {
	data          planData
	qris          *ui.Bitmap
	refund, terms *ui.Signal[bool]
	code          *ui.Signal[string]
	redeeming     *ui.Signal[bool]
	showQR        *ui.Signal[bool]
	open, voucher *ui.Signal[bool]
	qrPlan        *ui.Signal[string]
}

func newPlanForm(raw, qris []byte) planForm {
	form := planForm{refund: ui.NewSignal(false), terms: ui.NewSignal(false), code: ui.NewSignal(""),
		redeeming: ui.NewSignal(false), open: ui.NewSignal(false), voucher: ui.NewSignal(false), showQR: ui.NewSignal(false), qrPlan: ui.NewSignal("")}
	_ = json.Unmarshal(raw, &form.data)
	if bitmap, err := ui.DecodeBitmap(qris); err == nil {
		form.qris = bitmap
	}
	return form
}

func (d *dashboard) daysLeft() int { return daysUntil(d.state.Get().License.ExpiresAt) }

// daysUntil: sisa hari sampai waktu dalam milidetik, minimal 0.
func daysUntil(ms int64) int {
	return max(0, int(math.Ceil(time.Until(time.UnixMilli(ms)).Hours()/24)))
}

func (d *dashboard) redeem() {
	code := strings.ToUpper(strings.TrimSpace(d.plan.code.Peek()))
	if code == "" || d.plan.redeeming.Peek() || !d.signedIn() {
		return
	}
	d.plan.redeeming.Set(true)
	d.async(func() error {
		err := d.client.Post("/api/license/redeem", map[string]string{"code": code})
		if err == nil {
			d.load()
		}
		return err
	}, func(err error) {
		d.plan.redeeming.Set(false)
		if err != nil {
			d.fail(err.Error())
			return
		}
		d.plan.code.Set("")
		d.toast("", locales.Success(), locales.SubscriptionActive())
	})
}

func (d *dashboard) redeemForm() {
	ui.Row().Style(s.Gap(8)).Children(func() {
		field(d.plan.code, "RL-XXXXXXXXXXXX").OnSubmit(d.redeem).Style(s.Grow(1))
		ui.PrimaryButton(locales.Activate()).OnClick(d.redeem).Disabled(d.plan.redeeming.Get())
	})
	ui.Text(locales.CarryOver()).Style(s.FontSize(12), kit.Muted())
}

// myPlan is the status of the subscription.
func (d *dashboard) myPlan() {
	d.gamePage(func() {
		ui.Column().Style(kit.Card, s.Width(520), s.MaxWidth(s.Fill), s.Shrink(0), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			ui.Dynamic(func() {
				license := d.state.Get().License
				if !license.Active {
					ui.Text(locales.FreePlan())
				} else {
					name := locales.Monthly()
					if license.Plan == "yearly" {
						name = locales.Yearly()
					}
					ui.Text(name + " · " + locales.ActiveUntil(time.UnixMilli(license.ExpiresAt).Format("02/01/2006")))
					ui.Text(locales.DaysLeft(fmt.Sprint(d.daysLeft()))).Style(s.FontSize(24), s.FontWeight(s.Bold))
					if d.expiring() {
						ui.Text(locales.AlmostOver()).Style(s.FontSize(13), s.TextColor(s.Hex("#f59e0b")))
					}
				}
				ui.PrimaryButton(locales.SeePlans()).OnClick(d.subscribe)
				d.redeemForm()
			})
		})
	})
}

func (d *dashboard) planCard(id, name, tagline, unit, oldIDR, oldUSD string, best bool) {
	cost := d.plan.data.Prices[id]
	english := d.voiceLang() == "en"
	amount, old := cost.IDR, oldIDR
	if english {
		amount, old = cost.USD, oldUSD
	}
	accent := kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.AccentBG), s.TextColor(p.Accent)) })
	ui.Column().Style(s.Width(300), s.Grow(1), s.Padding(20), s.Gap(6), s.Radius(14), s.BorderWidth(1), s.Align(s.Center),
		kit.Paint(func(p kit.Palette) s.Attr {
			if best {
				return s.Of(s.Background(p.Panel), s.BorderColor(p.Accent), s.BorderWidth(2))
			}
			return s.BorderColor(p.Line)
		})).Children(func() {
		icon := "star"
		if best {
			icon = "crown"
		}
		ui.Row().Style(s.Width(40), s.Height(40), s.Radius(10), s.FontSize(20), s.Align(s.Center), s.Justify(s.Center), accent).Children(func() {
			d.icons.Sized(icon, 20, icons.Accent)
		})
		ui.Text(name).Style(s.FontWeight(s.Bold))
		ui.Text(tagline).Style(s.FontSize(12), kit.Muted())
		ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Margin(8, 0)).Children(func() {
			if old != "" {
				ui.Text(old).Style(s.FontSize(12), s.Strikethrough(true), kit.Muted())
			}
			ui.Text(amount).Style(s.FontSize(26), s.FontWeight(s.Bold))
			ui.Text(unit).Style(s.FontSize(12), kit.Muted())
		})
		ui.Column().Style(s.Gap(6), s.Align(s.Stretch), s.FontSize(13), s.Width(s.Fill)).Children(func() {
			ui.Text(locales.AllGames()).Style(s.Padding(6, 8), s.Radius(8), s.FontWeight(s.Bold), accent)
			for _, feature := range []string{locales.NewIncluded(), locales.NoRenewal(), locales.DaysCarry()} {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					d.icons.Sized("check", 14, icons.Accent)
					ui.Text(feature)
				})
			}
		})
		ui.Text(locales.PayHow()).Style(s.FontSize(12), s.Margin(16, 0, 4, 0), kit.Muted())
		blocked := !d.plan.refund.Get() || !d.plan.terms.Get()
		ui.Column().Style(s.Gap(8), s.Align(s.Stretch), s.Width(s.Fill)).Children(func() {
			if d.plan.qris != nil && !english {
				kit.Button("QRIS "+cost.IDR, false, func() {
					d.plan.qrPlan.Set(name + " · " + cost.IDR)
					d.plan.showQR.Set(true)
				}).Disabled(blocked)
			}
			ui.Row().Style(s.Gap(8)).Children(func() {
				kit.Button("PayPal "+cost.USD, true, func() {
					d.external(d.plan.data.Contacts.PayPal + "/" + cost.PayPal)
				}).Style(s.Grow(1)).Disabled(blocked)
				kit.Button("Discord", false, func() { d.external(d.plan.data.Contacts.Discord) }).Style(s.Grow(1)).Disabled(blocked)
			})
		})
	})
}

// plansDialog is the floating window that sells the subscription.
func (d *dashboard) plansDialog() {
	ui.DialogBase(d.plan.open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.75)))
		panel.Style(s.Width(672), s.MaxWidth(s.Fill), s.MaxHeight(s.Fill), s.Radius(16), s.BorderWidth(1), s.Align(s.Stretch),
			kit.Paint(func(p kit.Palette) s.Attr {
				return s.Of(s.Background(p.Card), s.BorderColor(p.Line), s.TextColor(p.Text))
			}))
		dialogPlace(backdrop, panel)
		ui.ScrollView().Style(s.Shrink(1), s.Padding(24), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			ui.Row().Style(s.Justify(s.Center), s.Shrink(0)).Children(func() {
				d.badge("spark", 48, kit.Paint(func(p kit.Palette) s.Attr { return s.Of(s.Background(p.AccentBG), s.TextColor(p.Accent)) }))
			})
			ui.Column().Style(s.Align(s.Center), s.Gap(4), s.Shrink(0), s.Margin(0, 0, 12, 0)).Children(func() {
				ui.Text(locales.ActivateTitle()).Style(s.FontSize(21), s.FontWeight(s.Bold))
				ui.Text(locales.ActivateText()).Style(kit.Muted())
			})
			ui.Dynamic(func() {
				ui.Column().Style(s.Gap(12), s.Align(s.Stretch)).Children(func() {
					ui.Row().Style(s.Gap(12), s.Wrap(true), s.Align(s.Stretch)).Children(func() {
						d.planCard("yearly", locales.Yearly(), locales.BestValue(), locales.PerYear(), "Rp600.000", "US$48", true)
						d.planCard("monthly", locales.Monthly(), locales.Flexible(), locales.PerMonth(), "", "", false)
					})
					boxed := kit.Paint(func(p kit.Palette) s.Attr { return s.BorderColor(p.Line) })
					ui.Checkbox(d.plan.refund, locales.AgreeRefund()).Style(s.Padding(16), s.Radius(12), s.BorderWidth(1), boxed)
					ui.Checkbox(d.plan.terms, locales.AgreeTerms()).Style(s.Padding(16), s.Radius(12), s.BorderWidth(1), boxed)
					if !d.plan.refund.Get() || !d.plan.terms.Get() {
						ui.Row().Style(s.Justify(s.Center)).Children(func() {
							ui.Text(locales.AgreeFirst()).Style(s.FontSize(13), s.TextColor(s.Hex("#f59e0b")))
						})
					}
					ui.Row().Style(s.Justify(s.Center)).Children(func() {
						ui.Button(locales.HaveVoucher()).OnClick(func() { d.plan.voucher.Set(!d.plan.voucher.Peek()) }).Style(kit.Ghost)
					})
					if d.plan.voucher.Get() {
						d.redeemForm()
					}
				})
			})
		})
		x := d.glyphButton("close", 16).Label(locales.Close()).OnClick(func() { d.plan.open.Set(false) })
		x.Style(kit.Ghost, s.Position(s.Absolute), s.Top(closeTop), s.Right(14), s.Padding(0, 6), s.FontSize(24))
	})
}

func (d *dashboard) qrDialog() {
	ui.Dialog(d.plan.showQR, func(panel ui.Element) {
		panel.Style(s.Width(360), s.Padding(20), s.Gap(10), s.Radius(14), s.Align(s.Stretch),
			kit.Paint(func(p kit.Palette) s.Attr {
				return s.Of(s.Background(p.Card), s.BorderColor(p.Line), s.TextColor(p.Text))
			}))
		ui.Dynamic(func() { ui.Text(d.plan.qrPlan.Get()).Style(s.FontWeight(s.Bold)) })
		ui.Image(d.plan.qris).Fit(ui.Contain).Style(s.Width(320), s.MaxWidth(s.Fill), s.Height(360), s.Background(kit.White), s.Radius(12))
		ui.Text(locales.ScanHint()).Style(s.FontSize(12), kit.Muted())
		ui.PrimaryButton("Discord").OnClick(func() { d.external(d.plan.data.Contacts.Discord) })
		ui.Button(locales.Close()).OnClick(func() { d.plan.showQR.Set(false) })
	})
}
