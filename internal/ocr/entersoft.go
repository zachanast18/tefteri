package ocr

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"spending-project/internal/money"
)

var (
	entersoftPath = regexp.MustCompile(`^/edocuments/ViewInvoice/(-?[0-9]+)/([a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12})_([A-Za-z0-9]+)$`)
	documentBody  = regexp.MustCompile(`(?is)<body\b[^>]*>(.*?)</body>`)
	invisibleHTML = regexp.MustCompile(`(?is)<(?:script|style)\b[^>]*>.*?</(?:script|style)>|<!--.*?-->`)
	issuerDate    = regexp.MustCompile(`Ημ/νία έκδοσης\s*:\s*([^\n]+)`)
	issuerTotal   = regexp.MustCompile(`ΤΕΛΙΚΗ ΑΞΙΑ\s+([0-9.,]+)\s*EUR\b`)
	issuerPayment = regexp.MustCompile(`(?i)Τρόπος πληρωμής\s*:\s*([^\n]+)`)
)

func lookupEntersoft(ctx context.Context, u *url.URL, loc *time.Location) ParsedReceipt {
	var out ParsedReceipt
	m := entersoftPath.FindStringSubmatch(u.Path)
	if u.Host != "e-invoicing.gr" || m == nil || u.RawQuery != "" {
		return out
	}
	query := url.Values{
		"contentType": {"PEPPOL"}, "intRefDocID": {m[2]},
		"hashToken": {m[3]}, "ofenm": {m[1]}, "isPreview": {"True"},
	}
	// Reconstruct the observed issuer endpoint from validated identifiers.
	// No URL supplied by the uploaded image is used as a request destination.
	endpoint := "https://e-invoicing.gr/api/GetInvoice?" + query.Encode()
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return out
	}
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Do(req)
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024+1))
	if err != nil || len(body) > 2*1024*1024 {
		return out
	}
	return parseEntersoft(string(body), loc)
}

func parseEntersoft(page string, loc *time.Location) ParsedReceipt {
	var out ParsedReceipt
	body := documentBody.FindStringSubmatch(page)
	if body == nil {
		return out
	}
	text := html.UnescapeString(htmlTags.ReplaceAllString(invisibleHTML.ReplaceAllString(body[1], ""), "\n"))
	lines := splitCleanLines(text)
	text = strings.Join(lines, "\n")
	// A receipt must have both its issue-date label and final invoice total.
	date, total := issuerDate.FindStringSubmatch(text), issuerTotal.FindAllStringSubmatch(text, -1)
	if date == nil || len(total) != 1 || len(lines) == 0 {
		return out
	}
	out.Date, out.CheckDate = extractDate([]string{date[1]}, loc)
	cents, err := money.ParsePositive(total[0][1])
	if err != nil || cents > 100_000_000 || out.Date == "" {
		return ParsedReceipt{}
	}
	out.AmountCents, out.AmountText = cents, money.FormatInput(cents)
	// The issuer name precedes its address and TIN, before the customer section.
	if len([]rune(lines[0])) >= 2 && len([]rune(lines[0])) <= 250 {
		out.Merchant = lines[0]
	}
	if payment := issuerPayment.FindStringSubmatch(text); payment != nil {
		if strings.EqualFold(payment[1], "POS / e-POS") {
			out.PaymentHint = "card"
		} else {
			out.PaymentHint = extractPaymentHint([]string{payment[1]})
		}
	}
	return out
}
