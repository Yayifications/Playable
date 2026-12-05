package catalogtransfer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveAndLoadFile(t *testing.T) {
	document := validDocument()
	path := filepath.Join(t.TempDir(), "catalog.json")
	saved, err := SaveFile(path, document)
	if err != nil {
		t.Fatal(err)
	}
	loaded, checksum, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if saved.SHA256 != checksum {
		t.Fatalf("loaded checksum %s does not match saved checksum %s", checksum, saved.SHA256)
	}
	if loaded.Format != Format || len(loaded.Games) != 1 || len(loaded.Sources) != 1 {
		t.Fatalf("unexpected loaded document: %+v", loaded)
	}
	if _, err := SaveFile(path, document); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("expected overwrite protection, got %v", err)
	}
}

func TestLoadRejectsUnknownParticipationData(t *testing.T) {
	document := validDocument()
	encoded, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	content := strings.TrimSuffix(string(encoded), "}") + `,"participationIdentities":[{"id":"private"}]}`
	path := filepath.Join(t.TempDir(), "catalog.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LoadFile(path); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("expected unknown participation field to be rejected, got %v", err)
	}
}

func TestValidateRejectsUnsupportedVersionAndBrokenRelations(t *testing.T) {
	document := validDocument()
	document.Version++
	if err := Validate(document); err == nil || !strings.Contains(err.Error(), "version") {
		t.Fatalf("expected version error, got %v", err)
	}
	document = validDocument()
	document.Images[0].GameID = "11111111-1111-1111-1111-111111111111"
	if err := Validate(document); err == nil || !strings.Contains(err.Error(), "unknown game") {
		t.Fatalf("expected orphan error, got %v", err)
	}
}

func TestValidateRequiresPerGameProvenance(t *testing.T) {
	document := validDocument()
	document.Sources = nil
	if err := Validate(document); err == nil || !strings.Contains(err.Error(), "no provider provenance") {
		t.Fatalf("expected provenance error, got %v", err)
	}
}

func validDocument() Document {
	return Document{
		Format:  Format,
		Version: Version,
		Games: []Game{{
			ID: "00000000-0000-0000-0000-000000000001", Name: "Example", Description: "Example game",
			ReleaseDate: "2026-01-02", Developer: "Developer", Publisher: "Publisher",
			CoverImagePath: "https://example.test/cover.jpg", CatalogStatus: "published",
			CreatedAt: "2026-01-02T03:04:05Z", UpdatedAt: "2026-01-02T03:04:05Z",
		}},
		Images: []GameImage{{
			ID: "00000000-0000-0000-0000-000000000002", GameID: "00000000-0000-0000-0000-000000000001",
			ImagePath: "https://example.test/screenshot.jpg", Position: 0,
		}},
		Platforms: []Platform{{ID: "00000000-0000-0000-0000-000000000003", Name: "Example platform"}},
		GamePlatforms: []GamePlatform{{
			GameID: "00000000-0000-0000-0000-000000000001", PlatformID: "00000000-0000-0000-0000-000000000003",
		}},
		Aliases: []GameAlias{{GameID: "00000000-0000-0000-0000-000000000001", Name: "Example alias"}},
		Sources: []GameSource{{
			Provider: "example", ExternalID: "1", GameID: "00000000-0000-0000-0000-000000000001",
			RetrievedAt: "2026-01-02T03:04:05Z", RawPayload: json.RawMessage(`{"id":1}`),
		}},
	}
}
