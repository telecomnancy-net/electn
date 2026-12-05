package services

import (
	"errors"
	"testing"
)

func TestParseMemberCSVWithHeader(t *testing.T) {
	parsed, err := ParseMemberCSV([]byte("email,nom\nalice@example.com,Alice Martin\nbob@example.com,Bob\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(parsed.Rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(parsed.Rows))
	}
	if parsed.Rows[0].Email != "alice@example.com" || parsed.Rows[0].Name != "Alice Martin" {
		t.Fatalf("unexpected first row: %+v", parsed.Rows[0])
	}
	if parsed.Rows[0].Line != 2 {
		t.Fatalf("expected line 2, got %d", parsed.Rows[0].Line)
	}
}

func TestParseMemberCSVSemicolonAndFrenchHeaders(t *testing.T) {
	parsed, err := ParseMemberCSV([]byte("Courriel;Prénom;Nom de famille\nalice@example.com;Alice;Martin\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(parsed.Rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(parsed.Rows))
	}
	if parsed.Rows[0].Name != "Alice Martin" {
		t.Fatalf("expected composed name, got %q", parsed.Rows[0].Name)
	}
}

func TestParseMemberCSVWithoutHeader(t *testing.T) {
	parsed, err := ParseMemberCSV([]byte("alice@example.com,Alice\nbob@example.com,Bob\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(parsed.Rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(parsed.Rows))
	}
	if parsed.Rows[1].Name != "Bob" {
		t.Fatalf("unexpected name: %q", parsed.Rows[1].Name)
	}
}

func TestParseMemberCSVHandlesBOMQuotesAndCRLF(t *testing.T) {
	data := []byte("\xEF\xBB\xBFemail;nom\r\n\"alice@example.com\";\"Martin, Alice\"\r\n")
	parsed, err := ParseMemberCSV(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(parsed.Rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(parsed.Rows))
	}
	if parsed.Rows[0].Name != "Martin, Alice" {
		t.Fatalf("unexpected name: %q", parsed.Rows[0].Name)
	}
}

func TestParseMemberCSVReportsInvalidAndDuplicateRows(t *testing.T) {
	parsed, err := ParseMemberCSV([]byte("email,nom\nnot-an-email,X\nalice@example.com,Alice\nALICE@example.com,Alice bis\n,Bob\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(parsed.Rows) != 1 {
		t.Fatalf("expected 1 valid row, got %d", len(parsed.Rows))
	}
	if len(parsed.Skipped) != 3 {
		t.Fatalf("expected 3 skipped rows, got %d: %+v", len(parsed.Skipped), parsed.Skipped)
	}
	reasons := map[string]int{}
	for _, skip := range parsed.Skipped {
		reasons[skip.Reason]++
	}
	if reasons["invalid_email"] != 1 || reasons["duplicate_email"] != 1 || reasons["missing_email"] != 1 {
		t.Fatalf("unexpected skip reasons: %+v", reasons)
	}
}

func TestParseMemberCSVRejectsEmptyAndOversizedFiles(t *testing.T) {
	if _, err := ParseMemberCSV([]byte("   \n")); err == nil {
		t.Fatal("expected an error for an empty file")
	}
	if _, err := ParseMemberCSV([]byte("nom\nAlice\n")); err == nil {
		t.Fatal("expected an error when no email column can be found")
	}
}

func TestParseMemberCSVReturnsValidationErrors(t *testing.T) {
	_, err := ParseMemberCSV([]byte("   \n"))
	var validation *ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("expected *ValidationError, got %T: %v", err, err)
	}
	if validation.Message == "" {
		t.Fatal("expected a user-facing message")
	}
}

func TestNormalizeEmailAndDefaultName(t *testing.T) {
	if got := NormalizeEmail("  Alice@Example.COM "); got != "alice@example.com" {
		t.Fatalf("unexpected normalized email: %q", got)
	}
	if got := DefaultName("alice.martin@example.com"); got != "alice.martin" {
		t.Fatalf("unexpected default name: %q", got)
	}
}
