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
	aadeSignature = regexp.MustCompile(`^[A-Za-z0-9]{11}[0-9]{8}[A-Fa-f0-9]{30}([0-9]{10})([0-9]+\.[0-9]{2})$`)
	merchantCell  = regexp.MustCompile(`(?is)<t[dh][^>]*>\s*Επωνυμία\s*:?\s*</t[dh]>\s*<t[dh][^>]*>(.*?)</t[dh]>`)
	htmlTags      = regexp.MustCompile(`<[^>]*>`)
)

// ScanReceipt prefers fields encoded in a supported receipt QR and its issuer
// page. OCR fills only missing fields, including when the lookup is unavailable.
func (s *Scanner) ScanReceipt(ctx context.Context, data []byte, link string, loc *time.Location) (ParsedReceipt, string, error) {
	qr := lookupQR(ctx, link, loc)
	if qr.Merchant != "" && qr.Date != "" && qr.AmountCents > 0 && qr.PaymentHint != "" {
		return qr, "", nil
	}
	parsed, raw, err := s.Scan(ctx, data, loc)
	if qr.Merchant != "" {
		parsed.Merchant, parsed.CheckMerchant = qr.Merchant, false
	}
	if qr.Date != "" {
		parsed.Date, parsed.CheckDate = qr.Date, false
	}
	if qr.AmountCents > 0 {
		parsed.AmountCents, parsed.AmountText, parsed.CheckAmount = qr.AmountCents, qr.AmountText, false
	}
	if qr.PaymentHint != "" {
		parsed.PaymentHint = qr.PaymentHint
	}
	// Keep useful QR fields even when the OCR executable fails.
	if err != nil && (qr.Merchant != "" || qr.Date != "" || qr.AmountCents > 0) {
		parsed.CheckMerchant = parsed.Merchant == ""
		parsed.CheckDate = parsed.Date == ""
		parsed.CheckAmount = parsed.AmountCents == 0
		return parsed, raw, nil
	}
	return parsed, raw, err
}

func lookupQR(ctx context.Context, link string, loc *time.Location) ParsedReceipt {
	var out ParsedReceipt
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return out
	}
	if u.Host == "e-invoicing.gr" {
		return lookupEntersoft(ctx, u, loc)
	}
	if u.Host != "www1.aade.gr" || u.Path != "/tameiakes/myweb/q1.php" {
		return out
	}
	q := u.Query()
	sig := q.Get("SIG")
	if sig == "" {
		sig = q.Get("sig")
	}
	m := aadeSignature.FindStringSubmatch(sig)
	if m == nil {
		return out
	}
	stamp, err := time.ParseInLocation("0601021504", m[1], loc)
	if err != nil || stamp.Format("0601021504") != m[1] {
		return out
	}
	cents, err := money.ParsePositive(m[2])
	if err != nil || cents > 100_000_000 {
		return out
	}
	out.Date, out.AmountCents, out.AmountText = stamp.Format("2006-01-02"), cents, money.FormatInput(cents)
	// The destination is fixed. Uploaded QR codes cannot direct server requests
	// to arbitrary hosts, ports, redirects, or private network services.
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return out
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Tefteri/1.0)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	client := &http.Client{
		Timeout:       5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024+1))
	if err != nil || len(body) > 512*1024 {
		return out
	}
	return mergeAADEMerchant(out, string(body))
}

func mergeAADEMerchant(out ParsedReceipt, page string) ParsedReceipt {
	m := merchantCell.FindStringSubmatch(page)
	if m != nil {
		name := strings.Join(strings.Fields(html.UnescapeString(htmlTags.ReplaceAllString(m[1], ""))), " ")
		if len([]rune(name)) >= 3 && len([]rune(name)) <= 250 {
			out.Merchant = name
		}
	}
	return out
}
