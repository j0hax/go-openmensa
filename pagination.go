package openmensa

import "strings"

// nextPageURL extracts the URL of the next page from an HTTP Link header
// (RFC 8288) by looking for the rel="next" relation. It returns "" when
// the header is absent or carries no next relation, signalling the last
// page.
//
// The OpenMensa API documents following the rel="next" link as the robust
// way to page through results, rather than counting pages manually.
func nextPageURL(link string) string {
	for _, entry := range strings.Split(link, ",") {
		parts := strings.Split(entry, ";")
		if len(parts) < 2 {
			continue
		}

		urlPart := strings.TrimSpace(parts[0])
		if !strings.HasPrefix(urlPart, "<") || !strings.HasSuffix(urlPart, ">") {
			continue
		}

		for _, attr := range parts[1:] {
			attr = strings.TrimSpace(attr)
			if strings.EqualFold(attr, `rel="next"`) || strings.EqualFold(attr, "rel=next") {
				return urlPart[1 : len(urlPart)-1]
			}
		}
	}
	return ""
}
