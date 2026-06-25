package csoseed

import (
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// normalizeHeader normalizes a CSV header for case-insensitive and
// whitespace-insensitive matching.
func normalizeHeader(header string) string {
	header = strings.TrimSpace(header)
	var b strings.Builder
	lastSpace := false
	for _, r := range header {
		if unicode.IsSpace(r) {
			if !lastSpace {
				b.WriteRune(' ')
				lastSpace = true
			}
		} else {
			b.WriteRune(r)
			lastSpace = false
		}
	}
	return strings.ToLower(b.String())
}

// getFirst returns the first non-empty value from the row matching any of the
// provided aliases against normalized headers.
func getFirst(row map[string]string, aliases ...string) string {
	for _, alias := range aliases {
		norm := normalizeHeader(alias)
		if v, ok := row[norm]; ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
		for i := 1; i <= 50; i++ {
			key := norm + "." + strconv.Itoa(i)
			if v, ok := row[key]; ok && strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		}
	}
	return ""
}

// getRepeated collects values for a base field and its numbered variants
// (e.g. "Components", "Components.1", "Components.2").
func getRepeated(row map[string]string, baseNames ...string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, base := range baseNames {
		baseNorm := normalizeHeader(base)
		if v, ok := row[baseNorm]; ok {
			for _, part := range splitList(v) {
				part = strings.TrimSpace(part)
				if part != "" && !seen[part] {
					out = append(out, part)
					seen[part] = true
				}
			}
		}
		for i := 1; i <= 50; i++ {
			key := baseNorm + "." + strconv.Itoa(i)
			if v, ok := row[key]; ok {
				for _, part := range splitList(v) {
					part = strings.TrimSpace(part)
					if part != "" && !seen[part] {
						out = append(out, part)
						seen[part] = true
					}
				}
			}
		}
	}
	return out
}

// getRepeatedCustomers collects customer values from repeated Jira export
// columns. Customer names can legally contain commas, so only safer delimiters
// are treated as multi-value separators.
func getRepeatedCustomers(row map[string]string, baseNames ...string) []string {
	var out []string
	for _, base := range baseNames {
		baseNorm := normalizeHeader(base)
		if v, ok := row[baseNorm]; ok {
			out = append(out, splitCustomerList(v)...)
		}
		for i := 1; i <= 50; i++ {
			key := baseNorm + "." + strconv.Itoa(i)
			if v, ok := row[key]; ok {
				out = append(out, splitCustomerList(v)...)
			}
		}
	}
	return dedupeTrimmed(out)
}

// parseTimestamp parses common Jira export timestamp formats.
func parseTimestamp(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, fmt.Errorf("empty timestamp")
	}

	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05.000000Z",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"02/Jan/06 3:04 PM",
		"02/Jan/2006 3:04 PM",
		"02/Jan/06 15:04",
		"02/Jan/2006 15:04",
		"Jan 02, 2006 3:04 PM",
		"Jan 02, 2006 15:04",
		"2006/01/02 15:04:05",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			if t.Location().String() == "" {
				t = t.UTC()
			}
			return &t, nil
		}
	}

	return nil, fmt.Errorf("unable to parse timestamp: %q", value)
}

// parseDuration attempts to parse a duration value into a human-readable string.
func parseDuration(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("empty duration")
	}

	if matched, _ := regexp.MatchString(`(?i)^\d+[\s]*[hdmsw]+`, value); matched {
		return value, nil
	}

	if d, err := time.ParseDuration(value); err == nil {
		return formatDuration(d), nil
	}

	if mins, err := strconv.ParseFloat(value, 64); err == nil {
		return formatDuration(time.Duration(mins) * time.Minute), nil
	}

	return "", fmt.Errorf("unable to parse duration: %q", value)
}

func formatDuration(d time.Duration) string {
	if d < 0 {
		d = -d
	}
	hours := int(d.Hours())
	mins := int(d.Minutes()) % 60
	secs := int(d.Seconds()) % 60
	if hours > 0 {
		if mins > 0 {
			return fmt.Sprintf("%dh %dm", hours, mins)
		}
		return fmt.Sprintf("%dh", hours)
	}
	if mins > 0 {
		if secs > 0 {
			return fmt.Sprintf("%dm %ds", mins, secs)
		}
		return fmt.Sprintf("%dm", mins)
	}
	return fmt.Sprintf("%ds", secs)
}

// splitList splits a comma/semicolon/newline/pipe separated list.
func splitList(value string) []string {
	if value == "" {
		return nil
	}
	parts := regexp.MustCompile(`[,;|\n\r]+`).Split(value, -1)
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// splitCustomerList splits only on delimiters that are safe for customer names.
// Commas are preserved because names such as "Acme, Inc." are valid entities.
func splitCustomerList(value string) []string {
	if value == "" {
		return nil
	}
	parts := regexp.MustCompile(`[;|\n\r]+`).Split(value, -1)
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// isURL checks if a string looks like a valid HTTP/HTTPS URL.
func isURL(value string) bool {
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(strings.ToLower(value), "http://") && !strings.HasPrefix(strings.ToLower(value), "https://") {
		return false
	}
	u, err := url.Parse(value)
	return err == nil && u.Scheme != "" && u.Host != ""
}

// isEmailLike checks if a string looks like an email address.
func isEmailLike(value string) bool {
	value = strings.TrimSpace(value)
	return regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`).MatchString(value)
}

// rowChecksum computes a deterministic SHA-256 checksum of a row.
func rowChecksum(row map[string]string) string {
	var keys []string
	for k := range row {
		keys = append(keys, k)
	}
	for i := 0; i < len(keys)-1; i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[i] > keys[j] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	h := sha256.New()
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte("="))
		h.Write([]byte(row[k]))
		h.Write([]byte("\n"))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// readCSV reads a UTF-8 CSV file and returns rows as maps of normalized header to value.
func readCSV(r io.Reader) ([]map[string]string, error) {
	reader := csv.NewReader(r)
	reader.ReuseRecord = false
	reader.LazyQuotes = true

	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}

	normHeaders := make([]string, len(headers))
	seenHeaders := make(map[string]int)
	for i, h := range headers {
		norm := normalizeHeader(h)
		if seen := seenHeaders[norm]; seen > 0 {
			normHeaders[i] = norm + "." + strconv.Itoa(seen)
		} else {
			normHeaders[i] = norm
		}
		seenHeaders[norm]++
	}

	var rows []map[string]string
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row: %w", err)
		}
		row := make(map[string]string)
		for i, v := range record {
			if i < len(normHeaders) {
				row[normHeaders[i]] = v
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}
