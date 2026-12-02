package ocr

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestQRSurvivesOCRFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	link := "https://www1.aade.gr/tameiakes/myweb/q1.php?SIG=GRT99000204000003870EA2C079E722C361C6297D10F02955221123103718.35"
	got, _, err := NewScanner("missing-tesseract", "ell+eng", time.Second, 1).ScanReceipt(ctx, nil, link, time.UTC)
	if err != nil || got.AmountCents != 1835 || got.Date != "2022-11-23" || got.CheckAmount || !got.CheckMerchant {
		t.Fatalf("QR fields lost on OCR failure: %+v %v", got, err)
	}
}

func TestQRRejectsUntrustedDestination(t *testing.T) {
	for _, link := range []string{
		"https://localhost/receipt", "https://127.0.0.1/",
		"https://www1.aade.gr:443/tameiakes/myweb/q1.php",
		"https://epsilondigital30.epsilonnet.gr.evil.test/fd/test",
	} {
		if got := lookupQR(context.Background(), link, time.UTC); got.AmountCents != 0 || got.Merchant != "" {
			t.Fatalf("unexpected lookup result for %s: %+v", link, got)
		}
	}
}

func TestAADEMerchant(t *testing.T) {
	got := mergeAADEMerchant(ParsedReceipt{}, "<table><tr><td>Επωνυμία</td><td>ΣΚΛΑΒΕΝΙΤΗΣ &amp; ΣΙΑ</td></tr></table>")
	if got.Merchant != "ΣΚΛΑΒΕΝΙΤΗΣ & ΣΙΑ" {
		t.Fatal(got)
	}
	gotTH := mergeAADEMerchant(ParsedReceipt{}, "<table><tr><th>Επωνυμία:</th><td>ΜΑΣΟΥΤΗΣ Α.Ε.</td></tr></table>")
	if gotTH.Merchant != "ΜΑΣΟΥΤΗΣ Α.Ε." {
		t.Fatal(gotTH)
	}
	if got := ParseReceipt("ΕΛΛΗΝΙΚΕΣ ΥΠΕΕΡΓΩΡΕΣ\nΣΚΛΑΒΕΝΙΤΗΣ Α.Ε.Ε.\nΣΥΝΟΛΟ 5,19", time.UTC); !strings.HasPrefix(got.Merchant, "ΣΚΛΑΒΕΝΙΤΗΣ") {
		t.Fatal(got)
	}
	if got := ParseReceipt("ΕΛΛΗΝΙΚΕΣ ΥΠΕΡΑΓΟΡΕΣ ΣΚΛΑΒΕΝΙΤΗΣ Α.Ε.Ε.\nΕΥΝΟΛΟ 12,40\nΧΡΕΩΣΤΙΚΗ ΚΑΡΤΑ 12,40", time.UTC); !strings.Contains(got.Merchant, "ΣΚΛΑΒΕΝΙΤΗΣ") || got.AmountCents != 1240 || got.PaymentHint != "card" {
		t.Fatalf("single-line merchant / debit card receipt = %+v", got)
	}
}
