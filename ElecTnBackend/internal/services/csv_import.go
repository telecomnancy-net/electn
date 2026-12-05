package services

import (
	"bytes"
	"encoding/csv"
	"net/mail"
	"strings"
	"unicode/utf8"
)

const (
	// maxCSVBytes bounds the text accepted from the BFF. The backend keeps its
	// global 1MB body limit, so the JSON envelope stays comfortably below it.
	maxCSVBytes = 400 * 1024
	maxCSVRows  = 2000
)

// MemberRow is one valid row of an imported CSV.
type MemberRow struct {
	Email string
	Name  string
	Line  int
}

// ImportSkip explains why one CSV row was not imported.
type ImportSkip struct {
	Line   int    `json:"line"`
	Email  string `json:"email,omitempty"`
	Reason string `json:"reason"`
}

// ParsedMembers is the result of parsing a member CSV.
type ParsedMembers struct {
	Rows      []MemberRow
	Skipped   []ImportSkip
	TotalRows int
}

// ParseMemberCSV parses a UTF-8 CSV containing at least an email column and an
// optional name column. Both comma and semicolon separators are accepted, as
// well as the usual French header names and files exported by Excel.
func ParseMemberCSV(data []byte) (*ParsedMembers, error) {
	if len(data) > maxCSVBytes {
		return nil, NewValidationError("fichier trop volumineux (maximum %d Ko)", maxCSVBytes/1024)
	}

	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(data) {
		return nil, NewValidationError("le fichier doit être encodé en UTF-8")
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, NewValidationError("le fichier CSV est vide")
	}

	delimiter := detectDelimiter(data)
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = delimiter
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	reader.LazyQuotes = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, NewValidationError("CSV invalide: %v", err)
	}
	if len(records) == 0 {
		return nil, NewValidationError("le fichier CSV est vide")
	}

	emailIndex, nameIndex, firstIndex, lastIndex, hasHeader := mapHeader(records[0])
	start := 0
	if hasHeader {
		start = 1
	} else {
		hasEmailInFirstRow := false
		for _, cell := range records[0] {
			if strings.Contains(cell, "@") {
				hasEmailInFirstRow = true
				break
			}
		}
		if !hasEmailInFirstRow {
			return nil, NewValidationError("colonne email introuvable (en-têtes acceptés: email, mail, courriel)")
		}
		emailIndex = 0
		if len(records[0]) > 1 {
			nameIndex = 1
		}
	}

	result := &ParsedMembers{}
	seen := make(map[string]struct{})
	for i := start; i < len(records); i++ {
		line := i + 1
		record := records[i]
		if isEmptyRecord(record) {
			continue
		}

		result.TotalRows++
		if result.TotalRows > maxCSVRows {
			return nil, NewValidationError("trop de lignes (maximum %d)", maxCSVRows)
		}

		email := strings.TrimSpace(fieldAt(record, emailIndex))
		if email == "" {
			result.Skipped = append(result.Skipped, ImportSkip{Line: line, Reason: "missing_email"})
			continue
		}

		normalized, ok := normalizeAndValidateEmail(email)
		if !ok {
			result.Skipped = append(result.Skipped, ImportSkip{Line: line, Email: email, Reason: "invalid_email"})
			continue
		}
		if _, exists := seen[normalized]; exists {
			result.Skipped = append(result.Skipped, ImportSkip{Line: line, Email: normalized, Reason: "duplicate_email"})
			continue
		}
		seen[normalized] = struct{}{}

		name := strings.TrimSpace(fieldAt(record, nameIndex))
		if name == "" {
			first := strings.TrimSpace(fieldAt(record, firstIndex))
			last := strings.TrimSpace(fieldAt(record, lastIndex))
			name = strings.TrimSpace(first + " " + last)
		}

		result.Rows = append(result.Rows, MemberRow{
			Email: normalized,
			Name:  name,
			Line:  line,
		})
	}

	return result, nil
}

func detectDelimiter(data []byte) rune {
	line := string(data)
	if idx := strings.IndexAny(line, "\r\n"); idx >= 0 {
		line = line[:idx]
	}

	counts := map[rune]int{',': 0, ';': 0, '\t': 0}
	inQuotes := false
	for _, r := range line {
		if r == '"' {
			inQuotes = !inQuotes
			continue
		}
		if inQuotes {
			continue
		}
		if _, ok := counts[r]; ok {
			counts[r]++
		}
	}

	best := ','
	for _, candidate := range []rune{';', '\t'} {
		if counts[candidate] > counts[best] {
			best = candidate
		}
	}
	return best
}

func mapHeader(header []string) (email, name, first, last int, ok bool) {
	email, name, first, last = -1, -1, -1, -1
	for i, cell := range header {
		switch normalizeHeader(cell) {
		case "email", "e-mail", "mail", "courriel", "adresse email", "adresse e-mail", "adresse mail":
			if email < 0 {
				email = i
			}
		case "nom", "name", "nom complet", "nom et prenom", "nom prenom", "prenom nom":
			if name < 0 {
				name = i
			}
		case "prenom", "first name", "firstname", "given name":
			if first < 0 {
				first = i
			}
		case "nom de famille", "last name", "lastname", "surname", "family name":
			if last < 0 {
				last = i
			}
		}
	}

	if email >= 0 {
		return email, name, first, last, true
	}

	// No recognised header: a first row containing an email is data, not a
	// header. Anything else is rejected with an explicit message.
	for _, cell := range header {
		if strings.Contains(cell, "@") {
			return -1, -1, -1, -1, false
		}
	}
	return -1, -1, -1, -1, false
}

func normalizeHeader(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	replacer := strings.NewReplacer(
		"é", "e", "è", "e", "ê", "e", "ë", "e",
		"à", "a", "â", "a", "ä", "a",
		"ç", "c",
		"ô", "o", "ö", "o",
		"î", "i", "ï", "i",
		"ù", "u", "û", "u", "ü", "u",
	)
	value = replacer.Replace(value)
	return strings.Join(strings.Fields(value), " ")
}

func isEmptyRecord(record []string) bool {
	for _, cell := range record {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func fieldAt(record []string, index int) string {
	if index < 0 || index >= len(record) {
		return ""
	}
	return record[index]
}

func normalizeAndValidateEmail(value string) (string, bool) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "", false
	}
	address, err := mail.ParseAddress(value)
	if err != nil || !strings.EqualFold(address.Address, value) {
		return "", false
	}
	return value, true
}

// NormalizeEmail lowercases and trims an email address. It is used for lookups
// and pre-registration, where the address has already been validated.
func NormalizeEmail(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// DefaultName derives a display name from an email local part so a pre-created
// account is never blank in the interface.
func DefaultName(email string) string {
	local := email
	if idx := strings.Index(local, "@"); idx > 0 {
		local = local[:idx]
	}
	local = strings.TrimSpace(local)
	if local == "" {
		return email
	}
	return local
}
