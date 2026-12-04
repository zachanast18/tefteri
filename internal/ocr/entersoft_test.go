package ocr

import (
	"testing"
	"time"
)

func TestEntersoftReceipt(t *testing.T) {
	page := `<html><head><title>Viewer</title></head><body>
<style>ignore me</style><strong>LIDL</strong><p>Address</p><p>Α.Φ.Μ: 093683423</p>
<p>Ημ/νία έκδοσης: 01-12-2026</p>
<p>ΣΤΟΙΧΕΙΑ ΠΕΛΑΤΗ</p><p>Επωνυμία:</p><p>ΠΕΛΑΤΗΣ ΛΙΑΝΙΚΗΣ</p>
<p>Τρόπος πληρωμής:</p><p>POS / e-POS</p>
<table><tr><td>Item</td><td>2,29</td></tr></table>
<span>ΤΕΛΙΚΗ ΑΞΙΑ</span><strong>101,42EUR</strong>
<span>Φ.Π.Α</span><strong>12,09EUR</strong></body></html>`
	got := parseEntersoft(page, time.UTC)
	if got.Merchant != "LIDL" || got.AmountCents != 10142 || got.Date != "2026-12-01" || got.PaymentHint != "card" {
		t.Fatalf("unexpected issuer receipt: %+v", got)
	}
	if got := parseEntersoft("<html><body>Loading...</body></html>", time.UTC); got.AmountCents != 0 || got.Merchant != "" {
		t.Fatalf("accepted placeholder page: %+v", got)
	}
}
