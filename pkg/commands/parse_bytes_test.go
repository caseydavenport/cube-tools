package commands

import (
	"testing"

	"github.com/caseydavenport/cube-tools/pkg/types"
)

func TestParseDeckBytesTXT(t *testing.T) {
	if err := types.LoadOracleData("testdata/oracle-mini.json"); err != nil {
		t.Fatalf("load oracle fixture: %v", err)
	}
	in := []byte("2 Plains\n1 Monastery Mentor\n\n1 Snapcaster Mage\n")
	mb, sb, err := ParseDeckBytes(in, ".txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mb) != 3 {
		t.Fatalf("mainboard: want 3 cards, got %d", len(mb))
	}
	if len(sb) != 1 {
		t.Fatalf("sideboard: want 1 card, got %d", len(sb))
	}
}

func TestParseDeckBytesCSVQuantity(t *testing.T) {
	if err := types.LoadOracleData("testdata/oracle-mini.json"); err != nil {
		t.Fatalf("load oracle fixture: %v", err)
	}
	in := []byte("Name,Quantity\nPlains,3\nSnapcaster Mage,1\n")
	mb, _, err := ParseDeckBytes(in, ".csv")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mb) != 4 {
		t.Fatalf("mainboard: want 4 cards, got %d", len(mb))
	}
}

func TestParseDeckBytesUnknownFormat(t *testing.T) {
	if _, _, err := ParseDeckBytes([]byte("x"), ".pdf"); err == nil {
		t.Fatal("expected error for unsupported format")
	}
}

func TestParseDeckBytesTXTLineWithOnlyANumber(t *testing.T) {
	if err := types.LoadOracleData("testdata/oracle-mini.json"); err != nil {
		t.Fatalf("load oracle fixture: %v", err)
	}
	mb, sb, err := ParseDeckBytes([]byte("3\n1 Plains\n"), ".txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mb) != 1 || len(sb) != 0 {
		t.Fatalf("mainboard %d and sideboard %d cards, want 1 and 0 (a card named \"3\" is unknown and adds none)", len(mb), len(sb))
	}
}

func TestCardsFromDeckFileRejectsUnknownTypeAndMissingFile(t *testing.T) {
	if _, _, err := cardsFromDeckFile("deck.pdf"); err == nil {
		t.Fatal("expected an error for an unsupported file type")
	}
	if _, _, err := cardsFromDeckFile("nope.txt"); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}

// TestParseDeckBytesTXTWindowsLineEndings parses a decklist saved on Windows,
// whose lines end in "\r\n", the same as one with plain "\n" endings.
func TestParseDeckBytesTXTWindowsLineEndings(t *testing.T) {
	if err := types.LoadOracleData("testdata/oracle-mini.json"); err != nil {
		t.Fatalf("load oracle fixture: %v", err)
	}
	in := []byte("2 Plains\r\n1 Monastery Mentor\r\n\r\n1 Snapcaster Mage\r\n")
	mb, sb, err := ParseDeckBytes(in, ".txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mb) != 3 || len(sb) != 1 {
		t.Fatalf("mainboard %d and sideboard %d cards, want 3 and 1", len(mb), len(sb))
	}
}

// TestParseDeckBytesTXTByteOrderMark parses a decklist that starts with the
// UTF-8 byte order mark some editors write, without losing the first card.
func TestParseDeckBytesTXTByteOrderMark(t *testing.T) {
	if err := types.LoadOracleData("testdata/oracle-mini.json"); err != nil {
		t.Fatalf("load oracle fixture: %v", err)
	}
	mb, _, err := ParseDeckBytes([]byte("\ufeff2 Plains\n1 Monastery Mentor\n"), ".txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mb) != 3 {
		t.Fatalf("mainboard: want 3 cards, got %d", len(mb))
	}
}

// TestParseDeckBytesCSVByteOrderMark finds the Name column when the file
// starts with a UTF-8 byte order mark, as Excel writes CSV files.
func TestParseDeckBytesCSVByteOrderMark(t *testing.T) {
	if err := types.LoadOracleData("testdata/oracle-mini.json"); err != nil {
		t.Fatalf("load oracle fixture: %v", err)
	}
	mb, _, err := ParseDeckBytes([]byte("\ufeffName,Quantity\r\nPlains,3\r\n"), ".csv")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mb) != 3 {
		t.Fatalf("mainboard: want 3 cards, got %d", len(mb))
	}
}
