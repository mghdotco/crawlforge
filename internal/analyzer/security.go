package analyzer

import (
	"fmt"
	"strings"

	"github.com/mghdotco/crawlforge/internal/model"
)

func checkPageSecurity(p *model.PageResult) []model.Issue {
	var issues []model.Issue
	if p.Error != "" || p.StatusCode >= 400 {
		return issues
	}

	add := func(id string, sev model.Severity, title, desc, rec, evidence string, impact int) {
		issues = append(issues, model.Issue{
			ID:             id,
			Category:       model.CategorySecurity,
			Severity:       sev,
			Title:          title,
			Description:    desc,
			Recommendation: rec,
			URL:            p.URL,
			Evidence:       evidence,
			Impact:         impact,
		})
	}

	isHTTPS := strings.HasPrefix(strings.ToLower(p.FinalURL), "https://")
	if !isHTTPS {
		add("sec-not-https", model.SeverityCritical, "Page served over plain HTTP", "Final URL is not encrypted with HTTPS.", "Redirect all HTTP traffic to HTTPS with a valid TLS certificate and enable HSTS.", p.FinalURL, 20)
	} else if p.Headers.HSTS == "" {
		add("sec-missing-hsts", model.SeverityWarning, "Missing Strict-Transport-Security header", "HTTPS page does not send an HSTS header.", "Add Strict-Transport-Security: max-age=31536000; includeSubDomains.", "", 6)
	}

	if p.Headers.CSP == "" {
		add("sec-missing-csp", model.SeverityWarning, "Missing Content-Security-Policy header", "No CSP header detected to mitigate XSS and injection.", "Roll out a restrictive Content-Security-Policy (start in Report-Only mode if needed).", "", 6)
	}
	if !strings.EqualFold(strings.TrimSpace(p.Headers.XContentTypeOpts), "nosniff") {
		add("sec-missing-nosniff", model.SeverityWarning, "Missing X-Content-Type-Options: nosniff", "Browser MIME sniffing protection is not enabled.", "Send X-Content-Type-Options: nosniff on all responses.", p.Headers.XContentTypeOpts, 4)
	}
	if p.Headers.XFrameOptions == "" && !strings.Contains(strings.ToLower(p.Headers.CSP), "frame-ancestors") {
		add("sec-missing-frame-protection", model.SeverityInfo, "Missing clickjacking protection", "Neither X-Frame-Options nor CSP frame-ancestors is configured.", "Set CSP frame-ancestors 'none' (or X-Frame-Options: DENY/SAMEORIGIN).", "", 3)
	}
	if p.Headers.ReferrerPolicy == "" {
		add("sec-missing-referrer-policy", model.SeverityInfo, "Missing Referrer-Policy header", "Referrer leakage behavior falls back to browser defaults.", "Add Referrer-Policy: strict-origin-when-cross-origin.", "", 2)
	}
	if p.Headers.PermissionsPolicy == "" {
		add("sec-missing-permissions-policy", model.SeverityInfo, "Missing Permissions-Policy header", "Browser feature access is not explicitly restricted.", "Configure Permissions-Policy to disable unused APIs (camera, microphone, geolocation).", "", 2)
	}

	if p.MixedContentCount > 0 {
		add("sec-mixed-content", model.SeverityCritical, "Mixed content detected", fmt.Sprintf("HTTPS page references %d insecure http:// subresource(s).", p.MixedContentCount), "Upgrade all image, script, stylesheet, and iframe URLs to HTTPS.", fmt.Sprintf("count=%d", p.MixedContentCount), 14)
	}
	if p.UnsafeBlankTargets > 0 {
		add("sec-unsafe-target-blank", model.SeverityWarning, "External target=\"_blank\" without noopener", fmt.Sprintf("Found %d external link(s) opening a new tab without rel=\"noopener\".", p.UnsafeBlankTargets), "Add rel=\"noopener noreferrer\" to external target=\"_blank\" links.", fmt.Sprintf("count=%d", p.UnsafeBlankTargets), 4)
	}

	return issues
}
